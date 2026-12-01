package chain

// RetargetHalfLife is in seconds. If the chain runs this far ahead
// of schedule, the difficulty doubles (one whole bit more).
// If it runs this far behind, the difficulty halves.
const RetargetHalfLife = 21600

// bitsFor returns the difficulty required for the block at the given
// height. The first mined block uses the starting difficulty; every
// later block compares the chain with an ideal schedule of one block
// per TargetBlockTime, counted from block 1. Only integers are used,
// so every node gets the same result.
func (c *Chain) bitsFor(height int) int {
	if height == 2 {
		return c.blocks[1].Bits
	}
	if height <= 1 {
		return c.bits
	}
	anchor := c.blocks[1]
	prev := c.blocks[height-1]
	ahead := int64(TargetBlockTime)*int64(height-2) - (prev.Time - anchor.Time)
	bits := int64(anchor.Bits) + int64(DifficultyUnit)*ahead/RetargetHalfLife
	if bits < 0 {
		bits = 0
	}
	if bits > MaxBits {
		bits = MaxBits
	}
	return int(bits)
}
