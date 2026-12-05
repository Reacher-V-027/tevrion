package sig

import "testing"

func hybridSetup(t *testing.T) ([]byte, []byte, []byte) {
	t.Helper()
	priv, err := NewKey()
	if err != nil {
		t.Fatal(err)
	}
	seed, err := NewMLDSASeed()
	if err != nil {
		t.Fatal(err)
	}
	pub, err := HybridPublicKey(priv, seed)
	if err != nil {
		t.Fatal(err)
	}
	return pub, seedAndKey(priv, seed), nil
}

// seedAndKey is only used to keep the helper small; see the tests below.
func seedAndKey(priv interface{}, seed []byte) []byte { return seed }

func TestHybridRoundTrip(t *testing.T) {
	priv, _ := NewKey()
	seed, _ := NewMLDSASeed()
	pub, err := HybridPublicKey(priv, seed)
	if err != nil {
		t.Fatal(err)
	}
	msg := []byte("tevrion hybrid message")
	s, err := HybridSign(priv, seed, msg)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("hybrid public key %d bytes, signature %d bytes", len(pub), len(s))
	if len(pub) != 1985 {
		t.Fatalf("unexpected public key size %d", len(pub))
	}
	if !HybridVerify(pub, msg, s) {
		t.Fatal("valid hybrid signature was refused")
	}
	if HybridVerify(pub, []byte("another message"), s) {
		t.Fatal("accepted for another message")
	}
}

func TestHybridBothMustVerify(t *testing.T) {
	priv, _ := NewKey()
	seed, _ := NewMLDSASeed()
	pub, _ := HybridPublicKey(priv, seed)
	msg := []byte("both locks")
	other := []byte("other message")

	good, _ := HybridSign(priv, seed, msg)

	// 1) valid ECDSA part, ML-DSA part signed for another message
	mOther, _ := MLDSASign(seed, other)
	ec := append([]byte(nil), good[:len(good)-MLDSASigLen]...)
	if HybridVerify(pub, msg, append(ec, mOther...)) {
		t.Fatal("accepted with a wrong ML-DSA part")
	}

	// 2) valid ML-DSA part, ECDSA part signed for another message
	ecOther := Sign(priv, other)
	ml := good[len(good)-MLDSASigLen:]
	if HybridVerify(pub, msg, append(append([]byte(nil), ecOther...), ml...)) {
		t.Fatal("accepted with a wrong ECDSA part")
	}

	// 3) flipping one byte in each half
	bad := append([]byte(nil), good...)
	bad[5] ^= 1
	if HybridVerify(pub, msg, bad) {
		t.Fatal("accepted with a damaged ECDSA part")
	}
	bad = append([]byte(nil), good...)
	bad[len(bad)-10] ^= 1
	if HybridVerify(pub, msg, bad) {
		t.Fatal("accepted with a damaged ML-DSA part")
	}
}

func TestHybridWrongKeyAndBadLengths(t *testing.T) {
	priv, _ := NewKey()
	seed, _ := NewMLDSASeed()
	pub, _ := HybridPublicKey(priv, seed)
	msg := []byte("m")
	s, _ := HybridSign(priv, seed, msg)

	priv2, _ := NewKey()
	seed2, _ := NewMLDSASeed()
	pub2, _ := HybridPublicKey(priv2, seed2)
	if HybridVerify(pub2, msg, s) {
		t.Fatal("accepted under another key")
	}
	if HybridVerify(pub[:100], msg, s) {
		t.Fatal("accepted a short public key")
	}
	if HybridVerify(pub, msg, s[:MLDSASigLen]) {
		t.Fatal("accepted a signature without the ECDSA part")
	}
	if HybridVerify(nil, nil, nil) {
		t.Fatal("accepted empty input")
	}
}
