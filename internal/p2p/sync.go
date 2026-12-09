package p2p

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/Reacher-V-027/tevrion/internal/chain"
)

const (
	MaxBlocksPerMsg = 100
	maxMsgBytes     = 8 << 20
	ioTimeout       = 10 * time.Second
	maxPeers        = 32
	maxPool         = 1000
	maxPerSender    = 16
	maxPowChecks    = 2
)

// powSlots limits how many blocks are verified (Argon2, 64 MiB each)
// at the same time, so many peers cannot exhaust the memory of a node.
var powSlots = make(chan struct{}, maxPowChecks)

var errBusy = errors.New("node busy verifying other blocks")

// Request is a message sent to a peer.
type Request struct {
	Type  string                   `json:"type"`
	From  int                      `json:"from"`
	Block *chain.Block             `json:"block,omitempty"`
	Tx    *chain.SignedTransaction `json:"tx,omitempty"`
	Addr  string                   `json:"addr,omitempty"`
}

type Response struct {
	Type    string        `json:"type"`
	Blocks  []chain.Block `json:"blocks,omitempty"`
	Balance int64         `json:"balance,omitempty"`
	Nonce   uint64        `json:"nonce,omitempty"`
	Peers   []string      `json:"peers,omitempty"`
}

// SyncNode serves blocks, syncs, and relays blocks and transactions.
type SyncNode struct {
	chain *chain.Chain
	ln    net.Listener
	mu    sync.Mutex
	peers []string
	pool  map[string]chain.SignedTransaction
	book  *PeerBook
}

func NewSyncNode(c *chain.Chain) *SyncNode {
	return &SyncNode{chain: c, pool: make(map[string]chain.SignedTransaction)}
}

// hostFromPeerAddr returns the host part of a "host:port" address.
func hostFromPeerAddr(addr string) string {
	h, _, err := net.SplitHostPort(addr)
	if err != nil {
		return addr
	}
	return h
}

// AddPeer remembers a peer address (limited number, banned hosts refused).
func (s *SyncNode) AddPeer(addr string) {
	if bans.isBanned(hostFromPeerAddr(addr)) {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, p := range s.peers {
		if p == addr {
			return
		}
	}
	if len(s.peers) >= maxPeers {
		return
	}
	s.peers = append(s.peers, addr)
}

// dropPeer forgets a peer address.
func (s *SyncNode) dropPeer(addr string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, p := range s.peers {
		if p == addr {
			s.peers = append(s.peers[:i], s.peers[i+1:]...)
			return
		}
	}
}

// Start listens on addr and returns the real address.
func (s *SyncNode) Start(addr string) (string, error) {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return "", err
	}
	s.ln = ln
	go s.accept()
	return ln.Addr().String(), nil
}

func (s *SyncNode) Stop() {
	if s.ln != nil {
		s.ln.Close()
	}
}

// accept serves incoming connections. A temporary error does not stop
// it; only closing the listener does.
func (s *SyncNode) accept() {
	for {
		conn, err := s.ln.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return
			}
			time.Sleep(100 * time.Millisecond)
			continue
		}
		go s.limited(conn)
	}
}

// applyLimited applies a block received from a peer, letting only a few
// proof of work verifications run at the same time.
func (s *SyncNode) applyLimited(b chain.Block) error {
	select {
	case powSlots <- struct{}{}:
		defer func() { <-powSlots }()
		return s.chain.ApplyBlock(b)
	case <-time.After(ioTimeout):
		return errBusy
	}
}

// AddTx checks a signed transaction against the signature, the minimum
// fee and the current state of the sender, and keeps it in the pool.
// It returns false if the transaction is invalid, already known, or the
// pool is full of better paying transactions.
func (s *SyncNode) AddTx(stx chain.SignedTransaction) bool {
	if stx.SizeBytes() > chain.MaxTxBytes {
		return false
	}
	if err := stx.CheckSignature(); err != nil {
		return false
	}
	tx := stx.Tx
	if tx.Fee < MinRelayFee {
		return false
	}
	if tx.Amount > math.MaxInt64-tx.Fee {
		return false
	}
	acc, err := s.chain.Ledger().GetAccount(tx.From)
	if err != nil {
		return false
	}
	if tx.Nonce <= acc.Nonce || acc.Balance < tx.Amount+tx.Fee {
		return false
	}

	key := fmt.Sprintf("%s:%d", tx.From, tx.Nonce)
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.pool[key]; ok {
		return false
	}

	prefix := tx.From + ":"
	count := 0
	for k := range s.pool {
		if strings.HasPrefix(k, prefix) {
			count++
		}
	}
	if count >= maxPerSender {
		return false
	}

	if len(s.pool) >= maxPool {
		s.pruneStale()
	}
	if len(s.pool) >= maxPool {
		worstKey := ""
		worstFee := int64(math.MaxInt64)
		for k, t := range s.pool {
			if t.Tx.Fee < worstFee {
				worstKey, worstFee = k, t.Tx.Fee
			}
		}
		if worstKey == "" || tx.Fee <= worstFee {
			return false
		}
		delete(s.pool, worstKey)
	}
	s.pool[key] = stx
	return true
}

