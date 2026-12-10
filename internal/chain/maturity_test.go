package chain

import "testing"

func maturityMine(t *testing.T, c *Chain, miner string, i int) {
	t.Helper()
	if _, err := c.AddMinedBlock(miner, nil, int64(1000+i)); err != nil {
		t.Fatal(err)
	}
}

func TestMaturityPaysTheRightMiner(t *testing.T) {
	c := NewChain(1000)

	maturityMine(t, c, testAlice, 1)
	for i := 2; i <= MaturityDepth+1; i++ {
		maturityMine(t, c, testBob, i)
	}

	// After MaturityDepth+1 mined blocks only block 1 has matured.
	a, err := c.Ledger().GetAccount(testAlice)
	if err != nil {
		t.Fatal(err)
	}
	if a.Balance != InitialReward {
		t.Fatalf("alice balance: %d", a.Balance)
	}
	if _, err := c.Ledger().GetAccount(testBob); err == nil {
		t.Fatal("bob must not be paid before his first block matures")
	}

	// Block MaturityDepth+2 matures the reward of block 2, which belongs to bob.
	maturityMine(t, c, testBob, MaturityDepth+2)
	b, err := c.Ledger().GetAccount(testBob)
	if err != nil {
		t.Fatal(err)
	}
	if b.Balance != InitialReward {
		t.Fatalf("bob balance: %d", b.Balance)
	}
	if c.Ledger().TotalSupply() != 2*InitialReward {
		t.Fatal("wrong total supply")
	}
	if err := c.Verify(); err != nil {
		t.Fatal(err)
	}
}
