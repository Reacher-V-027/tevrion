package p2p

import (
	"bytes"
	"encoding/json"
	"net"
	"testing"
	"time"

	"github.com/Reacher-V-027/tevrion/internal/chain"
)

// sendRaw sends raw bytes to a node and ignores whatever comes back.
func sendRaw(t *testing.T, addr string, payload []byte) {
	t.Helper()
	conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(5 * time.Second))
	conn.Write(payload)
	if tc, ok := conn.(*net.TCPConn); ok {
		tc.CloseWrite()
	}
	buf := make([]byte, 1024)
	conn.Read(buf)
}

func TestNodeSurvivesMalformedMessages(t *testing.T) {
	n := NewSyncNode(chain.NewChain(1000))
	addr, err := n.Start("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer n.Stop()

	payloads := [][]byte{
		[]byte(""),
		[]byte("garbage"),
		[]byte("{"),
		[]byte("[1,2,3]"),
		[]byte("null"),
		[]byte(`{"type":"new_block"}`),
		[]byte(`{"type":"new_tx"}`),
		[]byte(`{"type":"get_blocks","from":-5}`),
		[]byte(`{"type":"get_blocks","from":99999999}`),
		[]byte(`{"type":"unknown"}`),
		[]byte(`{"type":"new_block","block":{"height":"x"}}`),
		bytes.Repeat([]byte("a"), maxMsgBytes+1000),
	}
	for _, p := range payloads {
		sendRaw(t, addr, p)
	}

	// The node must still answer a normal request.
	conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(5 * time.Second))
	if err := json.NewEncoder(conn).Encode(Request{Type: "get_blocks", From: 0}); err != nil {
		t.Fatal(err)
	}
	var resp Response
	if err := json.NewDecoder(conn).Decode(&resp); err != nil {
		t.Fatalf("node stopped answering: %v", err)
	}
	if resp.Type != "blocks" {
		t.Fatalf("unexpected response type %q", resp.Type)
	}
}

func TestForgedBlockOverNetwork(t *testing.T) {
	n := NewSyncNode(chain.NewChain(1000))
	addr, err := n.Start("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer n.Stop()

	forged := chain.Block{Height: 1}
	conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(5 * time.Second))
	if err := json.NewEncoder(conn).Encode(Request{Type: "new_block", Block: &forged}); err != nil {
		t.Fatal(err)
	}
	var resp Response
	if err := json.NewDecoder(conn).Decode(&resp); err != nil {
		t.Fatal(err)
	}
	if resp.Type != "rejected" {
		t.Fatalf("forged block was not rejected, got %q", resp.Type)
	}
}
