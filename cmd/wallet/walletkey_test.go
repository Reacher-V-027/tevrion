package main

import (
	"strings"
	"testing"

	"github.com/Reacher-V-027/tevrion/internal/chain"
	"github.com/Reacher-V-027/tevrion/internal/mnemonic"
)

func testTx(from string) chain.Transaction {
	return chain.Transaction{From: from, To: strings.Repeat("ab", 20), Amount: 5, Fee: 1000, Nonce: 1}
}

func TestWalletKeyTypes(t *testing.T) {
	classic, err := newWalletKey(false)
	if err != nil {
		t.Fatal(err)
	}
	hybrid, err := newWalletKey(true)
	if err != nil {
		t.Fatal(err)
	}
	if len(classic.raw()) != rawKeyLen || len(classic.address()) != 40 {
		t.Fatal("classic key must give a 40 character address")
	}
	if len(hybrid.raw()) != rawKeyLen || len(hybrid.address()) != 64 {
		t.Fatal("hybrid key must give a 64 character address")
	}
	if classic.raw()[0] != typeClassic || hybrid.raw()[0] != typeHybrid {
		t.Fatal("the type byte must match the key type")
	}
	if !chain.IsValidAddress(classic.address()) || !chain.IsValidAddress(hybrid.address()) {
		t.Fatal("both address types must be valid on the network")
	}
}

func TestWalletKeyRoundTrip(t *testing.T) {
	for _, hybrid := range []bool{false, true} {
		k, err := newWalletKey(hybrid)
		if err != nil {
			t.Fatal(err)
		}
		back, err := parseWalletKey(k.raw())
		if err != nil {
			t.Fatal(err)
		}
		if back.address() != k.address() {
			t.Fatal("address must survive a save and load")
		}
	}
}

func TestWalletKeyBadInput(t *testing.T) {
	for _, n := range []int{0, 1, 31, 32, 34, 64, 65, 96} {
		if _, err := parseWalletKey(make([]byte, n)); err == nil {
			t.Fatalf("length %d must be refused", n)
		}
	}
	bad := make([]byte, rawKeyLen)
	bad[0] = 3
	if _, err := parseWalletKey(bad); err == nil {
		t.Fatal("an unknown key type must be refused")
	}
}

func TestSameSecretSameAddress(t *testing.T) {
	entropy := []byte(strings.Repeat("k", 32))
	for _, hybrid := range []bool{false, true} {
		a, err := walletKeyFromEntropy(entropy, hybrid)
		if err != nil {
			t.Fatal(err)
		}
		b, err := walletKeyFromEntropy(entropy, hybrid)
		if err != nil {
			t.Fatal(err)
		}
		if a.address() != b.address() {
			t.Fatal("the same secret must always give the same address")
		}
	}
}

func TestWalletKeyWordsRestore(t *testing.T) {
	for _, hybrid := range []bool{false, true} {
		k, err := newWalletKey(hybrid)
		if err != nil {
			t.Fatal(err)
		}
		words, err := mnemonic.Encode(k.entropy)
		if err != nil {
			t.Fatal(err)
		}
		if len(words) != 24 {
			t.Fatal("a wallet must give exactly 24 words")
		}
		typed := strings.Join(words, " ")
		entropy, err := mnemonic.Decode(mnemonic.Split(typed))
		if err != nil {
			t.Fatal(err)
		}
		back, err := walletKeyFromEntropy(entropy, hybrid)
		if err != nil {
			t.Fatal(err)
		}
		if back.address() != k.address() {
			t.Fatal("the 24 words must rebuild the same address")
		}
	}
}

func TestWalletSignAndVerify(t *testing.T) {
	for _, hybrid := range []bool{false, true} {
		k, err := newWalletKey(hybrid)
		if err != nil {
			t.Fatal(err)
		}
		stx, err := k.sign(testTx(k.address()))
		if err != nil {
			t.Fatal(err)
		}
		if err := stx.CheckSignature(); err != nil {
			t.Fatal("a fresh signature must verify:", err)
		}
		if stx.SizeBytes() > chain.MaxTxBytes {
			t.Fatal("transaction must fit the size limit")
		}
		stx.Tx.Amount++
		if err := stx.CheckSignature(); err == nil {
			t.Fatal("a changed transaction must be refused")
		}
	}
}

func TestKeyFileKeepsWallet(t *testing.T) {
	for _, hybrid := range []bool{false, true} {
		k, err := newWalletKey(hybrid)
		if err != nil {
			t.Fatal(err)
		}
		text, err := encryptKey(k.raw(), "test-password")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := decryptKey(text, "wrong-password"); err == nil {
			t.Fatal("wrong password must be refused")
		}
		raw, err := decryptKey(text, "test-password")
		if err != nil {
			t.Fatal(err)
		}
		back, err := parseWalletKey(raw)
		if err != nil {
			t.Fatal(err)
		}
		if back.address() != k.address() {
			t.Fatal("wallet must survive encryption")
		}
	}
}
