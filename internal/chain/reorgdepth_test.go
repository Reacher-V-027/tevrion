package chain

import (
	"errors"
	"testing"
)

// A heavier chain that forks deeper than MaxReorgDepth must be refused,
// and the current chain must stay untouched.
func TestReorgTooDeepRefused(t *testing.T) {
	cur := mineAs(t, testMiner1, MaxReorgDepth+2, 1)
	heavier := mineAs(t, testMiner, MaxReorgDepth+12, 0)
	before := cur.Tip().Hash

	ok, err := cur.TryReorg(heavier.BlocksFrom(0), setup8)
	if !errors.Is(err, ErrReorgTooDeep) {
		t.Fatalf("expected ErrReorgTooDeep, got ok=%v err=%v", ok, err)
	}
	if ok {
		t.Fatal("deep reorg was adopted")
	}
	if cur.Tip().Hash != before {
		t.Fatal("chain changed after a refused reorg")
	}
}

// A heavier chain that forks exactly at the limit is still accepted.
func TestReorgAtMaxDepthAccepted(t *testing.T) {
	cur := mineAs(t, testMiner1, MaxReorgDepth, 1)
	heavier := mineAs(t, testMiner, MaxReorgDepth+5, 0)

	ok, err := cur.TryReorg(heavier.BlocksFrom(0), setup8)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("reorg at the allowed depth was not adopted")
	}
	if cur.Tip().Hash != heavier.Tip().Hash {
		t.Fatal("tip differs after reorg")
	}
}
