package chain

// BlockVersionAt returns the block version that consensus requires at
// the given height. Today every height uses version 1.
//
// This function is the upgrade door: to activate a stronger hash or a
// new rule at a set block height, the new version is returned from that
// height on, and blocks carrying any other version are refused.
func BlockVersionAt(height uint64) uint64 {
	return 1
}
