package chain

import (
	"errors"
	"time"
)

// MaxFutureDrift is how far ahead of the node's clock (in seconds) a block
// received from the network may be dated.
const MaxFutureDrift = 2 * 60 * 60

// BlocksFrom returns copies of the blocks starting at the given height.
func (c *Chain) BlocksFrom(height int) []Block {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if height < 0 {
		height = 0
	}
	if height >= len(c.blocks) {
		return nil
	}
	out := make([]Block, len(c.blocks)-height)
	copy(out, c.blocks[height:])
	return out
}

// ApplyBlock verifies a block received from a peer and appends it.
// The link to our tip is checked first: a block from a peer on another
// branch does not link and must never be judged by the other rules
// (its difficulty legitimately differs), so it is not a forged block.
// After that it refuses blocks that use a different difficulty than the
// chain requires, or that are dated too far in the future.
func (c *Chain) ApplyBlock(b Block) error {
	c.mu.Lock()
	tip := c.blocks[len(c.blocks)-1]
	if int(b.Height) != len(c.blocks) || b.PrevHash != tip.Hash {
		c.mu.Unlock()
		return errors.New("block does not extend the chain")
	}
	want := c.bitsFor(int(b.Height))
	c.mu.Unlock()

	if b.Time > time.Now().Unix()+MaxFutureDrift {
		return errors.New("block time too far in the future")
	}
	if b.Bits != want {
		return errors.New("wrong difficulty")
	}
	return c.replayBlock(b)
}
