package chain

import (
	"errors"
	"fmt"
	"math/big"
	"reflect"
	"time"
)

// MaxReorgDepth is the deepest reorganisation a node will accept: it
// refuses any chain that would remove more than this many of its own
// blocks (about one day at the target block time).
const MaxReorgDepth = 144

// ErrReorgTooDeep is returned when a candidate chain forks too far back.
var ErrReorgTooDeep = errors.New("reorg too deep")

// workOf returns the total expected work of a list of blocks,
// computed from each block's Bits (difficulty in 1/16-bit units).
func workOf(blocks []Block) *big.Int {
	total := new(big.Int)
	for _, b := range blocks {
		w := workForBits(b.Bits)
		total.Add(total, w)
	}
	return total
}

// Work returns the accumulated work of this chain.
func (c *Chain) Work() *big.Int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return workOf(c.blocks)
}

// commonPrefixLen returns how many leading blocks of a and b are
// exactly identical.
func commonPrefixLen(a, b []Block) int {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	i := 0
	for i < n && reflect.DeepEqual(a[i], b[i]) {
		i++
	}
	return i
}

// buildChain rebuilds a candidate chain from blocks, verifying every
// block (links, hashes, proof of work, difficulty, time, transactions).
func buildChain(blocks []Block, setup func(*Chain) error) (*Chain, error) {
	return buildChainTrusted(blocks, setup, 0)
}

// buildChainTrusted is buildChain where the first `trusted` blocks are
// known to be identical to blocks this node already verified, so the
// expensive proof of work check is skipped for them. Every other check
// still runs.
func buildChainTrusted(blocks []Block, setup func(*Chain) error, trusted int) (*Chain, error) {
	if len(blocks) == 0 {
		return nil, errors.New("empty chain")
	}
	limit := time.Now().Unix() + MaxFutureDrift
	var c *Chain
	for n, b := range blocks {
		if n == 0 {
			if b.Height != 0 {
				return nil, errors.New("first block must be genesis")
			}
			c = NewChain(b.Time)
			if c.blocks[0].Hash != b.Hash {
				return nil, errors.New("genesis block mismatch")
			}
			if setup != nil {
				if err := setup(c); err != nil {
					return nil, fmt.Errorf("setup failed: %w", err)
				}
			}
			continue
		}
		if b.Time > limit {
			return nil, fmt.Errorf("block %d: time too far in the future", n)
		}
		if b.Bits != c.bitsFor(int(b.Height)) {
			return nil, fmt.Errorf("block %d: wrong difficulty", n)
		}
		var err error
		if n < trusted {
			err = c.replayBlockOpt(b, false, false)
		} else {
			err = c.replayBlock(b)
		}
		if err != nil {
			return nil, fmt.Errorf("block %d: %w", n, err)
		}
	}
	return c, nil
}

// TryReorg switches to the given chain only if it is fully valid, forks
// no deeper than MaxReorgDepth, and has strictly more accumulated work
// than the current chain. It returns true if the switch happened.
func (c *Chain) TryReorg(blocks []Block, setup func(*Chain) error) (bool, error) {
	if len(blocks) == 0 {
		return false, errors.New("empty chain")
	}

	c.mu.RLock()
	cur := c.blocks
	c.mu.RUnlock()

	// Cheap checks first, before any proof of work is verified.
	common := commonPrefixLen(cur, blocks)
	if common == 0 {
		return false, errors.New("different genesis block")
	}
	if len(cur)-common > MaxReorgDepth {
		return false, ErrReorgTooDeep
	}

	cand, err := buildChainTrusted(blocks, setup, common)
	if err != nil {
		return false, err
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if cand.blocks[0].Hash != c.blocks[0].Hash {
		return false, errors.New("different genesis block")
	}
	// The chain may have grown while we were verifying: check again.
	if len(c.blocks)-commonPrefixLen(c.blocks, cand.blocks) > MaxReorgDepth {
		return false, ErrReorgTooDeep
	}
	if workOf(cand.blocks).Cmp(workOf(c.blocks)) <= 0 {
		return false, nil
	}
	c.blocks = cand.blocks
	c.ledger = cand.ledger
	return true, nil
}
