package chain

import "fmt"

// MaturityDepth is the number of blocks a mining reward must wait
// before it is credited and can be spent. It is tied to MaxReorgDepth
// plus one block of margin, so a reward is never credited while a
// reorganisation could still remove the block that earned it.
const MaturityDepth = MaxReorgDepth + 1

// creditMatured pays the reward and the transaction fees of the block that
// becomes mature when a block at newHeight is appended. The caller must
// hold c.mu and must have taken a ledger snapshot to restore on error.
func (c *Chain) creditMatured(newHeight uint64) error {
	if newHeight <= MaturityDepth {
		return nil
	}
	src := newHeight - MaturityDepth
	b := c.blocks[src]
	if b.Miner == "" {
		return nil
	}
	reward := RewardAt(int64(src))
	var fees int64
	for _, stx := range b.Txs {
		fees += stx.Tx.Fee
	}
	payout := reward + fees
	remaining := MaxSupply - c.ledger.TotalSupply()
	if payout > remaining {
		payout = remaining
	}
	if payout > 0 {
		if err := c.ensureAccount(b.Miner); err != nil {
			return err
		}
		if err := c.ledger.mint(b.Miner, payout); err != nil {
			return fmt.Errorf("reward failed: %w", err)
		}
	}
	return nil
}
