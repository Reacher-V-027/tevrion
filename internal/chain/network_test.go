package chain

import "testing"

func TestApplyBlockFromPeer(t *testing.T) {
	a := NewChain(1000)
	for i := 1; i <= 3; i++ {
		if _, err := a.AddBlock(nil, int64(1000+i*60)); err != nil {
			t.Fatal(err)
		}
	}

	// a fresh chain catches up using only the peer's blocks
	b := NewChain(1000)
	for _, blk := range a.BlocksFrom(1) {
		if err := b.ApplyBlock(blk); err != nil {
			t.Fatal(err)
		}
	}
	if b.Tip().Hash != a.Tip().Hash {
		t.Fatal("tips differ after sync")
	}

	// a block with too little work is refused
	c := NewChain(1000)
	if err := c.SetDifficulty(4); err != nil {
		t.Fatal(err)
	}
	if err := c.ApplyBlock(a.BlocksFrom(1)[0]); err == nil {
		t.Fatal("expected a wrong difficulty error")
	}

	// a block with a far away height is refused without a crash
	far := a.BlocksFrom(1)[0]
	far.Height = 1000
	d := NewChain(1000)
	if err := d.ApplyBlock(far); err == nil {
		t.Fatal("expected an error for a far block")
	}
}
