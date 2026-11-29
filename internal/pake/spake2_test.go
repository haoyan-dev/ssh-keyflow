package pake

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"filippo.io/nistec"
)

type rfcVector struct {
	A, B                                                           string
	w, x, pa, y, pb, k, tt, hashtt, ke, ka, kca, kcb, aconf, bconf string
}

func unhex(t *testing.T, text string) []byte {
	t.Helper()
	data, err := hex.DecodeString(text)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestRFC9382Vectors(t *testing.T) {
	for _, vector := range rfcVectors {
		t.Run("A="+vector.A+",B="+vector.B, func(t *testing.T) {
			check := func(name string, got []byte, want string) {
				t.Helper()
				if !bytes.Equal(got, unhex(t, want)) {
					t.Errorf("%s = %x, want %s", name, got, want)
				}
			}
			w := unhex(t, vector.w)
			a, err := start(A, vector.A, vector.B, w, nil, unhex(t, vector.x))
			if err != nil {
				t.Fatal(err)
			}
			b, err := start(B, vector.A, vector.B, w, nil, unhex(t, vector.y))
			if err != nil {
				t.Fatal(err)
			}
			check("pA", a.Message(), vector.pa)
			check("pB", b.Message(), vector.pb)

			transcript := Transcript([]byte(vector.A), []byte(vector.B), unhex(t, vector.pa), unhex(t, vector.pb), unhex(t, vector.k), w)
			check("TT", transcript, vector.tt)
			digest := sha256.Sum256(transcript)
			check("Hash(TT)", digest[:], vector.hashtt)
			ke, ka, kcA, kcB, err := schedule(transcript, nil)
			if err != nil {
				t.Fatal(err)
			}
			check("Ke", ke, vector.ke)
			check("Ka", ka, vector.ka)
			check("KcA", kcA, vector.kca)
			check("KcB", kcB, vector.kcb)

			keysA, err := a.Finish(b.Message())
			if err != nil {
				t.Fatal(err)
			}
			keysB, err := b.Finish(a.Message())
			if err != nil {
				t.Fatal(err)
			}
			check("A Ke", keysA.Shared, vector.ke)
			check("B Ke", keysB.Shared, vector.ke)
			check("A conf", keysA.Confirm, vector.aconf)
			check("B conf", keysB.Confirm, vector.bconf)
			if !keysA.Verify(keysB.Confirm) || !keysB.Verify(keysA.Confirm) {
				t.Error("confirmations do not verify")
			}
		})
	}
}

func run(t *testing.T, codeA, codeB string, aad []byte) (Keys, Keys) {
	t.Helper()
	wA, err := Password(codeA, "salt")
	if err != nil {
		t.Fatal(err)
	}
	wB, err := Password(codeB, "salt")
	if err != nil {
		t.Fatal(err)
	}
	a, err := Start(A, "a", "b", wA, aad)
	if err != nil {
		t.Fatal(err)
	}
	b, err := Start(B, "a", "b", wB, aad)
	if err != nil {
		t.Fatal(err)
	}
	keysA, err := a.Finish(b.Message())
	if err != nil {
		t.Fatal(err)
	}
	keysB, err := b.Finish(a.Message())
	if err != nil {
		t.Fatal(err)
	}
	return keysA, keysB
}

func TestRandomExchange(t *testing.T) {
	keysA, keysB := run(t, "123456789012", "123456789012", []byte("aad"))
	if !keysB.Verify(keysA.Confirm) || !keysA.Verify(keysB.Confirm) || !bytes.Equal(keysA.Shared, keysB.Shared) {
		t.Fatal("same code did not agree")
	}
	keysA, keysB = run(t, "123456789012", "123456789013", []byte("aad"))
	if keysB.Verify(keysA.Confirm) || keysA.Verify(keysB.Confirm) {
		t.Fatal("different codes verified")
	}
}

func TestPasswordIsScalar(t *testing.T) {
	w, err := Password("000000000000", "ssh-keyflow fleet join v1")
	if err != nil || len(w) != 32 {
		t.Fatal(err, len(w))
	}
	other, _ := Password("000000000001", "ssh-keyflow fleet join v1")
	if bytes.Equal(w, other) {
		t.Fatal("codes collide")
	}
}

func TestFinishRejectsBadPoints(t *testing.T) {
	w, _ := Password("1", "salt")
	identity := append([]byte{4}, make([]byte, 64)...)
	offCurve := append([]byte{4}, bytes.Repeat([]byte{1}, 64)...)
	compressed := pointM.BytesCompressed()
	for name, peer := range map[string][]byte{"identity": identity, "off curve": offCurve, "compressed": compressed, "empty": nil, "infinity": {0}} {
		exchange, err := Start(A, "a", "b", w, nil)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := exchange.Finish(peer); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
	// pB = w*N is a valid point, but unmasking it gives the identity.
	masked, err := nistec.NewP256Point().ScalarMult(pointN, w)
	if err != nil {
		t.Fatal(err)
	}
	exchange, _ := Start(A, "a", "b", w, nil)
	if _, err := exchange.Finish(masked.Bytes()); err == nil {
		t.Error("w*N accepted")
	}
}

func TestFinishOnce(t *testing.T) {
	w, _ := Password("1", "salt")
	a, _ := Start(A, "a", "b", w, nil)
	b, _ := Start(B, "a", "b", w, nil)
	if _, err := a.Finish(b.Message()); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Finish(b.Message()); err == nil {
		t.Fatal("second Finish accepted")
	}
}
