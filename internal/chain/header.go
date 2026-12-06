package chain

import (
	"errors"
	"time"
)

// MaxBlockTxs is the maximum number of transactions allowed in one block.
// This is a consensus rule: changing it after launch would split the network.
const MaxBlockTxs = 2000

// checkHeader holds the header rules that every block must pass,
// no matter how it reaches the chain (mined here, received from a
// peer, loaded from disk, or part of a reorg candidate).
// The caller must hold c.mu.
func (c *Chain) checkHeader(b Block) error {
	if len(b.Txs) > MaxBlockTxs {
		return errors.New("block has too many transactions")
	}

	total := 0
	for _, stx := range b.Txs {
		n := stx.SizeBytes()
		if n > MaxTxBytes {
			return errors.New("transaction too large")
		}
		total += n
		if total > MaxBlockBytes {
			return errors.New("block too large")
		}
	}
	if b.Miner != "" && !IsValidAddress(b.Miner) {
		return errors.New("invalid miner address")
	}
	if b.Time > time.Now().Unix()+MaxFutureDrift {
		return errors.New("block time too far in the future")
	}
	if b.Bits != c.bitsFor(int(b.Height)) {
		return errors.New("wrong difficulty")
	}
		if b.Version != BlockVersionAt(b.Height) {
		return errors.New("wrong block version")
	}
	if b.Time <= medianTime(c.blocks) {
		return errors.New("block time not after median of recent blocks")
	}
	return nil
}
