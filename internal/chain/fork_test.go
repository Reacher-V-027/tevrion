package chain

import "testing"

func setup8(c *Chain) error { return c.SetDifficulty(8) }

func mineAs(t *testing.T, miner string, n int, offset int64) *Chain {
	t.Helper()
	c := NewChain(testGenesis)
	if err := c.SetDifficulty(8); err != nil {
		t.Fatal(err)
	}
	if err := c.Ledger().CreateAccount(miner); err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= n; i++ {
		if _, err := c.AddMinedBlock(miner, nil, testGenesis+int64(i)*600+offset); err != nil {
			t.Fatalf("mining block %d: %v", i, err)
		}
	}
	return c
}

func TestReorgToHeavierChain(t *testing.T) {
	long := mineAs(t, testMiner, 10, 0)
	short := mineAs(t, testMiner1, 5, 1)

	ok, err := short.TryReorg(long.BlocksFrom(0), setup8)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("heavier chain was not adopted")
	}
	if short.Tip().Hash != long.Tip().Hash {
		t.Fatal("tip differs after reorg")
	}
	if short.Ledger().TotalSupply() != long.Ledger().TotalSupply() {
		t.Fatal("supply differs after reorg")
	}
}

func TestNoReorgToLighterChain(t *testing.T) {
	long := mineAs(t, testMiner, 10, 0)
	short := mineAs(t, testMiner1, 5, 1)
	before := long.Tip().Hash

	ok, err := long.TryReorg(short.BlocksFrom(0), setup8)
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Fatal("lighter chain must not be adopted")
	}
	if long.Tip().Hash != before {
		t.Fatal("chain changed unexpectedly")
	}
}

func TestNoReorgOnEqualWork(t *testing.T) {
	a := mineAs(t, testMiner, 5, 0)
	b := mineAs(t, testMiner1, 5, 1)
	before := a.Tip().Hash

	ok, err := a.TryReorg(b.BlocksFrom(0), setup8)
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Fatal("equal-work chain must not replace the current one")
	}
	if a.Tip().Hash != before {
		t.Fatal("chain changed unexpectedly")
	}
}
