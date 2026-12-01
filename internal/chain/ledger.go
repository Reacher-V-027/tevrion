package chain

import (
	"errors"
	"math"
	"sync"
)

type Ledger struct {
	mu       sync.RWMutex
	accounts map[string]*Account
	locks    map[string]Lock
	now      int64
}

func NewLedger() *Ledger {
	return &Ledger{
		accounts: make(map[string]*Account),
		locks:    make(map[string]Lock),
	}
}

func (l *Ledger) CreateAccount(address string) error {
	account, err := NewAccount(address)
	if err != nil {
		return err
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	if _, exists := l.accounts[address]; exists {
		return errors.New("account already exists")
	}

	l.accounts[address] = account
	return nil
}

func (l *Ledger) GetAccount(address string) (*Account, error) {
	l.mu.RLock()
	defer l.mu.RUnlock()

	account, exists := l.accounts[address]
	if !exists {
		return nil, errors.New("account not found")
	}

	copy := *account
	return &copy, nil
}

// Transfer moves tx.Amount to the receiver. The sender pays tx.Amount plus
// tx.Fee; the fee is not credited here, the miner of the block receives it
// when that block matures (see creditMatured).
func (l *Ledger) Transfer(tx Transaction) error {
	if err := tx.Validate(); err != nil {
		return err
	}

	if tx.Amount > math.MaxInt64-tx.Fee {
		return errors.New("amount plus fee overflow")
	}
	total := tx.Amount + tx.Fee

	l.mu.Lock()
	defer l.mu.Unlock()

	sender, exists := l.accounts[tx.From]
	if !exists {
		return errors.New("sender account not found")
	}

	receiver, exists := l.accounts[tx.To]
	if !exists {
		ra, rerr := NewAccount(tx.To)
		if rerr != nil {
			return rerr
		}
		receiver = ra
	}

	if tx.Nonce != sender.Nonce+1 {
		return errors.New("invalid transaction nonce")
	}

	if sender.Balance < total {
		return errors.New("insufficient balance")
	}

	if sender.Balance-total < l.lockedFor(tx.From, l.currentTime()) {
		return errors.New("amount exceeds unlocked balance")
	}

	if receiver.Balance > math.MaxInt64-tx.Amount {
		return errors.New("receiver balance overflow")
	}

	sender.Balance -= total
	receiver.Balance += tx.Amount
	l.accounts[tx.To] = receiver
	sender.Nonce++

	return nil
}
