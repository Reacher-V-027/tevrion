package p2p

import (
	"errors"
	"testing"
)

func TestBanAfterBadBlocks(t *testing.T) {
	b := newBanList()
	host := "203.0.113.5"
	if b.punish(host, penaltyBadBlock) {
		t.Fatal("banned too early")
	}
	if !b.punish(host, penaltyBadBlock) {
		t.Fatal("should be banned at the threshold")
	}
	if !b.isBanned(host) {
		t.Fatal("address should be banned")
	}
	if b.isBanned("203.0.113.6") {
		t.Fatal("another address must not be banned")
	}
}

func TestLocalNeverBanned(t *testing.T) {
	b := newBanList()
	for i := 0; i < 10; i++ {
		if b.punish("127.0.0.1", 100) {
			t.Fatal("loopback must never be banned")
		}
	}
	if b.isBanned("127.0.0.1") {
		t.Fatal("loopback must never be banned")
	}
}

func TestBlockRateLimit(t *testing.T) {
	b := newBanList()
	host := "203.0.113.7"
	for i := 0; i < maxBlocksPerMin; i++ {
		if !b.allowBlock(host) {
			t.Fatalf("block %d should be allowed", i+1)
		}
	}
	if b.allowBlock(host) {
		t.Fatal("block over the limit should be refused")
	}
}

func TestBadBlockErrors(t *testing.T) {
	bad := []string{
		"proof of work is not valid",
		"hash mismatch",
		"transactions do not match root",
		"wrong difficulty",
	}
	for _, m := range bad {
		if !isBadBlockError(errors.New(m)) {
			t.Fatalf("%q should count as a forged block", m)
		}
	}
	innocent := []string{
		"block does not extend the chain",
		"wrong height",
		"broken link to previous block",
		"block time too far in the future",
	}
	for _, m := range innocent {
		if isBadBlockError(errors.New(m)) {
			t.Fatalf("%q must not be punished", m)
		}
	}
}
