package chain

import (
	"bytes"
	"testing"

	"github.com/Reacher-V-027/tevrion/internal/sig"
)

func TestOtherNetworkSignatureRefused(t *testing.T) {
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

	tx := Transaction{From: addr, To: testFriend, Amount: Unit, Nonce: 1}

	// the same transaction, signed for a different network
	other := bytes.Replace(tx.SigningBytes(), []byte(ChainID), []byte("tevrion-mainnet-1"), 1)
	foreign := SignedTransaction{
		Tx:        tx,
		PubKey:    sig.PublicKeyBytes(priv),
		Signature: sig.Sign(priv, other),
	}
	if err := l.TransferSigned(foreign); err == nil {
		t.Fatal("signature made for another network was accepted")
	}

	acc, err := l.GetAccount(testFriend)
	if err != nil {
		t.Fatal(err)
	}
	if acc.Balance != 0 {
		t.Fatalf("friend balance %d, want 0", acc.Balance)
	}
}
