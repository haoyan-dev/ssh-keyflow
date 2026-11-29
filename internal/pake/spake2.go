// Package pake is SPAKE2 (RFC 9382) with the SPAKE2-P256-SHA256-HKDF-HMAC
// ciphersuite, used by fleet join and fleet approve to authenticate each
// other with a short one-time code.
package pake

import (
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"

	"filippo.io/nistec"
	"golang.org/x/crypto/scrypt"
)

// Role is the SPAKE2 party: A sends pA = w*M + X, B sends pB = w*N + Y.
type Role int

const (
	A Role = iota
	B
)

// M and N are the P-256 points of RFC 9382 §6.
var (
	pointM = mustPoint("02886e2f97ace46e55ba9dd7242579f2993b64e16ef3dcab95afd497333d8fa12f")
	pointN = mustPoint("03d8bbd6c639c62937b04d997f38c3770719c629d7014d49a24b4f98baa1292b49")
	// order is the order p of the P-256 group (cofactor 1).
	order, _ = new(big.Int).SetString("ffffffff00000000ffffffffffffffffbce6faada7179e84f3b9cac2fc632551", 16)
)

func mustPoint(text string) *nistec.P256Point {
	data, err := hex.DecodeString(text)
	if err != nil {
		panic(err)
	}
	point, err := nistec.NewP256Point().SetBytes(data)
	if err != nil {
		panic(err)
	}
	return point
}

// scalar is a value mod p as the 32-byte big-endian form nistec takes.
func scalar(value *big.Int) []byte {
	return value.FillBytes(make([]byte, 32))
}

// Password derives w from the code: scrypt (N=32768, r=8, p=1) with salt,
// 40 bytes (64 bits longer than p, RFC 9382 §3.2), reduced mod p.
func Password(code, salt string) ([]byte, error) {
	derived, err := scrypt.Key([]byte(code), []byte(salt), 1<<15, 8, 1, 40)
	if err != nil {
		return nil, err
	}
	return scalar(new(big.Int).Mod(new(big.Int).SetBytes(derived), order)), nil
}

// Exchange is one party's side of one SPAKE2 run. It must not be reused.
type Exchange struct {
	role     Role
	idA, idB string
	aad      []byte
	w        []byte
	secret   []byte
	message  []byte
	finished bool
}

// Start begins an exchange with w from Password; Message is sent to the peer.
func Start(role Role, idA, idB string, w, aad []byte) (*Exchange, error) {
	random, err := rand.Int(rand.Reader, new(big.Int).Sub(order, big.NewInt(1)))
	if err != nil {
		return nil, err
	}
	return start(role, idA, idB, w, aad, scalar(random.Add(random, big.NewInt(1))))
}

func start(role Role, idA, idB string, w, aad, secret []byte) (*Exchange, error) {
	if len(w) != 32 {
		return nil, errors.New("w must be 32 bytes")
	}
	blind := pointM
	if role == B {
		blind = pointN
	}
	public, err := nistec.NewP256Point().ScalarBaseMult(secret)
	if err != nil {
		return nil, err
	}
	masked, err := nistec.NewP256Point().ScalarMult(blind, w)
	if err != nil {
		return nil, err
	}
	message := nistec.NewP256Point().Add(masked, public).Bytes()
	return &Exchange{role: role, idA: idA, idB: idB, aad: aad, w: w, secret: secret, message: message}, nil
}

// Message is this party's pA or pB, an uncompressed point.
func (exchange *Exchange) Message() []byte { return append([]byte(nil), exchange.message...) }

// Keys are the outputs of a finished exchange.
type Keys struct {
	// Shared is Ke, the shared secret; use it only after Verify succeeds.
	Shared []byte
	// Confirm is this party's confirmation message (cA or cB) to send.
	Confirm []byte
	expect  []byte
}

// Verify compares the peer's confirmation in constant time.
func (keys Keys) Verify(confirm []byte) bool { return hmac.Equal(keys.expect, confirm) }

// Finish takes the peer's message and derives the keys (RFC 9382 §3.3, §4).
func (exchange *Exchange) Finish(peer []byte) (Keys, error) {
	if exchange.finished {
		return Keys{}, errors.New("exchange already finished")
	}
	exchange.finished = true
	if len(peer) != 65 || peer[0] != 4 {
		return Keys{}, errors.New("peer message is not an uncompressed P-256 point")
	}
	point, err := nistec.NewP256Point().SetBytes(peer)
	if err != nil {
		return Keys{}, fmt.Errorf("peer message: %w", err)
	}
	if point.IsInfinity() == 1 {
		return Keys{}, errors.New("peer message is the identity")
	}
	blind := pointN
	if exchange.role == B {
		blind = pointM
	}
	masked, err := nistec.NewP256Point().ScalarMult(blind, exchange.w)
	if err != nil {
		return Keys{}, err
	}
	unmasked := nistec.NewP256Point().Add(point, nistec.NewP256Point().Negate(masked))
	shared, err := nistec.NewP256Point().ScalarMult(unmasked, exchange.secret)
	if err != nil {
		return Keys{}, err
	}
	if shared.IsInfinity() == 1 {
		return Keys{}, errors.New("shared point is the identity")
	}
	pA, pB := exchange.message, peer
	if exchange.role == B {
		pA, pB = peer, exchange.message
	}
	transcript := Transcript([]byte(exchange.idA), []byte(exchange.idB), pA, pB, shared.Bytes(), exchange.w)
	return keys(exchange.role, transcript, exchange.aad)
}

// Transcript is TT: each field prefixed with its 8-byte little-endian length.
func Transcript(fields ...[]byte) []byte {
	var out []byte
	for _, field := range fields {
		out = binary.LittleEndian.AppendUint64(out, uint64(len(field)))
		out = append(out, field...)
	}
	return out
}

// schedule is Ke, Ka, KcA and KcB of a transcript.
func schedule(transcript, aad []byte) (ke, ka, kcA, kcB []byte, err error) {
	digest := sha256.Sum256(transcript)
	ke, ka = digest[:16], digest[16:]
	confirmation, err := hkdf.Key(sha256.New, ka, nil, "ConfirmationKeys"+string(aad), 32)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	return ke, ka, confirmation[:16], confirmation[16:], nil
}

func keys(role Role, transcript, aad []byte) (Keys, error) {
	ke, _, kcA, kcB, err := schedule(transcript, aad)
	if err != nil {
		return Keys{}, err
	}
	cA, cB := mac(kcA, transcript), mac(kcB, transcript)
	if role == A {
		return Keys{Shared: ke, Confirm: cA, expect: cB}, nil
	}
	return Keys{Shared: ke, Confirm: cB, expect: cA}, nil
}

func mac(key, data []byte) []byte {
	h := hmac.New(sha256.New, key)
	h.Write(data)
	return h.Sum(nil)
}
