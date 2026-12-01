package p2p

import (
	"net"
	"strings"
	"sync"
	"time"
)

const (
	banThreshold     = 100
	banDuration      = time.Hour
	scoreForgetAfter = time.Hour
	maxBanEntries    = 10000
	maxBlocksPerMin  = 30

	penaltyBadMessage = 50
	penaltyBadBlock   = 50
	penaltyFlood      = 20
)

// peerRecord keeps the misbehavior score of one remote address.
type peerRecord struct {
	score       int
	lastOffense time.Time
	bannedUntil time.Time
	windowStart time.Time
	blocksInWin int
}

// banList tracks bad peers by IP address.
type banList struct {
	mu      sync.Mutex
	records map[string]*peerRecord
}

func newBanList() *banList {
	return &banList{records: make(map[string]*peerRecord)}
}

// hostOf returns the IP part of a connection's remote address.
func hostOf(conn net.Conn) string {
	host, _, err := net.SplitHostPort(conn.RemoteAddr().String())
	if err != nil {
		return conn.RemoteAddr().String()
	}
	return host
}

// isLocal reports whether the address is this machine (never banned).
func isLocal(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func (b *banList) get(host string, now time.Time) *peerRecord {
	r, ok := b.records[host]
	if ok {
		return r
	}
	if len(b.records) >= maxBanEntries {
		b.prune(now)
		if len(b.records) >= maxBanEntries {
			return &peerRecord{}
		}
	}
	r = &peerRecord{}
	b.records[host] = r
	return r
}

func (b *banList) prune(now time.Time) {
	for h, r := range b.records {
		if now.After(r.bannedUntil) && now.Sub(r.lastOffense) > scoreForgetAfter {
			delete(b.records, h)
		}
	}
}

// isBanned reports whether the address is currently banned.
func (b *banList) isBanned(host string) bool {
	if isLocal(host) {
		return false
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	r, ok := b.records[host]
	return ok && time.Now().Before(r.bannedUntil)
}

// punish adds points to the address and returns true if it is now banned.
func (b *banList) punish(host string, points int) bool {
	if isLocal(host) {
		return false
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	now := time.Now()
	r := b.get(host, now)
	if now.Sub(r.lastOffense) > scoreForgetAfter {
		r.score = 0
	}
	r.score += points
	r.lastOffense = now
	if r.score >= banThreshold {
		r.bannedUntil = now.Add(banDuration)
		r.score = 0
		return true
	}
	return false
}

// allowBlock limits how many blocks one address may send per minute.
func (b *banList) allowBlock(host string) bool {
	if isLocal(host) {
		return true
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	now := time.Now()
	r := b.get(host, now)
	if now.Sub(r.windowStart) >= time.Minute {
		r.windowStart = now
		r.blocksInWin = 0
	}
	r.blocksInWin++
	return r.blocksInWin <= maxBlocksPerMin
}

// isBadBlockError is true only for errors that prove a block is forged.
func isBadBlockError(err error) bool {
	msg := err.Error()
	for _, s := range []string{
		"proof of work",
		"hash mismatch",
		"do not match root",
		"wrong difficulty",
	} {
		if strings.Contains(msg, s) {
			return true
		}
	}
	return false
}
