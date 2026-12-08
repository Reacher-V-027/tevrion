package p2p

import (
	"encoding/json"
	"net"
	"testing"
	"time"
)

func TestAllowAction(t *testing.T) {
	now := time.Now()
	if !allowAction("t:1", time.Minute, now) {
		t.Fatal("first action must pass")
	}
	if allowAction("t:1", time.Minute, now.Add(time.Second)) {
		t.Fatal("second action inside the gap must be refused")
	}
	if !allowAction("t:1", time.Minute, now.Add(2*time.Minute)) {
		t.Fatal("action after the gap must pass")
	}
}

func TestServePeersShareTried(t *testing.T) {
	n := NewSyncNode(nil)
	b := NewPeerBook("")
	b.MarkGood("60.0.0.1:9333", 1)
	b.AddNew("61.0.0.1:9333", "src")
	n.book = b
	ask := func() Response {
		c1, c2 := net.Pipe()
		go func() {
			n.servePeers(c1, "70.0.0.1")
			c1.Close()
		}()
		defer c2.Close()
		var resp Response
		if err := json.NewDecoder(c2).Decode(&resp); err != nil {
			t.Fatal(err)
		}
		return resp
	}
	first := ask()
	if first.Type != "peers" || len(first.Peers) != 1 || first.Peers[0] != "60.0.0.1:9333" {
		t.Fatalf("first reply: %+v", first)
	}
	if second := ask(); len(second.Peers) != 0 {
		t.Fatalf("second reply inside the gap must be empty: %+v", second)
	}
}

func TestAnnounceMustMatchSender(t *testing.T) {
	n := NewSyncNode(nil)
	b := NewPeerBook("")
	n.book = b
	n.verifyAnnounce("9.9.9.9", "8.8.8.8:9333")
	n.verifyAnnounce("9.9.9.9", "10.0.0.1:9333")
	n.verifyAnnounce("not-an-ip", "8.8.8.8:9333")
	if tr, fr := b.Counts(); tr+fr != 0 {
		t.Fatalf("book must stay empty: tried=%d fresh=%d", tr, fr)
	}
}