// pruneStale removes transactions that can no longer be mined (their
// nonce was already used or the sender has no account). The caller must
// hold s.mu.
func (s *SyncNode) pruneStale() {
	for k, t := range s.pool {
		acc, err := s.chain.Ledger().GetAccount(t.Tx.From)
		if err != nil || t.Tx.Nonce <= acc.Nonce {
			delete(s.pool, k)
		}
	}
}

// Pool returns a copy of the transactions waiting to be mined.
func (s *SyncNode) Pool() []chain.SignedTransaction {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]chain.SignedTransaction, 0, len(s.pool))
	for _, t := range s.pool {
		out = append(out, t)
	}
	return out
}

// SubmitTx adds a local transaction to the pool and relays it to peers.
func (s *SyncNode) SubmitTx(stx chain.SignedTransaction) error {
	if !s.AddTx(stx) {
		return errors.New("transaction rejected or already known")
	}
	s.BroadcastTx(stx)
	return nil
}

// peerList returns the known peers that are not banned.
func (s *SyncNode) peerList() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]string, 0, len(s.peers))
	for _, p := range s.peers {
		if !bans.isBanned(hostFromPeerAddr(p)) {
			out = append(out, p)
		}
	}
	return out
}

// Broadcast sends a block to all known peers.
func (s *SyncNode) Broadcast(b chain.Block) {
	for _, p := range s.peerList() {
		go send(p, Request{Type: "new_block", Block: &b})
	}
}

// BroadcastTx sends a transaction to all known peers.
func (s *SyncNode) BroadcastTx(stx chain.SignedTransaction) {
	for _, p := range s.peerList() {
		go send(p, Request{Type: "new_tx", Tx: &stx})
	}
}

func send(addr string, req Request) error {
	conn, err := net.DialTimeout("tcp", addr, ioTimeout)
	if err != nil {
		return err
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(ioTimeout))
	if err := json.NewEncoder(conn).Encode(req); err != nil {
		return err
	}
	var resp Response
	return json.NewDecoder(io.LimitReader(conn, maxMsgBytes)).Decode(&resp)
}

func fetch(addr string, from int) ([]chain.Block, error) {
	conn, err := net.DialTimeout("tcp", addr, ioTimeout)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(ioTimeout))
	if err := json.NewEncoder(conn).Encode(Request{Type: "get_blocks", From: from}); err != nil {
		return nil, err
	}
	var resp Response
	if err := json.NewDecoder(io.LimitReader(conn, maxMsgBytes)).Decode(&resp); err != nil {
		return nil, err
	}
	return resp.Blocks, nil
}

// SyncFrom pulls missing blocks from the peer, verifying each one.
// A peer that sends too many blocks or an invalid block is banned and
// dropped. It returns how many blocks were applied.
func (s *SyncNode) SyncFrom(addr string) (int, error) {
	applied := 0
	for {
		blocks, err := fetch(addr, s.chain.Len())
		if err != nil {
			return applied, err
		}
		if len(blocks) == 0 {
			return applied, nil
		}
		if len(blocks) > MaxBlocksPerMsg {
			bans.punish(hostFromPeerAddr(addr), penaltyBadMessage)
			s.dropPeer(addr)
			return applied, errors.New("peer sent too many blocks")
		}
		for _, b := range blocks {
			if err := s.applyLimited(b); err != nil {
				if isBadBlockError(err) {
					bans.punish(hostFromPeerAddr(addr), penaltyBadBlock)
					s.dropPeer(addr)
				}
				return applied, err
			}
			applied++
		}
	}
}

// maxReplyBytes is the estimated raw size budget of one blocks reply.
// The JSON encoding is larger than the raw size, so this keeps a reply
// well under maxMsgBytes.
const maxReplyBytes = 4 << 20

// trimToBudget keeps blocks from the start while the estimated size stays
// within maxReplyBytes. It always keeps at least one block.
func trimToBudget(blocks []chain.Block) []chain.Block {
	total := 0
	for i, b := range blocks {
		n := 512
		for _, stx := range b.Txs {
			n += stx.SizeBytes()
		}
		total += n
		if total > maxReplyBytes && i > 0 {
			return blocks[:i]
		}
	}
	return blocks
}
