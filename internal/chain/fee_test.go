package chain

import (
	"math"
	"strings"
	"testing"
)

func feeTestLedger(t *testing.T, balance int64) (*Ledger, string, string) {
	t.Helper()
	l := NewLedger()
	from := strings.Repeat("a", 40)
	to := strings.Repeat("b", 40)
	if err := l.CreateAccount(from); err != nil {
		t.Fatal(err)
	}
	if err := l.CreateAccount(to); err != nil {
		t.Fatal(err)
	}
	if err := l.MintForTest(from, balance); err != nil {
		t.Fatal(err)
	}
	return l, from, to
}

func TestFeeSenderPaysAmountPlusFee(t *testing.T) {
	l, from, to := feeTestLedger(t, 1000)
	tx := Transaction{From: from, To: to, Amount: 100, Fee: 5, Nonce: 1}
	if err := l.Transfer(tx); err != nil {
		t.Fatal(err)
	}
	s, _ := l.GetAccount(from)
	r, _ := l.GetAccount(to)
	if s.Balance != 895 {
		t.Fatalf("sender balance %d, want 895", s.Balance)
	}
	if r.Balance != 100 {
		t.Fatalf("receiver balance %d, want 100", r.Balance)
	}
}

func TestFeeRefusedWhenBalanceCoversAmountOnly(t *testing.T) {
	l, from, to := feeTestLedger(t, 100)
	tx := Transaction{From: from, To: to, Amount: 100, Fee: 1, Nonce: 1}
	if err := l.Transfer(tx); err == nil {
		t.Fatal("transfer should fail when balance cannot cover amount plus fee")
	}
	s, _ := l.GetAccount(from)
	r, _ := l.GetAccount(to)
	if s.Balance != 100 || r.Balance != 0 || s.Nonce != 0 {
		t.Fatal("failed transfer must not change any state")
	}
}

func TestFeeOverflowRefused(t *testing.T) {
	l, from, to := feeTestLedger(t, 1000)
	tx := Transaction{From: from, To: to, Amount: math.MaxInt64, Fee: 1, Nonce: 1}
	if err := l.Transfer(tx); err == nil {
		t.Fatal("amount plus fee overflow must be refused")
	}
}
