package sig

import (
	"bytes"
	"testing"
)

func TestMLDSARoundTrip(t *testing.T) {
	seed, err := NewMLDSASeed()
	if err != nil {
		t.Fatal(err)
	}
	pub, err := MLDSAPublicKey(seed)
	if err != nil {
		t.Fatal(err)
	}
	msg := []byte("tevrion test message")
	s, err := MLDSASign(seed, msg)
	if err != nil {
		t.Fatal(err)
	}
	if !MLDSAVerify(pub, msg, s) {
		t.Fatal("valid signature was refused")
	}
	if MLDSAVerify(pub, []byte("another message"), s) {
		t.Fatal("signature accepted for another message")
	}
	bad := append([]byte(nil), s...)
	bad[10] ^= 1
	if MLDSAVerify(pub, msg, bad) {
		t.Fatal("tampered signature was accepted")
	}
	otherSeed, _ := NewMLDSASeed()
	otherPub, _ := MLDSAPublicKey(otherSeed)
	if MLDSAVerify(otherPub, msg, s) {
		t.Fatal("signature accepted under another key")
	}
}

func TestMLDSASizes(t *testing.T) {
	seed, _ := NewMLDSASeed()
	pub, _ := MLDSAPublicKey(seed)
	s, _ := MLDSASign(seed, []byte("x"))
	t.Logf("seed %d, public key %d, signature %d", len(seed), len(pub), len(s))
	if len(seed) != 32 || len(pub) != 1952 || len(s) != 3309 {
		t.Fatalf("unexpected sizes: %d %d %d", len(seed), len(pub), len(s))
	}
}

func TestMLDSADeterministic(t *testing.T) {
	seed, _ := NewMLDSASeed()
	pubA, _ := MLDSAPublicKey(seed)
	pubB, _ := MLDSAPublicKey(seed)
	if !bytes.Equal(pubA, pubB) {
		t.Fatal("same seed gave different public keys")
	}
	a, _ := MLDSASign(seed, []byte("m"))
	b, _ := MLDSASign(seed, []byte("m"))
	if !bytes.Equal(a, b) {
		t.Fatal("deterministic signing gave different signatures")
	}
}

func TestMLDSAGarbageInput(t *testing.T) {
	if MLDSAVerify(nil, []byte("m"), nil) {
		t.Fatal("empty input accepted")
	}
	if MLDSAVerify([]byte("short"), []byte("m"), []byte("short")) {
		t.Fatal("garbage input accepted")
	}
}
