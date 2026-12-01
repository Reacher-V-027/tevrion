package chain

import (
	"path/filepath"
	"testing"
)

const testGenesis = int64(1700000000)

func mineTestChain(t *testing.T, n int) *Chain {
	t.Helper()
	c := NewChain(testGenesis)
	if err := c.SetDifficulty(8); err != nil {
		t.Fatal(err)
	}
	if err := c.Ledger().CreateAccount(testMiner1); err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= n; i++ {
		if _, err := c.AddMinedBlock(testMiner1, nil, testGenesis+int64(i)*600); err != nil {
			t.Fatalf("mining block %d: %v", i, err)
		}
	}
	return c
}

func TestSync25Blocks(t *testing.T) {
	a := mineTestChain(t, 25)

	b := NewChain(testGenesis)
	if err := b.SetDifficulty(8); err != nil {
		t.Fatal(err)
	}
	if err := b.Ledger().CreateAccount(testMiner1); err != nil {
		t.Fatal(err)
	}
	for _, blk := range a.BlocksFrom(0) {
		if blk.Height == 0 {
			continue
		}
		if err := b.ApplyBlock(blk); err != nil {
			t.Fatalf("apply block %d: %v", blk.Height, err)
		}
	}

	if a.Len() != b.Len() {
		t.Fatalf("length differs: %d vs %d", a.Len(), b.Len())
	}
	if a.Tip().Hash != b.Tip().Hash {
		t.Fatal("tip hash differs")
	}
	if a.Ledger().TotalSupply() != b.Ledger().TotalSupply() {
		t.Fatal("supply differs")
	}
	if err := b.Verify(); err != nil {
		t.Fatal(err)
	}
}

func TestSaveLoad25Blocks(t *testing.T) {
	a := mineTestChain(t, 25)
	path := filepath.Join(t.TempDir(), "chain.jsonl")

	if err := a.Save(path); err != nil {
		t.Fatal(err)
	}
	b, err := LoadChain(path, setup8)
	if err != nil {
		t.Fatal(err)
	}

	if a.Len() != b.Len() {
		t.Fatalf("length differs: %d vs %d", a.Len(), b.Len())
	}
	if a.Tip().Hash != b.Tip().Hash {
		t.Fatal("tip hash differs")
	}
	if a.Ledger().TotalSupply() != b.Ledger().TotalSupply() {
		t.Fatal("supply differs")
	}
}
