package p2p

import (
	"testing"
	"time"

	"github.com/Reacher-V-027/tevrion/internal/chain"
	"github.com/Reacher-V-027/tevrion/internal/sig"
)

// newSender creates a key and returns a signing function and the address.
func newSender(t *testing.T) (sign func(chain.Transaction) chain.SignedTransaction, addr string) {
	t.Helper()
	priv, err := sig.NewKey()
	if err != nil {
		t.Fatal(err)
	}
	addr = chain.AddressFromPubKey(sig.PublicKeyBytes(priv))
	sign = func(tx chain.Transaction) chain.SignedTransaction {
		return chain.SignTransaction(priv, tx)
	}
	return sign, addr
}

// fundedNode returns a node whose chain gives addr a spendable balance
// (enough blocks are mined for the first reward to mature).
func fundedNode(t *testing.T, addr string) *SyncNode {
	t.Helper()
	c := chain.NewChain(1000)
	if err := c.Ledger().CreateAccount(addr); err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= chain.MaturityDepth+1; i++ {
		if _, err := c.AddMinedBlock(addr, nil, int64(2000+i)); err != nil {
			t.Fatalf("mining block %d: %v", i, err)
		}
	}
	return NewSyncNode(c)
}

func TestTxRelay(t *testing.T) {
	sign, addr := newSender(t)

	ca := chain.NewChain(1000)
	na := NewSyncNode(ca)
	nb := NewSyncNode(chain.NewChain(1000))
	addrB, err := nb.Start("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer nb.Stop()
	na.AddPeer(addrB)

	// Fund the sender on both nodes: mined blocks are broadcast to nb.
	if err := ca.Ledger().CreateAccount(addr); err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= chain.MaturityDepth+1; i++ {
		fb, err := ca.AddMinedBlock(addr, nil, int64(2000+i))
		if err != nil {
			t.Fatal(err)
		}
		na.Broadcast(fb)
		if !waitLen(nb, i+1) {
			t.Fatalf("peer did not receive block %d", i)
		}
	}

	stx := sign(chain.Transaction{From: addr, To: testFriend, Amount: chain.Unit, Nonce: 1, Fee: MinRelayFee})
	if err := na.SubmitTx(stx); err != nil {
		t.Fatal(err)
	}

	deadline := time.Now().Add(3 * time.Second)
	for len(nb.Pool()) < 1 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if len(nb.Pool()) != 1 {
		t.Fatal("transaction was not relayed")
	}

	bad := stx
	bad.Tx.Amount = chain.Unit * 2
	bad.Tx.Nonce = 2
	na.SubmitTx(bad)
	time.Sleep(300 * time.Millisecond)
	if len(nb.Pool()) != 1 {
		t.Fatal("tampered transaction was accepted")
	}
}

func TestAddTxRejectsUnfundedSender(t *testing.T) {
	sign, addr := newSender(t)
	n := NewSyncNode(chain.NewChain(1000))
	stx := sign(chain.Transaction{From: addr, To: testFriend, Amount: chain.Unit, Nonce: 1, Fee: MinRelayFee})
	if n.AddTx(stx) {
		t.Fatal("transaction from an account that does not exist was accepted")
	}
}

func TestAddTxRejectsInsufficientBalance(t *testing.T) {
	sign, addr := newSender(t)
	n := fundedNode(t, addr)

	rich := sign(chain.Transaction{From: addr, To: testFriend, Amount: chain.Unit * 1000, Nonce: 1, Fee: MinRelayFee})
	if n.AddTx(rich) {
		t.Fatal("transaction larger than the balance was accepted")
	}
	ok := sign(chain.Transaction{From: addr, To: testFriend, Amount: chain.Unit, Nonce: 1, Fee: MinRelayFee})
	if !n.AddTx(ok) {
		t.Fatal("valid funded transaction was rejected")
	}
}

func TestAddTxPerSenderLimit(t *testing.T) {
	sign, addr := newSender(t)
	n := fundedNode(t, addr)

	for i := 1; i <= maxPerSender; i++ {
		stx := sign(chain.Transaction{From: addr, To: testFriend, Amount: chain.Unit, Nonce: uint64(i), Fee: MinRelayFee})
		if !n.AddTx(stx) {
			t.Fatalf("transaction %d was rejected", i)
		}
	}
	extra := sign(chain.Transaction{From: addr, To: testFriend, Amount: chain.Unit, Nonce: uint64(maxPerSender + 1), Fee: MinRelayFee})
	if n.AddTx(extra) {
		t.Fatal("sender exceeded the per-sender pool limit")
	}
}
