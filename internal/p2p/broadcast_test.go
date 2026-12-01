package p2p

import (
	"testing"
	"time"

	"github.com/Reacher-V-027/tevrion/internal/chain"
)

func TestBroadcastBlock(t *testing.T) {
	a := chain.NewChain(1000)
	b := chain.NewChain(1000)
	na := NewSyncNode(a)
	nb := NewSyncNode(b)
	addrB, err := nb.Start("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer nb.Stop()
	na.AddPeer(addrB)

	blk, err := a.AddBlock(nil, 1060)
	if err != nil {
		t.Fatal(err)
	}
	na.Broadcast(blk)

	deadline := time.Now().Add(3 * time.Second)
	for b.Len() < 2 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if b.Len() != 2 || b.Tip().Hash != a.Tip().Hash {
		t.Fatal("block was not broadcast to the peer")
	}
}
