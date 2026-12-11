package walletseed

import (
	"bytes"
	"testing"
)

func entropyOf(n byte) []byte {
	return bytes.Repeat([]byte{n}, EntropyLen)
}

func TestDeriveDeterministic(t *testing.T) {
	a1, b1, err := Derive(entropyOf(1))
	if err != nil {
		t.Fatal(err)
	}
	a2, b2, err := Derive(entropyOf(1))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a1, a2) || !bytes.Equal(b1, b2) {
		t.Fatal("same secret must give the same keys")
	}
	if len(a1) != 32 || len(b1) != 32 {
		t.Fatal("both outputs must be 32 bytes")
	}
}

func TestDeriveSeparated(t *testing.T) {
	a, b, err := Derive(entropyOf(1))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(a, b) {
		t.Fatal("ECDSA key and ML-DSA seed must differ")
	}
	a2, b2, err := Derive(entropyOf(2))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(a, a2) || bytes.Equal(b, b2) {
		t.Fatal("different secrets must give different keys")
	}
	if bytes.Equal(a, entropyOf(1)) || bytes.Equal(b, entropyOf(1)) {
		t.Fatal("outputs must not equal the secret")
	}
}

func TestDeriveBadLength(t *testing.T) {
	for _, n := range []int{0, 16, 31, 33, 64} {
		if _, _, err := Derive(make([]byte, n)); err == nil {
			t.Fatalf("length %d must be refused", n)
		}
	}
}
