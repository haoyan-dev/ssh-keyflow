package pake

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net"
	"strings"
	"time"
)

// Join protocol version 1 constants (spec "Protocol (version 1)").
const (
	VersionLine = "ssh-keyflow-join 1\n"
	MaxFrame    = 1 << 20
	ReadTimeout = 2 * time.Minute
	CodeDigits  = 12

	identityA = "ssh-keyflow join"
	identityB = "ssh-keyflow approve"
	aadJoin   = "ssh-keyflow join v1"
	codeSalt  = "ssh-keyflow fleet join v1"
)

// ErrWrongCode is a failed key confirmation: the two sides typed different
// codes, or someone without the code connected.
var ErrWrongCode = errors.New("wrong code")

// NewCode is CodeDigits random decimal digits.
func NewCode() (string, error) {
	limit := new(big.Int).Exp(big.NewInt(10), big.NewInt(CodeDigits), nil)
	value, err := rand.Int(rand.Reader, limit)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%0*d", CodeDigits, value), nil
}

// FormatCode groups the digits by four: 4821-9067-3315.
func FormatCode(code string) string {
	var groups []string
	for len(code) > 4 {
		groups, code = append(groups, code[:4]), code[4:]
	}
	return strings.Join(append(groups, code), "-")
}

// ParseCode keeps the digits of typed text, ignoring spaces and "-", and
// requires exactly CodeDigits of them.
func ParseCode(text string) (string, error) {
	var digits strings.Builder
	for _, r := range text {
		switch {
		case r >= '0' && r <= '9':
			digits.WriteRune(r)
		case r == ' ' || r == '-' || r == '\t' || r == '\r' || r == '\n':
		default:
			return "", fmt.Errorf("the code has only digits; %q is not one", r)
		}
	}
	if digits.Len() != CodeDigits {
		return "", fmt.Errorf("the code has %d digits, not %d", digits.Len(), CodeDigits)
	}
	return digits.String(), nil
}

// Channel is an authenticated, encrypted session after the SPAKE2 handshake.
// It is not safe for concurrent use.
type Channel struct {
	conn                net.Conn
	timeout             time.Duration
	send, receive       cipher.AEAD
	sendSeq, receiveSeq uint64
}

// Handshake runs the version exchange, SPAKE2 and key confirmation on conn as
// role (A for join, B for approve) with the code digits. On ErrWrongCode the
// caller closes conn; the code is spent either way.
func Handshake(conn net.Conn, role Role, code string, timeout time.Duration) (*Channel, error) {
	w, err := Password(code, codeSalt)
	if err != nil {
		return nil, err
	}
	exchange, err := Start(role, identityA, identityB, w, []byte(aadJoin))
	if err != nil {
		return nil, err
	}
	channel := &Channel{conn: conn, timeout: timeout}
	var peer []byte
	if role == A {
		if err := channel.hello(exchange.Message()); err != nil {
			return nil, err
		}
		if peer, err = channel.readHello(); err != nil {
			return nil, err
		}
	} else {
		if peer, err = channel.readHello(); err != nil {
			return nil, err
		}
		if err := channel.hello(exchange.Message()); err != nil {
			return nil, err
		}
	}
	keys, err := exchange.Finish(peer)
	if err != nil {
		return nil, err
	}
	if role == A {
		// B closes without its confirmation when cA fails, which shows here as
		// a write or read on a closed connection.
		if err := channel.writeFrame(keys.Confirm); err != nil {
			return nil, closedAfterConfirm(err)
		}
		confirm, err := channel.readFrame()
		if err != nil {
			return nil, closedAfterConfirm(err)
		}
		if !keys.Verify(confirm) {
			return nil, ErrWrongCode
		}
	} else {
		confirm, err := channel.readFrame()
		if err != nil {
			return nil, err
		}
		if !keys.Verify(confirm) {
			return nil, ErrWrongCode
		}
		if err := channel.writeFrame(keys.Confirm); err != nil {
			return nil, err
		}
	}
	toB, err := direction(keys.Shared, "ssh-keyflow join v1 A->B")
	if err != nil {
		return nil, err
	}
	toA, err := direction(keys.Shared, "ssh-keyflow join v1 B->A")
	if err != nil {
		return nil, err
	}
	channel.send, channel.receive = toB, toA
	if role == B {
		channel.send, channel.receive = toA, toB
	}
	return channel, nil
}

