package chain

import (
	"bytes"
	"strings"
	"testing"

	"github.com/Reacher-V-027/tevrion/internal/sig"
	"github.com/decred/dcrd/dcrec/secp256k1/v4"
)

func hybridTestKeys(t *testing.T, n byte) (*secp256k1.PrivateKey, []byte, []byte) {
	t.Helper()
	priv := secp256k1.PrivKeyFromBytes(bytes.Repeat([]byte{n}, 32))
	seed := bytes.Repeat([]byte{n + 100}, 32)
	pub, err := sig.HybridPublicKey(priv, seed)
	if err != nil {
		t.Fatal(err)
	}
	return priv, seed, pub
}

func testTx(from string) Transaction {
	return Transaction{
		From:   from,
		To:     strings.Repeat("b", 40),
		Amount: 5,
		Fee:    1,
		Nonce:  1,
	}
}

func TestIsValidAddressBothTypes(t *testing.T) {
	if !IsValidAddress(strings.Repeat("a", 40)) {
		t.Fatal("type 1 address refused")
	}
	if !IsValidAddress(strings.Repeat("a", 64)) {
		t.Fatal("type 2 address refused")
	}
	bad := []string{
		"",
		strings.Repeat("a", 39),
		strings.Repeat("a", 41),
		strings.Repeat("a", 63),
		strings.Repeat("a", 65),
		strings.Repeat("A", 40),
		strings.Repeat("A", 64),
		strings.Repeat("g", 64),
	}
	for _, s := range bad {
		if IsValidAddress(s) {
			t.Fatalf("accepted bad address %q", s)
		}
	}
}

func TestHybridAddressShape(t *testing.T) {
	_, _, pub1 := hybridTestKeys(t, 1)
	_, _, pub2 := hybridTestKeys(t, 2)
	if len(pub1) != HybridPubKeyLen {
		t.Fatalf("hybrid public key is %d bytes, constant says %d", len(pub1), HybridPubKeyLen)
	}
	a1 := AddressFromPubKey(pub1)
	if len(a1) != 64 || AddressType(a1) != AddrTypeHybrid || !IsValidAddress(a1) {
		t.Fatalf("bad type 2 address %q", a1)
	}
	if a1 != AddressFromPubKey(pub1) {
		t.Fatal("address is not deterministic")
	}
	if a1 == AddressFromPubKey(pub2) {
		t.Fatal("two keys gave one address")
	}
}

func TestHybridTransactionAccepted(t *testing.T) {
	priv, seed, pub := hybridTestKeys(t, 1)
	stx, err := SignHybridTransaction(priv, seed, testTx(AddressFromPubKey(pub)))
	if err != nil {
		t.Fatal(err)
	}
	if err := stx.CheckSignature(); err != nil {
		t.Fatalf("valid hybrid transaction refused: %v", err)
	}
}

func TestLegacyKeyCannotSpoofHybridAddress(t *testing.T) {
	_, _, hybridPub := hybridTestKeys(t, 1)
	victim := AddressFromPubKey(hybridPub)

	attacker := secp256k1.PrivKeyFromBytes(bytes.Repeat([]byte{9}, 32))
	stx := SignTransaction(attacker, testTx(victim))
	if err := stx.CheckSignature(); err == nil {
		t.Fatal("a type 1 key acted for a type 2 address")
	}
}

func TestHybridKeyCannotUseLegacyAddress(t *testing.T) {
	priv, seed, _ := hybridTestKeys(t, 1)
	legacy := AddressFromPubKey(sig.PublicKeyBytes(priv))
	stx, err := SignHybridTransaction(priv, seed, testTx(legacy))
	if err != nil {
		t.Fatal(err)
	}
	if err := stx.CheckSignature(); err == nil {
		t.Fatal("a hybrid key acted for a type 1 address")
	}
}

func TestHybridTamperedAndHalfSignaturesRefused(t *testing.T) {
	priv, seed, pub := hybridTestKeys(t, 1)
	from := AddressFromPubKey(pub)
	stx, err := SignHybridTransaction(priv, seed, testTx(from))
	if err != nil {
		t.Fatal(err)
	}

	changed := stx
	changed.Tx.Amount = 6
	if changed.CheckSignature() == nil {
		t.Fatal("changed amount accepted")
	}

	flipped := stx
	flipped.Signature = append([]byte(nil), stx.Signature...)
	flipped.Signature[len(flipped.Signature)-1] ^= 1
	if flipped.CheckSignature() == nil {
		t.Fatal("damaged ML-DSA part accepted")
	}

	flipped2 := stx
	flipped2.Signature = append([]byte(nil), stx.Signature...)
	flipped2.Signature[0] ^= 1
	if flipped2.CheckSignature() == nil {
		t.Fatal("damaged ECDSA part accepted")
	}

	// Right ECDSA key, wrong ML-DSA seed: must fail, ECDSA alone is not enough.
	other := bytes.Repeat([]byte{77}, 32)
	forged, err := SignHybridTransaction(priv, other, testTx(from))
	if err != nil {
		t.Fatal(err)
	}
	forged.PubKey = pub
	if forged.CheckSignature() == nil {
		t.Fatal("signature with the wrong ML-DSA key accepted")
	}
}
