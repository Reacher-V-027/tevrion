package chain

import (
	"strings"
	"testing"
)

func TestMiningAddressLockType2(t *testing.T) {
	lockAddr := strings.Repeat("ab", 32)

	oldAddr, oldStart := MiningLockAddress, MiningLockStart
	MiningLockAddress, MiningLockStart = lockAddr, 1000
	defer func() { MiningLockAddress, MiningLockStart = oldAddr, oldStart }()

	c := NewChain(1000)
	for i := 1; i <= MaturityDepth+1; i++ {
		if _, err := c.AddMinedBlock(lockAddr, nil, int64(1000+i)); err != nil {
			t.Fatal(err)
		}
	}
	if err := c.Ledger().CreateAccount(testBob); err != nil {
		t.Fatal(err)
	}

	tx := Transaction{From: lockAddr, To: testBob, Amount: Unit, Nonce: 1}
	if err := c.Ledger().Transfer(tx); err == nil {
		t.Fatal("a locked type 2 mining address must not be able to spend")
	}

	l := c.Ledger()
	if l.reservedLock(testBob, MiningLockStart) != 0 {
		t.Fatal("other addresses must not be locked")
	}
	if l.reservedLock(lockAddr, MiningLockStart) == 0 {
		t.Fatal("the type 2 mining address must be locked")
	}
	if l.reservedLock(lockAddr, MiningLockStart+MiningLockDuration) != 0 {
		t.Fatal("the lock must end after two years")
	}

	c.Ledger().SetTime(MiningLockStart + MiningLockDuration)
	if err := c.Ledger().Transfer(tx); err != nil {
		t.Fatal(err)
	}
}
