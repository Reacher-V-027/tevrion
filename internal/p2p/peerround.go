package p2p

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"sync"
	"time"

	"github.com/Reacher-V-027/tevrion/internal/chain"
)

const (
	roundBookPeers = 3
	announceGap    = 60 * time.Second
	getPeersGap    = 5 * time.Second
	maxGapKeys     = 4096
)

// probeSlots limits how many announced addresses are probed at once.
var probeSlots = make(chan struct{}, 4)

var gapSeen = struct {
	sync.Mutex
	last map[string]time.Time
}{last: map[string]time.Time{}}

// allowAction lets one action per key through every gap.
func allowAction(key string, gap time.Duration, now time.Time) bool {
	gapSeen.Lock()
	defer gapSeen.Unlock()
	if t, ok := gapSeen.last[key]; ok && now.Sub(t) < gap {
		return false
	}
	if len(gapSeen.last) >= maxGapKeys {
		for k, t := range gapSeen.last {
			if now.Sub(t) >= announceGap {
				delete(gapSeen.last, k)
			}
		}
		if len(gapSeen.last) >= maxGapKeys {
			return false
		}
	}
	gapSeen.last[key] = now
	return true
}

// ValidPublicAddr reports whether addr is a public "IP:port" that may be announced.
func ValidPublicAddr(addr string) bool {
	_, ok := bookNormalize(addr)
	return ok
}

func (s *SyncNode) peerBook() *PeerBook {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.book
}

// LoadPeers creates the address book and loads it from path. The book is
// usable even when the file cannot be read; the error is only for printing.
func (s *SyncNode) LoadPeers(path string) error {
	b := NewPeerBook(path)
	err := b.Load()
	s.mu.Lock()
	s.book = b
	s.mu.Unlock()
	return err
}

// SavePeers writes the address book to its file.
func (s *SyncNode) SavePeers() error {
	b := s.peerBook()
	if b == nil {
		return nil
	}
	return b.Save()
}

// askPeers connects to addr and asks for its peer list. A valid answer
// also proves that addr is a live node of this protocol.
func askPeers(addr string) ([]string, error) {
	conn, err := net.DialTimeout("tcp", addr, ioTimeout)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(ioTimeout))
	if err := json.NewEncoder(conn).Encode(Request{Type: "get_peers"}); err != nil {
		return nil, err
	}
	var resp Response
	if err := json.NewDecoder(io.LimitReader(conn, maxMsgBytes)).Decode(&resp); err != nil {
		return nil, err
	}
	if resp.Type != "peers" {
		return nil, errors.New("not a peer list")
	}
	if len(resp.Peers) > 2*bookMaxShare {
		resp.Peers = resp.Peers[:2*bookMaxShare]
	}
	return resp.Peers, nil
}

// servePeers answers get_peers with addresses we connected to ourselves.
func (s *SyncNode) servePeers(conn net.Conn, host string) {
	var list []string
	if b := s.peerBook(); b != nil && allowAction("g:"+host, getPeersGap, time.Now()) {
		list = b.Share()
	}
	json.NewEncoder(conn).Encode(Response{Type: "peers", Peers: list})
}

// handleAnnounce answers at once and checks the announced address in the background.
func (s *SyncNode) handleAnnounce(conn net.Conn, host string, req Request) {
	if req.Addr == "" {
		bans.punish(host, penaltyBadMessage)
		return
	}
	json.NewEncoder(conn).Encode(Response{Type: "accepted"})
	if allowAction("a:"+host, announceGap, time.Now()) {
		go s.verifyAnnounce(host, req.Addr)
	}
}

// verifyAnnounce keeps an announced address only if it is public, has the
// same host as the sender, and answers like a node when we connect to it.
func (s *SyncNode) verifyAnnounce(host, addr string) {
	b := s.peerBook()
	if b == nil {
		return
	}
	a, ok := bookNormalize(addr)
	if !ok {
		return
	}
	ap, err := netip.ParseAddrPort(a)
	if err != nil {
		return
	}
	sender, err := netip.ParseAddr(host)
	if err != nil || sender.Unmap() != ap.Addr() {
		return
	}
	if b.Has(a) {
		return
	}
	select {
	case probeSlots <- struct{}{}:
		defer func() { <-probeSlots }()
	default:
		return
	}
	if _, err := askPeers(a); err != nil {
		return
	}
	b.AddNew(a, bookSourceOf(host))
}

func learnFrom(b *PeerBook, addr string) {
	list, err := askPeers(addr)
	if err != nil {
		return
	}
	src := bookSourceOf(hostFromPeerAddr(addr))
	for _, a := range list {
		b.AddNew(a, src)
	}
}

// SyncRound syncs with every seed (if any) and with a few random addresses
// from the book. It returns the blocks applied, and an error only when
// every seed failed.
func (s *SyncNode) SyncRound(seeds []string, setup func(*chain.Chain) error) (int, error) {
	total := 0
	var seedErr error
	okSeeds := 0
	isSeed := map[string]bool{}
	b := s.peerBook()
	for _, seed := range seeds {
		isSeed[seed] = true
		n, err := s.SyncWithReorg(seed, setup)
		total += n
		if err != nil {
			seedErr = fmt.Errorf("%s: %w", seed, err)
			continue
		}
		okSeeds++
		if b != nil {
			b.MarkGood(seed, time.Now().Unix())
			learnFrom(b, seed)
		}
	}
	if okSeeds > 0 {
		seedErr = nil
	}
	if b == nil {
		return total, seedErr
	}
	for _, a := range b.Pick(roundBookPeers, time.Now().Unix()) {
		if isSeed[a] {
			continue
		}
		n, err := s.SyncWithReorg(a, setup)
		total += n
		if err != nil {
			b.MarkFailed(a, time.Now().Unix())
			s.dropPeer(a)
			continue
		}
		b.MarkGood(a, time.Now().Unix())
		s.AddPeer(a)
		learnFrom(b, a)
	}
	return total, seedErr
}
	if b == nil {
		return total, seedErr
	}
	for _, a := range b.Pick(roundBookPeers, time.Now().Unix()) {
		if a == seed {
			continue
		}
		n, err := s.SyncWithReorg(a, setup)
		total += n
		if err != nil {
			b.MarkFailed(a, time.Now().Unix())
			s.dropPeer(a)
			continue
		}
		b.MarkGood(a, time.Now().Unix())
		s.AddPeer(a)
		learnFrom(b, a)
	}
	return total, seedErr
}

// Announce tells our peers the public address where we accept connections.
func (s *SyncNode) Announce(self string) {
	a, ok := bookNormalize(self)
	if !ok {
		return
	}
	for _, p := range s.peerList() {
		go send(p, Request{Type: "announce", Addr: a})
	}
}
