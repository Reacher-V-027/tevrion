package main

import (
	"strings"
	"testing"

	"github.com/Reacher-V-027/tevrion/internal/chain"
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
	if len(classic.raw()) != 32 || len(classic.address()) != 40 {
		t.Fatal("classic key must be 32 bytes with a 40 character address")
	}
	if len(hybrid.raw()) != 64 || len(hybrid.address()) != 64 {
		t.Fatal("hybrid key must be 64 bytes with a 64 character address")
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

func TestWalletKeyBadLength(t *testing.T) {
	for _, n := range []int{0, 1, 31, 33, 48, 63, 65, 96} {
		if _, err := parseWalletKey(make([]byte, n)); err == nil {
			t.Fatalf("length %d must be refused", n)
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
		if err := chain.CheckSignature(stx); err != nil {
			t.Fatal("a fresh signature must verify:", err)
		}
		if stx.SizeBytes() > chain.MaxTxBytes {
			t.Fatal("transaction must fit the size limit")
		}
		stx.Tx.Amount++
		if err := chain.CheckSignature(stx); err == nil {
			t.Fatal("a changed transaction must be refused")
		}
	}
}

func TestHybridKeyFileRoundTrip(t *testing.T) {
	k, err := newWalletKey(true)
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
		t.Fatal("hybrid key must survive encryption")
	}
}
