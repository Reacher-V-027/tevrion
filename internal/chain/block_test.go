package chain

import (
	"testing"

	"github.com/Reacher-V-027/tevrion/internal/sig"
)

func TestChainBlocks(t *testing.T) {
	priv, err := sig.NewKey()
	if err != nil {
		t.Fatal(err)
	}
	addr := AddressFromPubKey(sig.PublicKeyBytes(priv))

	c := NewChain(100)
	l := c.Ledger()
	l.CreateAccount(addr)
	l.CreateAccount(testFriend)
	if err := l.mint(addr, 10*Unit); err != nil {
		t.Fatal(err)
	}

	// 1) a valid block grows the chain
	tx1 := SignTransaction(priv, Transaction{From: addr, To: testFriend, Amount: Unit, Nonce: 1})
	if _, err := c.AddBlock([]SignedTransaction{tx1}, 101); err != nil {
		t.Fatalf("valid block rejected: %v", err)
	}
	if c.Len() != 2 {
		t.Fatalf("chain length %d, want 2", c.Len())
	}

	// 2) a block with one bad transaction is rejected completely
	good := SignTransaction(priv, Transaction{From: addr, To: testFriend, Amount: Unit, Nonce: 2})
	bad := SignTransaction(priv, Transaction{From: addr, To: testFriend, Amount: Unit, Nonce: 3})
	bad.Tx.Amount = 5 * Unit
	if _, err := c.AddBlock([]SignedTransaction{good, bad}, 200); err == nil {
		t.Fatal("block with bad transaction was accepted")
	}
	if c.Len() != 2 {
		t.Fatalf("chain length %d after rejection, want 2", c.Len())
	}
	acc, err := l.GetAccount(testFriend)
	if err != nil {
		t.Fatal(err)
	}
	if acc.Balance != Unit {
		t.Fatalf("friend balance %d after rejection, want %d", acc.Balance, Unit)
	}

	// 3) block time cannot go backwards
	if _, err := c.AddBlock([]SignedTransaction{good}, 50); err == nil {
		t.Fatal("block with earlier time was accepted")
	}
	if c.Len() != 2 {
		t.Fatalf("chain length %d after time rejection, want 2", c.Len())
	}

	// 4) tampering with an old block is detected
	if _, err := c.AddBlock([]SignedTransaction{good}, 300); err != nil {
		t.Fatalf("valid block rejected: %v", err)
	}
	if err := c.Verify(); err != nil {
		t.Fatalf("clean chain failed verify: %v", err)
	}
	c.blocks[1].Txs[0].Tx.Amount = 9 * Unit
	if err := c.Verify(); err == nil {
		t.Fatal("tampering not detected")
	}
}
