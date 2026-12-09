//go:build tevtest

package p2p

import (
	"testing"
	"time"
)

func waitHas(b *PeerBook, addr string) bool {
	for i := 0; i < 50; i++ {
		if b.Has(addr) {
			return true
		}
		time.Sleep(100 * time.Millisecond)
	}
	return false
}

func startTestNode(t *testing.T) (*SyncNode, string) {
	t.Helper()
	n := NewSyncNode(nil)
	n.book = NewPeerBook("")
	addr, err := n.Start("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(n.Stop)
	return n, addr
}
func TestLivePeerExchange(t *testing.T) {
	a, addrA := startTestNode(t)
	b, addrB := startTestNode(t)

	// B syncs with A as a normal round would, so A becomes a tried address.
	b.book.MarkGood(addrA, time.Now().Unix())

	// A third party asks B for peers and must find A. This goes first
	// because all test nodes share the host 127.0.0.1 and the ask gap.
	list, err := askPeers(addrB)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, p := range list {
		if p == addrA {
			found = true
		}
	}
	if !found {
		t.Fatalf("B did not share A: %v", list)
	}

	// B announces its address to A, A probes B and keeps it.
	b.AddPeer(addrA)
	b.Announce(addrB)
	if !waitHas(a.book, addrB) {
		t.Fatal("A did not keep the announced address of B")
	}
}
	// B syncs with A as a normal round would, so A becomes a tried address.
	b.book.MarkGood(addrA, time.Now().Unix())

	// A third party asks B for peers and must find A.
	list, err := askPeers(addrB)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, p := range list {
		if p == addrA {
			found = true
		}
	}
	if !found {
		t.Fatalf("B did not share A: %v", list)
	}
}
