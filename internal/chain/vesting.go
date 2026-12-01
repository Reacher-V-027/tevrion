package chain

// Lock describes coins that unlock gradually over time.
// It is kept for the ledger's lock table; no allocation uses it at launch.
type Lock struct {
	Total    int64
	Start    int64
	Period   int64
	Tranches int64
}

// lockedFor returns how many coins are still locked for an address.
// The caller must already hold l.mu.
func (l *Ledger) lockedFor(address string, now int64) int64 {
	return l.reservedLock(address, now)
}
