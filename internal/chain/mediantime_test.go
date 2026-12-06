package chain

import (
	"strings"
	"testing"
)

func timedBlocks(times ...int64) []Block {
	bs := make([]Block, len(times))
	for i, tm := range times {
		bs[i] = Block{Height: uint64(i), Time: tm}
	}
	return bs
}

func TestMedianTimeValues(t *testing.T) {
	if medianTime(nil) != 0 {
		t.Fatal("empty chain should give 0")
	}
	if got := medianTime(timedBlocks(100)); got != 100 {
		t.Fatalf("one block: got %d", got)
	}
	if got := medianTime(timedBlocks(30, 10, 20)); got != 20 {
		t.Fatalf("three blocks: got %d", got)
	}
	if got := medianTime(timedBlocks(1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11)); got != 6 {
		t.Fatalf("eleven blocks: got %d", got)
	}
	// Only the last 11 blocks count: times 2..12 give median 7.
	if got := medianTime(timedBlocks(1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12)); got != 7 {
		t.Fatalf("twelve blocks: got %d", got)
	}
}

func TestMedianTimeResistsFewManipulatedBlocks(t *testing.T) {
	// Five blocks with far-future times cannot move the median.
	got := medianTime(timedBlocks(1, 2, 3, 4, 5, 6, 10001, 10002, 10003, 10004, 10005))
	if got != 6 {
		t.Fatalf("median moved to %d", got)
	}
}

func TestBlockTimeMustBeAfterMedian(t *testing.T) {
	g := int64(1794700800)
	c := NewChain(g)
	for i := 1; i <= 11; i++ {
		c.blocks = append(c.blocks, Block{Height: uint64(i), Time: g + int64(i)*10, Bits: c.bitsFor(i)})
	}
	// Last 11 blocks have times g+10 ... g+110, so the median is g+60.
	mk := func(tm int64) Block {
		return Block{Height: 12, Version: BlockVersionAt(12), Time: tm, Bits: c.bitsFor(12)}
	}
	for _, tm := range []int64{g, g + 59, g + 60} {
		err := c.checkHeader(mk(tm))
		if err == nil || err.Error() != "block time not after median of recent blocks" {
			t.Fatalf("time %d: expected median refusal, got %v", tm-g, err)
		}
	}
	if err := c.checkHeader(mk(g + 61)); err != nil {
		t.Fatalf("time just after the median refused: %v", err)
	}
}

func TestMinedBlockTimeMustBeAfterMedian(t *testing.T) {
	g := int64(1794700800)
	c := NewChain(g)
	_, err := c.AddBlock(nil, g)
	if err == nil || !strings.Contains(err.Error(), "median") {
		t.Fatalf("block at the genesis time was not refused: %v", err)
	}
	if _, err := c.AddBlock(nil, g+1); err != nil {
		t.Fatalf("block one second after genesis refused: %v", err)
	}
}
