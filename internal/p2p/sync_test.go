package p2p

import (
	"testing"

	"github.com/Reacher-V-027/tevrion/internal/chain"
)

func TestSyncFromPeer(t *testing.T) {
	a := chain.NewChain(1000)
	for i := 1; i <= 3; i++ {
		if _, err := a.AddBlock(nil, int64(1000+i*60)); err != nil {
			t.Fatal(err)
		}
	}
	server := NewSyncNode(a)
	addr, err := server.Start("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer server.Stop()

	b := chain.NewChain(1000)
	client := NewSyncNode(b)
	n, err := client.SyncFrom(addr)
	if err != nil {
		t.Fatal(err)
	}
	if n != 3 {
		t.Fatalf("applied %d blocks, want 3", n)
	}
	if b.Tip().Hash != a.Tip().Hash {
		t.Fatal("tips differ after sync")
	}
}
