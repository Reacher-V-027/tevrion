package chain

import (
	"testing"

	"github.com/Reacher-V-027/tevrion/internal/sig"
)

func TestTransferSigned(t *testing.T) {
	priv, err := sig.NewKey()
	if err != nil {
		t.Fatal(err)
	}
	addr := AddressFromPubKey(sig.PublicKeyBytes(priv))

	l := NewLedger()
	l.CreateAccount(addr)
	l.CreateAccount(testFriend)
	if err := l.mint(addr, 10*Unit); err != nil {
		t.Fatal(err)
	}

	// 1) a correctly signed transaction is accepted
	good := SignTransaction(priv, Transaction{From: addr, To: testFriend, Amount: Unit, Nonce: 1})
	if err := l.TransferSigned(good); err != nil {
		t.Fatalf("valid signed tx rejected: %v", err)
	}
	acc, err := l.GetAccount(testFriend)
	if err != nil {
		t.Fatal(err)
	}
	if acc.Balance != Unit {
		t.Fatalf("friend balance %d, want %d", acc.Balance, Unit)
	}

	// 2) changing the amount after signing breaks the signature
	bad := SignTransaction(priv, Transaction{From: addr, To: testFriend, Amount: Unit, Nonce: 2})
	bad.Tx.Amount = 5 * Unit
	err = l.TransferSigned(bad)
	if err == nil || err.Error() != "invalid signature" {
		t.Fatalf("tampered tx: got %v", err)
	}

	// 3) a transaction signed by someone else's key is rejected
	other, err := sig.NewKey()
	if err != nil {
		t.Fatal(err)
	}
	forged := SignTransaction(other, Transaction{From: addr, To: testFriend, Amount: Unit, Nonce: 2})
	err = l.TransferSigned(forged)
	if err == nil || err.Error() != "public key does not match sender address" {
		t.Fatalf("forged tx: got %v", err)
	}
}
