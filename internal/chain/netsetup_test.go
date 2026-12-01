package chain

import "testing"

func TestNetworkSetupRejectsOtherGenesis(t *testing.T) {
	if err := NetworkSetup(NewChain(NetworkGenesisTime + 1)); err == nil {
		t.Fatal("a chain with another genesis time must be refused")
	}
	c, err := NewNetworkChain()
	if err != nil || c.Len() != 1 {
		t.Fatalf("new network chain: %v", err)
	}
}

func TestPrepareBlockKeepsLedgerClock(t *testing.T) {
	c := NewChain(testGenesis)
	if err := c.SetDifficulty(8); err != nil {
		t.Fatal(err)
	}
	if err := c.Ledger().CreateAccount(testMiner); err != nil {
		t.Fatal(err)
	}
	c.Ledger().SetTime(777)
	if _, _, _, err := c.PrepareBlock(testMiner, nil, testGenesis+600); err != nil {
		t.Fatal(err)
	}
	if got := c.Ledger().rawTime(); got != 777 {
		t.Fatalf("ledger clock changed to %d", got)
	}
}
