package p2p

import (
	"testing"
	"time"

	"github.com/Reacher-V-027/tevrion/internal/chain"
	"github.com/Reacher-V-027/tevrion/internal/sig"
)

func waitLen(n *SyncNode, want int) bool {
	deadline := time.Now().Add(3 * time.Second)
	for n.chain.Len() < want && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	return n.chain.Len() == want
}

func TestMineFromPool(t *testing.T) {
	ca := chain.NewChain(1000)
	na := NewSyncNode(ca)
	nb := NewSyncNode(chain.NewChain(1000))
	addrB, err := nb.Start("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer nb.Stop()
	na.AddPeer(addrB)

	priv, err := sig.NewKey()
	if err != nil {
		t.Fatal(err)
	}
	addr := chain.AddressFromPubKey(sig.PublicKeyBytes(priv))
	if err := ca.Ledger().CreateAccount(addr); err != nil {
		t.Fatal(err)
	}
	if err := ca.Ledger().CreateAccount(testFriend); err != nil {
		t.Fatal(err)
	}

	// Fund the sender with a mined block reward.
	// Fund the sender: a reward becomes spendable only after MaturityDepth blocks.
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

	stx := chain.SignTransaction(priv, chain.Transaction{From: addr, To: testFriend, Amount: chain.Unit, Nonce: 1, Fee: MinRelayFee})
	if err := na.SubmitTx(stx); err != nil {
		t.Fatal(err)
	}

	blk, err := na.MineBlock(addr, 3000)
	if err != nil {
		t.Fatal(err)
	}
	if len(blk.Txs) != 1 {
		t.Fatalf("expected 1 transaction in block, got %d", len(blk.Txs))
	}
	if len(na.Pool()) != 0 {
		t.Fatal("mined transaction was not removed from the pool")
	}
	if ca.Len() != chain.MaturityDepth+3 {
		t.Fatalf("unexpected chain length, got %d", ca.Len())
	}
	if !waitLen(nb, chain.MaturityDepth+3) {
		t.Fatal("peer did not receive the mined block")
	}
}
