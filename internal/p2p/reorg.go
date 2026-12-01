package p2p

import (
	"errors"
	"io"
	"net"
	"os"

	"github.com/Reacher-V-027/tevrion/internal/chain"
)

// maxReorgFetch caps how many blocks are downloaded from a peer
// when looking for a heavier branch.
const maxReorgFetch = 5000

// isTransportError reports temporary network failures. These are
// not a sign that the peer is on another branch.
func isTransportError(err error) bool {
	var ne net.Error
	if errors.As(err, &ne) {
		return true
	}
	return errors.Is(err, io.EOF) ||
		errors.Is(err, io.ErrUnexpectedEOF) ||
		errors.Is(err, os.ErrDeadlineExceeded)
}

// SyncWithReorg first tries the normal block-by-block sync. If that
// fails because the peer is on a different branch, it downloads only
// the part of the peer's chain that can matter (the last
// MaxReorgDepth blocks of ours and everything after) and switches
// only if the result is valid and has more work.
func (s *SyncNode) SyncWithReorg(addr string, setup func(*chain.Chain) error) (int, error) {
	n, err := s.SyncFrom(addr)
	if err == nil {
		return n, nil
	}
	// Network trouble or a forged block: do not try the fallback.
	if isTransportError(err) || isBadBlockError(err) {
		return n, err
	}

	own := s.chain.BlocksFrom(0)
	start := len(own) - chain.MaxReorgDepth - 1
	if start < 0 {
		start = 0
	}

	var theirs []chain.Block
	for len(theirs) < maxReorgFetch {
		part, ferr := fetch(addr, start+len(theirs))
		if ferr != nil {
			return n, ferr
		}
		if len(part) == 0 {
			break
		}
		if len(theirs)+len(part) > maxReorgFetch {
			part = part[:maxReorgFetch-len(theirs)]
		}
		theirs = append(theirs, part...)
	}
	if len(theirs) == 0 {
		return n, nil
	}

	all := make([]chain.Block, 0, start+len(theirs))
	all = append(all, own[:start]...)
	all = append(all, theirs...)

	// Verifying a branch uses Argon2 (64 MiB each): take a slot.
	powSlots <- struct{}{}
	defer func() { <-powSlots }()

	switched, rerr := s.chain.TryReorg(all, setup)
	if rerr != nil {
		return n, rerr
	}
	if switched {
		return len(all), nil
	}
	return n, nil
}
