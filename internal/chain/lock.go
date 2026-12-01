package chain

import "math"

// MiningLockDuration is how long the declared mining address stays fully
// locked after launch: two years, in seconds.
const MiningLockDuration int64 = 2 * 365 * 24 * 60 * 60

// MiningLockAddress is the declared mining address and MiningLockStart is
// the genesis time of the network. Both are set once at launch.
// While MiningLockAddress is empty no lock applies.
var (
	MiningLockAddress string
	MiningLockStart   int64
)

// reservedLock returns how many coins cannot be spent from address at time
// now. Until MiningLockStart+MiningLockDuration the whole balance of the
// declared mining address is locked.
func (l *Ledger) reservedLock(address string, now int64) int64 {
	if MiningLockAddress == "" || address != MiningLockAddress {
		return 0
	}
	if now >= MiningLockStart+MiningLockDuration {
		return 0
	}
	return math.MaxInt64
}
