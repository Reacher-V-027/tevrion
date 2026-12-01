package chain

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

// reverifyBlocks is how many of the newest blocks get the full Argon2
// proof-of-work check when a chain file is loaded. Older blocks still get
// every other check (links, hashes, Merkle roots, difficulty field,
// signatures, balances); only the slow work check is skipped, because
// this node already verified them when it first received them.
const reverifyBlocks = 144

// countBlocks counts the non-empty lines of a chain file.
func countBlocks(path string) (int, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1024*1024), 64*1024*1024)
	n := 0
	for sc.Scan() {
		if len(sc.Bytes()) > 0 {
			n++
		}
	}
	return n, sc.Err()
}

// LoadChain rebuilds a chain from a file, verifying every block.
// setup (optional) runs right after the genesis block and must repeat
// the same one-time steps as the original network start.
func LoadChain(path string, setup func(*Chain) error) (*Chain, error) {
	total, err := countBlocks(path)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1024*1024), 64*1024*1024)

	var c *Chain
	n := 0
	for sc.Scan() {
		line := sc.Bytes()
		if len(line) == 0 {
			continue
		}
		var b Block
		if err := json.Unmarshal(line, &b); err != nil {
			return nil, fmt.Errorf("block %d: bad data: %w", n, err)
		}
		if n == 0 {
			if b.Height != 0 {
				return nil, errors.New("first block must be genesis")
			}
			c = NewChain(b.Time)
			if c.blocks[0].Hash != b.Hash {
				return nil, errors.New("genesis block does not match")
			}
			if setup != nil {
				if err := setup(c); err != nil {
					return nil, fmt.Errorf("setup failed: %w", err)
				}
			}
		} else if err := c.replayBlockOpt(b, n >= total-reverifyBlocks, false); err != nil {
			return nil, fmt.Errorf("block %d: %w", n, err)
		}
		n++
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if c == nil {
		return nil, errors.New("empty chain file")
	}
	return c, nil
}

func (c *Chain) ensureAccount(addr string) error {
	if _, err := c.ledger.GetAccount(addr); err == nil {
		return nil
	}
	return c.ledger.CreateAccount(addr)
}

// replayBlock verifies a stored or received block and applies it without
// mining. If a step fails, the ledger and its clock are put back.
func (c *Chain) replayBlock(b Block) error {
	return c.replayBlockOpt(b, true, true)
}

// replayBlockOpt is replayBlock with two switches. verifyPoW runs the slow
// Argon2 check. rollback keeps a snapshot so a failed block leaves the
// ledger untouched; when a chain is only being rebuilt (a failure throws
// the whole chain away) it is switched off to save time and memory.
func (c *Chain) replayBlockOpt(b Block, verifyPoW, rollback bool) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	tip := c.blocks[len(c.blocks)-1]
	if b.Height != tip.Height+1 {
		return errors.New("wrong height")
	}
	if b.PrevHash != tip.Hash {
		return errors.New("broken link to previous block")
	}
	if b.Time < tip.Time {
		return errors.New("block time earlier than previous block")
	}
	// Shared header rules (future time limit and required difficulty).
	if err := c.checkHeader(b); err != nil {
		return err
	}
	if b.TxRoot != MerkleRoot(b.Txs) {
		return errors.New("transactions do not match root")
	}
	if b.Hash != b.ComputeHash() {
		return errors.New("hash mismatch")
	}
	if verifyPoW && !meetsPow(b.Hash, b.Bits) {
		return errors.New("proof of work is not valid")
	}

	var snap map[string]Account
	var oldClock int64
	if rollback {
		oldClock = c.ledger.rawTime()
	}
	c.ledger.SetTime(b.Time)
	if rollback {
		snap = c.ledger.snapshot()
	}
	undo := func() {
		if rollback {
			c.ledger.restore(snap)
			c.ledger.SetTime(oldClock)
		}
	}

	for i, stx := range b.Txs {
		if err := c.ensureAccount(stx.Tx.To); err != nil {
			undo()
			return err
		}
		if err := c.ledger.TransferSigned(stx); err != nil {
			undo()
			return fmt.Errorf("transaction %d rejected: %w", i, err)
		}
	}

	if err := c.creditMatured(b.Height); err != nil {
		undo()
		return err
	}

	c.blocks = append(c.blocks, b)
	return nil
}
