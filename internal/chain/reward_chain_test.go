package chain

import "testing"

func TestMinedBlockReward(t *testing.T) {
	c := NewChain(1000)

	// The reward of block 1 matures when block 1+MaturityDepth is appended.
	for i := 1; i <= MaturityDepth; i++ {
		if _, err := c.AddMinedBlock(testMiner, nil, int64(1000+i)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := c.Ledger().GetAccount(testMiner); err == nil {
		t.Fatal("reward must not be credited before maturity")
	}
	if c.Ledger().TotalSupply() != 0 {
		t.Fatal("total supply must be zero before maturity")
	}

	if _, err := c.AddMinedBlock(testMiner, nil, int64(1000+MaturityDepth+1)); err != nil {
		t.Fatal(err)
	}
	acc, err := c.Ledger().GetAccount(testMiner)
	if err != nil {
		t.Fatal(err)
	}
	if acc.Balance != InitialReward {
		t.Fatalf("wrong reward: %d", acc.Balance)
	}
	if c.Ledger().TotalSupply() != InitialReward {
		t.Fatal("wrong total supply")
	}
	if err := c.Verify(); err != nil {
		t.Fatal(err)
	}
}
