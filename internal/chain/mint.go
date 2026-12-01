package chain

import "errors"

const (
	// Decimals is the number of decimal places of the coin.
	Decimals = 8

	// Unit is one whole coin expressed in the smallest units.
	Unit int64 = 100000000

	// MaxSupply is the fixed maximum number of coins, in smallest units.
	MaxSupply int64 = 21000000 * Unit
)

func (l *Ledger) totalSupplyLocked() int64 {
	var total int64
	for _, account := range l.accounts {
		total += account.Balance
	}

	return total
}

// TotalSupply is the total of all existing coins.
func (l *Ledger) TotalSupply() int64 {
	l.mu.RLock()
	defer l.mu.RUnlock()

	return l.totalSupplyLocked()
}

// Mint issues new coins to an account and never exceeds MaxSupply.
func (l *Ledger) mint(address string, amount int64) error {
	if amount <= 0 {
		return errors.New("amount must be positive")
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	account, exists := l.accounts[address]
	if !exists {
		return errors.New("account not found")
	}

	if l.totalSupplyLocked() > MaxSupply-amount {
		return errors.New("max supply exceeded")
	}

	return account.Credit(amount)
}

// MintForTest gives coins to an account so tests in other packages have a balance.
// The real network creates coins only through block rewards.
func (l *Ledger) MintForTest(address string, amount int64) error {
	return l.mint(address, amount)
}
