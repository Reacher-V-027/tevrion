package chain

import (
	"errors"
	"strings"
)

type Account struct {
	Address string
	Balance int64
	Nonce   uint64
}

func NewAccount(address string) (*Account, error) {
	address = strings.TrimSpace(address)

	if address == "" {
		return nil, errors.New("account address cannot be empty")
	}

	return &Account{
		Address: address,
		Balance: 0,
		Nonce:   0,
	}, nil
}

func (a *Account) Credit(amount int64) error {
	if amount <= 0 {
		return errors.New("amount must be positive")
	}

	if a.Balance > int64(^uint64(0)>>1)-amount {
		return errors.New("balance overflow")
	}

	a.Balance += amount
	return nil
}

func (a *Account) Debit(amount int64) error {
	if amount <= 0 {
		return errors.New("amount must be positive")
	}

	if amount > a.Balance {
		return errors.New("insufficient balance")
	}

	a.Balance -= amount
	return nil
}
