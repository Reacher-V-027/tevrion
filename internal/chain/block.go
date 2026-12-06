package chain

import (
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/Reacher-V-027/tevrion/internal/sig"
)

// Block groups transactions and links to the previous block by hash.
// Version is the block format version required at its height (see
// BlockVersionAt); it is part of the hashed data.
// Bits is the required number of leading zero bits in the block hash
// (the proof of work difficulty); Nonce is the number found by the miner.
type Block struct {
	Height   uint64
	Version  uint64
	Time     int64
	PrevHash string
	TxRoot   string
	Miner    string
	Bits     int
	Nonce    uint64
	Txs      []SignedTransaction
	Hash     string
}

func txHash(stx SignedTransaction) []byte {
	data := append([]byte{}, stx.Tx.SigningBytes()...)
	data = append(data, stx.PubKey...)
	data = append(data, stx.Signature...)
	return sig.Hash(data)
}

// MerkleRoot summarizes all transactions of a block in one hash.
func oldMerkleRoot(txs []SignedTransaction) string {
	if len(txs) == 0 {
		return hex.EncodeToString(sig.Hash(nil))
	}
	level := make([][]byte, len(txs))
	for i, tx := range txs {
		level[i] = txHash(tx)
	}
	for len(level) > 1 {
		if len(level)%2 == 1 {
			level = append(level, level[len(level)-1])
		}
		next := make([][]byte, 0, len(level)/2)
		for i := 0; i < len(level); i += 2 {
			pair := append(append([]byte{}, level[i]...), level[i+1]...)
			next = append(next, sig.Hash(pair))
		}
		level = next
	}
	return hex.EncodeToString(level[0])
}

// ComputeHash hashes the block header.
func (b Block) ComputeHash() string {
	buf := []byte("tevrion-block-v2|")
	var n [24]byte
	binary.BigEndian.PutUint64(n[:8], b.Version)
	binary.BigEndian.PutUint64(n[8:16], b.Height)
	binary.BigEndian.PutUint64(n[16:], uint64(b.Time))
	buf = append(buf, n[:]...)
	buf = append(buf, '|')
	buf = append(buf, b.PrevHash...)
	buf = append(buf, '|')
	buf = append(buf, b.TxRoot...)
	buf = append(buf, '|')
	buf = append(buf, b.Miner...)
	buf = append(buf, '|')
	var m [16]byte
	binary.BigEndian.PutUint64(m[:8], uint64(b.Bits))
	binary.BigEndian.PutUint64(m[8:], b.Nonce)
	buf = append(buf, m[:]...)
	return hex.EncodeToString(sig.Hash(buf))
}

// Chain is an ordered list of blocks plus the ledger they build.
type Chain struct {
	mu     sync.RWMutex
	blocks []Block
	ledger *Ledger
	bits   int
}

// NewChain creates a chain that starts with a genesis block.
func NewChain(genesisTime int64) *Chain {
	g := Block{
		Height:   0,
		Version:  BlockVersionAt(0),
		Time:     genesisTime,
		PrevHash: strings.Repeat("0", 64),
		TxRoot:   MerkleRoot(nil),
	}
	g.Hash = g.ComputeHash()
	return &Chain{blocks: []Block{g}, ledger: NewLedger()}
}

// SetDifficulty sets the proof of work difficulty (leading zero bits)
// required for the blocks mined from now on. Allowed range: 0 to 32.
func (c *Chain) SetDifficulty(bits int) error {
	if bits < 0 || bits > 32 {
		return errors.New("difficulty must be between 0 and 32 bits")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.bits = bits * DifficultyUnit
	return nil
}

func (c *Chain) Ledger() *Ledger { return c.ledger }

func (c *Chain) Len() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.blocks)
}

func (c *Chain) Tip() Block {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.blocks[len(c.blocks)-1]
}

func (l *Ledger) snapshot() map[string]Account {
	l.mu.RLock()
	defer l.mu.RUnlock()
	m := make(map[string]Account, len(l.accounts))
	for k, v := range l.accounts {
		m[k] = *v
	}
	return m
}

func (l *Ledger) restore(m map[string]Account) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.accounts = make(map[string]*Account, len(m))
	for k, v := range m {
		a := v
		l.accounts[k] = &a
	}
}

// AddBlock applies all transactions; if any fails, nothing changes.
// It pays no block reward.
func (c *Chain) AddBlock(txs []SignedTransaction, t int64) (Block, error) {
	return c.addBlock("", txs, t)
}

// AddMinedBlock is like AddBlock but also pays the block reward to the
// miner's account (which must already exist).
func (c *Chain) AddMinedBlock(miner string, txs []SignedTransaction, t int64) (Block, error) {
	if miner == "" {
		return Block{}, errors.New("miner address required")
	}
	return c.addBlock(miner, txs, t)
}

func (c *Chain) addBlock(miner string, txs []SignedTransaction, t int64) (Block, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	tip := c.blocks[len(c.blocks)-1]
	if t < tip.Time {
		return Block{}, errors.New("block time cannot be earlier than the previous block")
	}
	c.ledger.SetTime(t)
	snap := c.ledger.snapshot()
	for i, stx := range txs {
		if err := c.ledger.TransferSigned(stx); err != nil {
			c.ledger.restore(snap)
			return Block{}, fmt.Errorf("transaction %d rejected: %w", i, err)
		}
	}

	if err := c.creditMatured(tip.Height + 1); err != nil {
		c.ledger.restore(snap)
		return Block{}, err
	}

	b := Block{
		Height:   tip.Height + 1,
		Version:  BlockVersionAt(tip.Height + 1),
		Time:     t,
		PrevHash: tip.Hash,
		TxRoot:   MerkleRoot(txs),
		Miner:    miner,
		Bits:     c.bitsFor(int(tip.Height) + 1),
		Txs:      txs,
	}
	if err := c.checkHeader(b); err != nil {
		c.ledger.restore(snap)
		return Block{}, err
	}
	// Proof of work: try nonces until the hash meets the difficulty.
	for {
		b.Hash = b.ComputeHash()
		if meetsPow(b.Hash, b.Bits) {
			break
		}
		b.Nonce++
	}
	c.blocks = append(c.blocks, b)
	return b, nil
}

// Verify checks every block hash, its proof of work and every link.
func (c *Chain) Verify() error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	for i, b := range c.blocks {
		if b.Height != uint64(i) {
			return fmt.Errorf("block %d: wrong height", i)
		}
		if b.Version != BlockVersionAt(b.Height) {
			return fmt.Errorf("block %d: wrong block version", i)
		}
		if b.TxRoot != MerkleRoot(b.Txs) {
			return fmt.Errorf("block %d: transactions do not match root", i)
		}
		if b.Hash != b.ComputeHash() {
			return fmt.Errorf("block %d: hash mismatch", i)
		}
		if !meetsPow(b.Hash, b.Bits) {
			return fmt.Errorf("block %d: proof of work is not valid", i)
		}
		if i > 0 && b.PrevHash != c.blocks[i-1].Hash {
			return fmt.Errorf("block %d: broken link to previous block", i)
		}
	}
	return nil
}
