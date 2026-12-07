package chain

import "testing"

func TestHonestBlockAfterFutureStampedBlock(t *testing.T) {
	c := NewChain(1000)
	for i := 1; i <= 12; i++ {
		if _, err := c.AddMinedBlock(testAlice, nil, int64(1000+i)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := c.AddMinedBlock(testAlice, nil, 1012+7200); err != nil {
		t.Fatal(err)
	}
	if _, err := c.AddMinedBlock(testAlice, nil, 1013); err != nil {
		t.Fatalf("an honest block was refused after a block stamped ahead: %v", err)
	}
	if _, err := c.AddMinedBlock(testAlice, nil, 1009); err == nil {
		t.Fatal("a block not later than the median time must be refused")
	}
}
