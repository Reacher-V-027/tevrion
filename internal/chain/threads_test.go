package chain

import "testing"

func TestMineCandidateWithSeveralThreads(t *testing.T) {
	SetMiningThreads(3)
	defer SetMiningThreads(1)
	c := NewChain(testGenesis)
	if err := c.SetDifficulty(8); err != nil {
		t.Fatal(err)
	}
	if err := c.Ledger().CreateAccount(testMiner); err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 3; i++ {
		b, _, _, err := c.PrepareBlock(testMiner, nil, testGenesis+int64(i)*600)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := c.MineCandidate(b, nil); err != nil {
			t.Fatalf("block %d: %v", i, err)
		}
	}
	if c.Len() != 4 {
		t.Fatalf("length %d, want 4", c.Len())
	}
	if err := c.Verify(); err != nil {
		t.Fatal(err)
	}
}
