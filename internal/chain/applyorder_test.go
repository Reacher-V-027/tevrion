package chain

import (
	"strings"
	"testing"
)

// A block that does not link to our tip comes from another branch.
// It must be refused as "does not extend the chain" (a harmless error),
// never as "wrong difficulty" (a forgery error that gets a peer banned),
// even though its difficulty differs from ours.
func TestApplyBlockLinkCheckedBeforeDifficulty(t *testing.T) {
	c := mineAs(t, testMiner, 3, 0)
	tip := c.Tip()

	other := Block{
		Height:   tip.Height + 1,
		Time:     tip.Time,
		PrevHash: strings.Repeat("f", 64),
		Miner:    testMiner1,
		Bits:     c.bitsFor(int(tip.Height)+1) + 1,
	}
	err := c.ApplyBlock(other)
	if err == nil || err.Error() != "block does not extend the chain" {
		t.Fatalf("unlinked block: got %v, want block does not extend the chain", err)
	}

	// A block that links to our tip but has the wrong difficulty is
	// still refused as a real forgery.
	linked := Block{
		Height:   tip.Height + 1,
		Time:     tip.Time,
		PrevHash: tip.Hash,
		Miner:    testMiner1,
		Bits:     c.bitsFor(int(tip.Height)+1) + 1,
	}
	err = c.ApplyBlock(linked)
	if err == nil || err.Error() != "wrong difficulty" {
		t.Fatalf("linked block: got %v, want wrong difficulty", err)
	}
}
