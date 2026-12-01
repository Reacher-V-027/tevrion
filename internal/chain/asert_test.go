package chain

import (
	"math"
	"testing"
)

func TestBitsForOnSchedule(t *testing.T) {
	const u = DifficultyUnit
	start := 40 * u
	c := testChainWithStep(start, TargetBlockTime, 400)
	for h := 1; h < 400; h++ {
		if got := c.bitsFor(h); got != start {
			t.Fatalf("height %d: got %d, want %d", h, got, start)
		}
	}
}

func TestBitsForFastAndSlow(t *testing.T) {
	const u = DifficultyUnit
	start := 40 * u
	fast := testChainWithStep(start, TargetBlockTime/2, 400)
	slow := testChainWithStep(start, TargetBlockTime*2, 400)

	// At height 290 the fast chain is 288 blocks ahead of schedule by
	// half a block time each, the slow chain is 288 blocks behind it by
	// one block time each. A lead of one RetargetHalfLife is one whole bit.
	ahead := 288 * int64(TargetBlockTime-TargetBlockTime/2)
	behind := 288 * int64(TargetBlockTime*2-TargetBlockTime)
	wantFast := start + int(int64(u)*ahead/RetargetHalfLife)
	wantSlow := start - int(int64(u)*behind/RetargetHalfLife)

	if got := fast.bitsFor(290); got != wantFast {
		t.Fatalf("fast: got %d, want %d", got, wantFast)
	}
	if got := slow.bitsFor(290); got != wantSlow {
		t.Fatalf("slow: got %d, want %d", got, wantSlow)
	}
	pf, ps := start, start
	for h := 1; h < 400; h++ {
		f, s := fast.bitsFor(h), slow.bitsFor(h)
		if f < pf {
			t.Fatalf("fast chain: difficulty fell at %d", h)
		}
		if s > ps {
			t.Fatalf("slow chain: difficulty rose at %d", h)
		}
		pf, ps = f, s
	}
}

func TestBitsForLimits(t *testing.T) {
	top := testChainWithStep(MaxBits, 1, 400)
	bottom := testChainWithStep(0, 100000, 400)
	for h := 1; h < 400; h++ {
		if got := top.bitsFor(h); got != MaxBits {
			t.Fatalf("top: height %d got %d", h, got)
		}
		if got := bottom.bitsFor(h); got != 0 {
			t.Fatalf("bottom: height %d got %d", h, got)
		}
	}
}

func TestBitsForFollowsHashrate(t *testing.T) {
	const u = DifficultyUnit
	start := 40 * u
	for _, delta := range []int{4 * u, -4 * u, 8 * u} {
		hash := start
		c := &Chain{bits: start}
		c.blocks = append(c.blocks, Block{Height: 0, Time: 0, Bits: start})
		for h := 1; h <= 4000; h++ {
			if h == 300 {
				hash = start + delta
			}
			bits := c.bitsFor(h)
			d := float64(bits-hash) / float64(u)
			gap := int64(math.Round(float64(TargetBlockTime) * math.Pow(2, d)))
			if gap < 1 {
				gap = 1
			}
			prev := c.blocks[len(c.blocks)-1]
			c.blocks = append(c.blocks, Block{Height: uint64(h), Time: prev.Time + gap, Bits: bits})
		}
		last := c.blocks[len(c.blocks)-1]
		if diff := last.Bits - hash; diff > 2 || diff < -2 {
			t.Fatalf("delta %d: difficulty ended %d away from the hashrate", delta, diff)
		}
	}
}
