package chain

const (
	// HalvingInterval is the number of blocks between reward halvings.
	HalvingInterval int64 = 210000

	// InitialReward is the first block reward: 50 coins.
	// With halving every 210000 blocks the total supply is 21 million.
	InitialReward int64 = 50 * Unit
)

// RewardAt returns the block reward at the given height.
func RewardAt(height int64) int64 {
	halvings := height / HalvingInterval
	if halvings >= 63 {
		return 0
	}
	return InitialReward >> uint(halvings)
}
