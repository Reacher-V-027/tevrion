package chain

import (
	"encoding/hex"
	"math/big"
	"testing"
)

// hashWithZeroBits returns a 32-byte hash (hex) that starts with exactly
// n zero bits followed by one bits.
func hashWithZeroBits(n int) string {
	b := make([]byte, 32)
	for i := range b {
		b[i] = 0xff
	}
	for i := 0; i < n; i++ {
		b[i/8] &^= 0x80 >> uint(i%8)
	}
	return hex.EncodeToString(b)
}

func TestMeetsTargetWholeBits(t *testing.T) {
	for _, n := range []int{0, 1, 8, 13, 40} {
		h := hashWithZeroBits(n)
		if !meetsTarget(h, n*DifficultyUnit) {
			t.Fatalf("hash with %d zero bits must pass %d bits", n, n)
		}
		if meetsTarget(h, (n+1)*DifficultyUnit) {
			t.Fatalf("hash with %d zero bits must fail %d bits", n, n+1)
		}
	}
}

func TestMeetsTargetBadInput(t *testing.T) {
	if meetsTarget("zz", 0) {
		t.Fatal("invalid hex must fail")
	}
	if meetsTarget("ab", 0) {
		t.Fatal("a short hash must fail")
	}
}

func TestTargetForShape(t *testing.T) {
	want := new(big.Int).Lsh(big.NewInt(1), 248)
	if targetFor(8*DifficultyUnit).Cmp(want) != 0 {
		t.Fatal("8 whole bits must give exactly 2^248")
	}
	for b := 0; b < MaxBits; b++ {
		if targetFor(b+1).Cmp(targetFor(b)) >= 0 {
			t.Fatalf("target must shrink at %d", b)
		}
	}
}

func TestWorkForBitsShape(t *testing.T) {
	for k := 0; k <= 40; k++ {
		want := new(big.Int).Lsh(big.NewInt(1), uint(k))
		if workForBits(k*DifficultyUnit).Cmp(want) != 0 {
			t.Fatalf("%d whole bits must give exactly 2^%d", k, k)
		}
	}
	for b := 0; b < MaxBits; b++ {
		if workForBits(b+1).Cmp(workForBits(b)) < 0 {
			t.Fatalf("work must not shrink at %d", b)
		}
	}
	mid := workForBits(10*DifficultyUnit + 8)
	low := new(big.Int).Lsh(big.NewInt(1), 10)
	high := new(big.Int).Lsh(big.NewInt(1), 11)
	if mid.Cmp(low) <= 0 || mid.Cmp(high) >= 0 {
		t.Fatal("half a bit must lie between the neighbouring whole bits")
	}
}