// closedAfterConfirm reports a connection B closed after cA as ErrWrongCode.
func closedAfterConfirm(err error) error {
	for _, closed := range append([]error{io.EOF, io.ErrUnexpectedEOF, io.ErrClosedPipe}, connectionResets...) {
		if errors.Is(err, closed) {
			return ErrWrongCode
		}
	}
	return err
}

func direction(shared []byte, info string) (cipher.AEAD, error) {
	key, err := hkdf.Key(sha256.New, shared, nil, info, 32)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

func (channel *Channel) deadline() error {
	return channel.conn.SetDeadline(time.Now().Add(channel.timeout))
}

func (channel *Channel) hello(message []byte) error {
	if err := channel.deadline(); err != nil {
		return err
	}
	if _, err := io.WriteString(channel.conn, VersionLine); err != nil {
		return err
	}
	return channel.writeFrame(message)
}

func (channel *Channel) readHello() ([]byte, error) {
	if err := channel.deadline(); err != nil {
		return nil, err
	}
	line := make([]byte, len(VersionLine))
	if _, err := io.ReadFull(channel.conn, line); err != nil {
		return nil, fmt.Errorf("reading the protocol version: %w", err)
	}
	if string(line) != VersionLine {
		return nil, fmt.Errorf("the other side does not speak %q", strings.TrimSpace(VersionLine))
	}
	return channel.readFrame()
}

func (channel *Channel) writeFrame(payload []byte) error {
	if len(payload) > MaxFrame {
		return fmt.Errorf("frame of %d bytes is over the %d byte limit", len(payload), MaxFrame)
	}
	if err := channel.deadline(); err != nil {
		return err
	}
	frame := binary.BigEndian.AppendUint32(nil, uint32(len(payload)))
	_, err := channel.conn.Write(append(frame, payload...))
	return err
}

func (channel *Channel) readFrame() ([]byte, error) {
	if err := channel.deadline(); err != nil {
		return nil, err
	}
	var header [4]byte
	if _, err := io.ReadFull(channel.conn, header[:]); err != nil {
		return nil, err
	}
	size := binary.BigEndian.Uint32(header[:])
	if size > MaxFrame {
		return nil, fmt.Errorf("frame of %d bytes is over the %d byte limit", size, MaxFrame)
	}
	payload := make([]byte, size)
	if _, err := io.ReadFull(channel.conn, payload); err != nil {
		return nil, err
	}
	return payload, nil
}

func nonce(sequence uint64) []byte {
	return binary.BigEndian.AppendUint64(make([]byte, 4), sequence)
}

// Send seals message as the next frame.
func (channel *Channel) Send(message []byte) error {
	size := len(message) + channel.send.Overhead()
	if size > MaxFrame {
		return fmt.Errorf("message of %d bytes is over the %d byte limit", len(message), MaxFrame-channel.send.Overhead())
	}
	length := binary.BigEndian.AppendUint32(nil, uint32(size))
	sealed := channel.send.Seal(nil, nonce(channel.sendSeq), message, length)
	channel.sendSeq++
	return channel.writeFrame(sealed)
}

// Receive opens the next frame; any failure ends the session.
func (channel *Channel) Receive() ([]byte, error) {
	sealed, err := channel.readFrame()
	if err != nil {
		return nil, err
	}
	length := binary.BigEndian.AppendUint32(nil, uint32(len(sealed)))
	message, err := channel.receive.Open(nil, nonce(channel.receiveSeq), sealed, length)
	if err != nil {
		return nil, errors.New("a message from the other side failed authentication")
	}
	channel.receiveSeq++
	return message, nil
}

// ReceiveWithin is Receive with a longer deadline, for a reply that waits on
// the other side's user.
func (channel *Channel) ReceiveWithin(timeout time.Duration) ([]byte, error) {
	saved := channel.timeout
	channel.timeout = timeout
	defer func() { channel.timeout = saved }()
	return channel.Receive()
}

// Close closes the connection.
func (channel *Channel) Close() error { return channel.conn.Close() }
