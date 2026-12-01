package p2p

import (
	"testing"

	"github.com/Reacher-V-027/tevrion/internal/chain"
)

func reorgNoSetup(c *chain.Chain) error { return nil }

// reorgTestChain builds a chain with n blocks. A different offset
// gives different timestamps, so the blocks (and hashes) differ.
func reorgTestChain(t *testing.T, n int, offset int64) *chain.Chain {
	t.Helper()
	c := chain.NewChain(1000)
	for i := 1; i <= n; i++ {
		if _, err := c.AddBlock(nil, int64(1000+i*60)+offset); err != nil {
			t.Fatal(err)
		}
	}
	return c
}

func TestSyncWithReorgHeavier(t *testing.T) {
	server := reorgTestChain(t, 5, 0)
	srv := NewSyncNode(server)
	addr, err := srv.Start("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Stop()

	client := reorgTestChain(t, 3, 7)
	node := NewSyncNode(client)
	if _, err := node.SyncWithReorg(addr, reorgNoSetup); err != nil {
		t.Fatal(err)
	}
	if client.Len() != server.Len() {
		t.Fatalf("length %d, want %d", client.Len(), server.Len())
	}
	if client.Tip().Hash != server.Tip().Hash {
		t.Fatal("client did not switch to the heavier chain")
	}
}

func TestSyncWithReorgLighterRefused(t *testing.T) {
	server := reorgTestChain(t, 3, 0)
	srv := NewSyncNode(server)
	addr, err := srv.Start("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Stop()

	client := reorgTestChain(t, 5, 7)
	before := client.Tip().Hash
	lenBefore := client.Len()
	node := NewSyncNode(client)
	node.SyncWithReorg(addr, reorgNoSetup)
	if client.Tip().Hash != before || client.Len() != lenBefore {
		t.Fatal("client switched to a lighter chain")
	}
}
