package chain

import "testing"

func TestProofOfWork(t *testing.T) {
	c := NewChain(1000)
	c.Ledger().CreateAccount(testMiner)

	if err := c.SetDifficulty(12); err != nil {
		t.Fatal(err)
	}
	b, err := c.AddMinedBlock(testMiner, nil, 1001)
	if err != nil {
		t.Fatal(err)
	}
	if b.Bits != 12*DifficultyUnit {
		t.Fatalf("wrong difficulty in block: %d", b.Bits)
	}
	if !meetsPow(b.Hash, 12*DifficultyUnit) {
		t.Fatal("hash does not meet the difficulty")
	}
	if err := c.Verify(); err != nil {
		t.Fatal(err)
	}

	// Changing the nonce must be detected.
	c.blocks[1].Nonce++
	if err := c.Verify(); err == nil {
		t.Fatal("tampered nonce was not detected")
	}
	c.blocks[1].Nonce--
	if err := c.Verify(); err != nil {
		t.Fatal(err)
	}

	if err := c.SetDifficulty(99); err == nil {
		t.Fatal("expected error for too high difficulty")
	}
}
