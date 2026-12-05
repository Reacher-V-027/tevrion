package chain

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

// ErrStaleTip is returned when the chain tip changed while a block was mined.
var ErrStaleTip = errors.New("chain tip changed while mining")

// miningThreads is how many goroutines search for a nonce at the same time.
var miningThreads = 1

// SetMiningThreads sets the number of mining threads (at least 1).
// Each thread needs about 64 MiB of memory. Call it once at start-up.
func SetMiningThreads(n int) {
	if n < 1 {
		n = 1
	}
	miningThreads = n
}

// PrepareBlock dry-runs txs on top of the current tip without changing
// the chain. It returns a block header ready for proof of work that holds
// only the valid transactions, the indexes (into txs) of the included
// transactions, and the indexes of the rejected ones.
func (c *Chain) PrepareBlock(miner string, txs []SignedTransaction, t int64) (Block, []int, []int, error) {
	if miner == "" {
		return Block{}, nil, nil, errors.New("miner address required")
	}
	c.mu.Lock()
	defer c.mu.Unlock()

	tip := c.blocks[len(c.blocks)-1]
	if t < tip.Time {
		return Block{}, nil, nil, errors.New("block time cannot be earlier than the previous block")
	}
	oldClock := c.ledger.rawTime()
	c.ledger.SetTime(t)
	snap := c.ledger.snapshot()
	defer func() {
		c.ledger.restore(snap)
		c.ledger.SetTime(oldClock)
	}()

	valid := make([]SignedTransaction, 0, len(txs))
	var included, rejected []int
		totalBytes := 0
	for i, stx := range txs {
		if len(valid) >= MaxBlockTxs {
			break
		}
				n := stx.SizeBytes()
		if n > MaxTxBytes {
			rejected = append(rejected, i)
			continue
		}
		if totalBytes+n > MaxBlockBytes {
			break
		}
		if err := c.ledger.TransferSigned(stx); err != nil {
			rejected = append(rejected, i)
			continue
		}
		valid = append(valid, stx)
				included = append(included, i)
		totalBytes += n
	}
	if err := c.creditMatured(tip.Height + 1); err != nil {
		return Block{}, nil, nil, err
	}
	b := Block{
		Height:   tip.Height + 1,
		Version:  BlockVersionAt(tip.Height + 1),
		Time:     t,
		PrevHash: tip.Hash,
		TxRoot:   MerkleRoot(valid),
		Miner:    miner,
		Bits:     c.bitsFor(int(tip.Height) + 1),
		Txs:      valid,
	}
	if err := c.checkHeader(b); err != nil {
		return Block{}, nil, nil, err
	}
	return b, included, rejected, nil
}

// MineCandidate searches for a nonce WITHOUT holding the chain lock, using
// miningThreads goroutines (thread i tries nonces i, i+n, i+2n, ...).
// stop is polled and abandons the search (ErrStaleTip) when it returns
// true. When a nonce is found the block is added only if the tip is
// still the one it was built on.
func (c *Chain) MineCandidate(b Block, stop func() bool) (Block, error) {
	n := miningThreads
	found := make(chan Block, 1)
	done := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(first uint64) {
			defer wg.Done()
			cand := b
			cand.Nonce = first
			for {
				select {
				case <-done:
					return
				default:
				}
				cand.Hash = cand.ComputeHash()
				if meetsPow(cand.Hash, cand.Bits) {
					select {
					case found <- cand:
					default:
					}
					return
				}
				cand.Nonce += uint64(n)
			}
		}(uint64(i))
	}

	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case res := <-found:
			close(done)
			wg.Wait()
			if err := c.commitMined(res); err != nil {
				return Block{}, err
			}
			return res, nil
		case <-ticker.C:
			if stop != nil && stop() {
				close(done)
				wg.Wait()
				return Block{}, ErrStaleTip
			}
		}
	}
}

func (c *Chain) commitMined(b Block) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	tip := c.blocks[len(c.blocks)-1]
	if b.PrevHash != tip.Hash || b.Height != tip.Height+1 {
		return ErrStaleTip
	}
	if b.Time < tip.Time {
		return errors.New("block time cannot be earlier than the previous block")
	}
	if b.TxRoot != MerkleRoot(b.Txs) || b.Hash != b.ComputeHash() || !meetsPow(b.Hash, b.Bits) {
		return errors.New("mined block is inconsistent")
	}
	oldClock := c.ledger.rawTime()
	c.ledger.SetTime(b.Time)
	snap := c.ledger.snapshot()
	undo := func() {
		c.ledger.restore(snap)
		c.ledger.SetTime(oldClock)
	}
	for i, stx := range b.Txs {
		if err := c.ledger.TransferSigned(stx); err != nil {
			undo()
			return fmt.Errorf("transaction %d rejected: %w", i, err)
		}
	}
	if err := c.creditMatured(b.Height); err != nil {
		undo()
		return err
	}
	if err := c.checkHeader(b); err != nil {
		undo()
		return err
	}
	c.blocks = append(c.blocks, b)
	return nil
}
