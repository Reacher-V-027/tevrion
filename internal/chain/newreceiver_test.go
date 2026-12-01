package chain

import (
	"strings"
	"testing"
)

func TestTransferCreatesReceiverAccount(t *testing.T) {
	l := NewLedger()
	from := strings.Repeat("a", 40)
	to := strings.Repeat("c", 40)
	if err := l.CreateAccount(from); err != nil {
		t.Fatal(err)
	}
	if err := l.MintForTest(from, 1000); err != nil {
		t.Fatal(err)
	}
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
