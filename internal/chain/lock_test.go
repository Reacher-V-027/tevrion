package chain

import "testing"

func TestMiningAddressLock(t *testing.T) {
	oldAddr, oldStart := MiningLockAddress, MiningLockStart
	MiningLockAddress, MiningLockStart = testAlice, 1000
	defer func() { MiningLockAddress, MiningLockStart = oldAddr, oldStart }()

	c := NewChain(1000)
	for i := 1; i <= MaturityDepth+1; i++ {
		if _, err := c.AddMinedBlock(testAlice, nil, int64(1000+i)); err != nil {
			t.Fatal(err)
		}
	}
	if err := c.Ledger().CreateAccount(testBob); err != nil {
		t.Fatal(err)
	}

	tx := Transaction{From: testAlice, To: testBob, Amount: Unit, Nonce: 1}
	if err := c.Ledger().Transfer(tx); err == nil {
		t.Fatal("the locked mining address must not be able to spend")
	}

	c.Ledger().SetTime(MiningLockStart + MiningLockDuration)
	if err := c.Ledger().Transfer(tx); err != nil {
		t.Fatal(err)
	}
}
