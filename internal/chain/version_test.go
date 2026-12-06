package chain

import (
	"strings"
	"testing"
)

func TestBlockVersionAtIsOneToday(t *testing.T) {
	for _, h := range []uint64{0, 1, 144, 105120, 10000000} {
		if BlockVersionAt(h) != 1 {
			t.Fatalf("height %d: expected version 1", h)
		}
	}
}

func TestGenesisHasRequiredVersion(t *testing.T) {
	c := NewChain(1794700800)
	if c.Tip().Version != BlockVersionAt(0) {
		t.Fatal("genesis block has the wrong version")
	}
	if err := c.Verify(); err != nil {
		t.Fatalf("fresh chain does not verify: %v", err)
	}
}

func TestVersionChangesBlockHash(t *testing.T) {
	a := Block{Height: 1, Version: 1, Time: 1794700800, PrevHash: strings.Repeat("0", 64)}
	b := a
	b.Version = 2
	if a.ComputeHash() == b.ComputeHash() {
		t.Fatal("changing the version did not change the block hash")
	}
}

func TestWrongVersionRefusedByCheckHeader(t *testing.T) {
	c := NewChain(1794700800)
	good := Block{Height: 1, Version: 1, Time: 1794700801, Bits: c.bitsFor(1)}
	if err := c.checkHeader(good); err != nil {
		t.Fatalf("block with the right version refused: %v", err)
	}
	for _, v := range []uint64{0, 2, 1 << 40} {
		bad := good
		bad.Version = v
		err := c.checkHeader(bad)
		if err == nil || err.Error() != "wrong block version" {
			t.Fatalf("version %d: expected wrong block version, got %v", v, err)
		}
	}
}

func TestVerifyRefusesWrongVersion(t *testing.T) {
	c := NewChain(1794700800)
	c.blocks[0].Version = 2
	err := c.Verify()
	if err == nil || !strings.Contains(err.Error(), "wrong block version") {
		t.Fatalf("expected wrong block version, got %v", err)
	}
}
