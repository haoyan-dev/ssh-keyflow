package pake

import (
	"bytes"
	"encoding/binary"
	"errors"
	"net"
	"strings"
	"testing"
	"time"
)

type result struct {
	channel *Channel
	err     error
}

// pair runs both handshakes over net.Pipe; B closes its end on failure, as
// approve does.
func pair(t *testing.T, codeA, codeB string) (a, b result, connA, connB net.Conn) {
	t.Helper()
	connA, connB = net.Pipe()
	t.Cleanup(func() { connA.Close(); connB.Close() })
	done := make(chan result)
	go func() {
		channel, err := Handshake(connB, B, codeB, 5*time.Second)
		if err != nil {
			connB.Close()
		}
		done <- result{channel, err}
	}()
	channel, err := Handshake(connA, A, codeA, 5*time.Second)
	return result{channel, err}, <-done, connA, connB
}

func TestChannelRoundTrip(t *testing.T) {
	a, b, _, _ := pair(t, "482190673315", "482190673315")
	if a.err != nil || b.err != nil {
		t.Fatal(a.err, b.err)
	}
	go func() {
		a.channel.Send([]byte(`{"node":1}`))
		a.channel.Send([]byte("second"))
	}()
	for _, want := range []string{`{"node":1}`, "second"} {
		got, err := b.channel.Receive()
		if err != nil || string(got) != want {
			t.Fatal(err, string(got))
		}
	}
	go b.channel.Send([]byte("reply"))
	if got, err := a.channel.Receive(); err != nil || string(got) != "reply" {
		t.Fatal(err, string(got))
	}
}

func TestChannelWrongCode(t *testing.T) {
	a, b, _, _ := pair(t, "482190673315", "482190673316")
	if !errors.Is(a.err, ErrWrongCode) || !errors.Is(b.err, ErrWrongCode) {
		t.Fatal(a.err, b.err)
	}
}

func TestChannelTamperedFrame(t *testing.T) {
	a, b, connA, _ := pair(t, "000000000000", "000000000000")
	if a.err != nil || b.err != nil {
		t.Fatal(a.err, b.err)
	}
	go func() {
		// Seal a frame and flip one ciphertext bit on the wire.
		length := binary.BigEndian.AppendUint32(nil, uint32(5+a.channel.send.Overhead()))
		sealed := a.channel.send.Seal(nil, nonce(0), []byte("hello"), length)
		sealed[0] ^= 1
		connA.Write(append(length, sealed...))
	}()
	if _, err := b.channel.Receive(); err == nil || !strings.Contains(err.Error(), "authentication") {
		t.Fatal(err)
	}
}

func TestChannelReplayedFrame(t *testing.T) {
	a, b, connA, _ := pair(t, "000000000000", "000000000000")
	if a.err != nil || b.err != nil {
		t.Fatal(a.err, b.err)
	}
	length := binary.BigEndian.AppendUint32(nil, uint32(5+a.channel.send.Overhead()))
	sealed := a.channel.send.Seal(nil, nonce(0), []byte("hello"), length)
	frame := append(length, sealed...)
	go func() { connA.Write(frame); connA.Write(frame) }()
	if got, err := b.channel.Receive(); err != nil || string(got) != "hello" {
		t.Fatal(err)
	}
	if _, err := b.channel.Receive(); err == nil {
		t.Fatal("replayed frame opened")
	}
}

func TestChannelOversizedFrameAndEarlyClose(t *testing.T) {
	a, b, connA, _ := pair(t, "000000000000", "000000000000")
	if a.err != nil || b.err != nil {
		t.Fatal(a.err, b.err)
	}
	go connA.Write(binary.BigEndian.AppendUint32(nil, MaxFrame+1))
	if _, err := b.channel.Receive(); err == nil || !strings.Contains(err.Error(), "limit") {
		t.Fatal(err)
	}
	if err := a.channel.Send(bytes.Repeat([]byte{1}, MaxFrame)); err == nil {
		t.Fatal("oversized send accepted")
	}
	connA.Close()
	if _, err := b.channel.Receive(); err == nil {
		t.Fatal("receive after close")
	}
}

func TestHandshakeVersionAndTimeout(t *testing.T) {
	connA, connB := net.Pipe()
	defer connA.Close()
	go connA.Write([]byte("ssh-keyflow-join 2\n"))
	if _, err := Handshake(connB, B, "000000000000", time.Second); err == nil || !strings.Contains(err.Error(), "does not speak") {
		t.Fatal(err)
	}
	connB.Close()

	connA, connB = net.Pipe()
	defer connA.Close()
	defer connB.Close()
	start := time.Now()
	if _, err := Handshake(connB, B, "000000000000", 200*time.Millisecond); err == nil {
		t.Fatal("silent peer accepted")
	}
	if time.Since(start) > 5*time.Second {
		t.Fatal("deadline not applied")
	}
}

func TestCodes(t *testing.T) {
	code, err := NewCode()
	if err != nil || len(code) != CodeDigits {
		t.Fatal(code, err)
	}
	if got := FormatCode("482190673315"); got != "4821-9067-3315" {
		t.Fatal(got)
	}
	if got, err := ParseCode(" 4821 9067-3315\r\n"); err != nil || got != "482190673315" {
		t.Fatal(got, err)
	}
	for _, bad := range []string{"4821-9067-331", "4821-9067-33150", "4821-9067-331x", ""} {
		if _, err := ParseCode(bad); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}
