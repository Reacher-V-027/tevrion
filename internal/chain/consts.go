package chain

const (
	// TargetBlockTime is the wanted time between blocks, in seconds
	// (10 minutes).
	TargetBlockTime = 600
	// MaxBits is the highest allowed difficulty, in difficulty units
	// (64 whole bits).
	MaxBits = 64 * DifficultyUnit
	// Symbol is the ticker of the coin, shown in user-facing text.
	Symbol = "TEVR"
)
