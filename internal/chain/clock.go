package chain

import "time"

// SetTime sets the ledger clock to the block time.
func (l *Ledger) SetTime(t int64) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.now = t
}

// rawTime returns the clock as it was last set; 0 means that no block
// time is set and the system clock is used. It lets a caller put the
// clock back after a block fails.
func (l *Ledger) rawTime() int64 {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.now
}

// currentTime returns the block time, or the system clock if no block time is set.
func (l *Ledger) currentTime() int64 {
	if l.now == 0 {
		return time.Now().Unix()
	}
	return l.now
}
