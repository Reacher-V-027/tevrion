package chain

import (
	"encoding/hex"
	"math/big"
)

// DifficultyUnit is how many difficulty units make one whole bit.
// Block.Bits is measured in these units, so difficulty can move in
// steps of about 4.4% instead of doubling or halving.
const DifficultyUnit = 16

// workTable[k] = round(2^32 * 2^(k/16)).
var workTable = [DifficultyUnit]int64{
	4294967296, 4485121744, 4683695048, 4891059943,
	5107605667, 5333738689, 5569883475, 5816483285,
	6074001000, 6342919999, 6623745059, 6917003306,
	7223245206, 7543045592, 7877004752, 8225749546,
}

// targetTable[k] = round(2^32 * 2^(-k/16)).
var targetTable = [DifficultyUnit]int64{
	4294967296, 4112874773, 3938502376, 3771522796,
	3611622603, 3458501653, 3311872529, 3171459999,
	3037000500, 2908241642, 2784941738, 2666869345,
	2553802834, 2445529972, 2341847524, 2242560872,
}

// targetFor returns the target for the given difficulty units: a hash
// passes if, read as a 256-bit number, it is below this value.
// Only integer math is used so every node gets the same result.
func targetFor(bits int) *big.Int {
	if bits < 0 {
		bits = 0
	}
	whole := bits / DifficultyUnit
	frac := bits % DifficultyUnit
	if whole > 255 {
		return new(big.Int)
	}
	t := new(big.Int).Lsh(big.NewInt(1), uint(256-whole))
	t.Mul(t, big.NewInt(targetTable[frac]))
	return t.Rsh(t, 32)
}

// meetsTarget reports whether a 32-byte hash (hex) is below the target.
func meetsTarget(hashHex string, bits int) bool {
	h, err := hex.DecodeString(hashHex)
	if err != nil || len(h) != 32 {
		return false
	}
	return new(big.Int).SetBytes(h).Cmp(targetFor(bits)) < 0
}

// workForBits returns the expected work of one block, about
// 2^(bits/16), used to compare chains.
func workForBits(bits int) *big.Int {
	if bits < 0 {
		bits = 0
	}
	whole := bits / DifficultyUnit
	frac := bits % DifficultyUnit
	w := new(big.Int).Lsh(big.NewInt(workTable[frac]), uint(whole))
	return w.Rsh(w, 32)
}
