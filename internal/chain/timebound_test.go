package chain

import (
	"testing"
	"time"
)

func mineAt(t *testing.T, ts int64) Block {
	c := NewChain(1000)
	if err := c.Ledger().CreateAccount(testMiner); err != nil {
		t.Fatal(err)
	}
	b, err := c.AddMinedBlock(testMiner, nil, ts)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestFutureBlockRefused(t *testing.T) {
	now := time.Now().Unix()

	far := mineAt(t, now)
	far.Time = now + 3*60*60
	if err := NewChain(1000).ApplyBlock(far); err == nil {
		t.Fatal("block dated 3 hours ahead was accepted")
	}

	near := mineAt(t, now+60)
	if err := NewChain(1000).ApplyBlock(near); err != nil {
		t.Fatalf("block dated 1 minute ahead was refused: %v", err)
	}
}
