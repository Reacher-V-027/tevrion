package chain

import "errors"

type Transaction struct {
	From   string
	To     string
	Amount int64
	// Fee is paid by the sender on top of Amount and goes to the miner
	// of the block that includes the transaction. It is part of the
	// signed bytes, so nobody can change it after signing.
	Fee   int64
	Nonce uint64
}

// IsValidAddress reports whether s is a canonical address:
// exactly 40 characters, digits and lowercase a-f only.
func IsValidAddress(s string) bool {
	if len(s) != 40 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !(c >= '0' && c <= '9') && !(c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}

func (tx Transaction) Validate() error {
	if !IsValidAddress(tx.From) {
		return errors.New("invalid sender address")
	}

	if !IsValidAddress(tx.To) {
		return errors.New("invalid receiver address")
	}

	if tx.From == tx.To {
		return errors.New("sender and receiver cannot be the same")
	}

	if tx.Amount <= 0 {
		return errors.New("amount must be positive")
	}

	if tx.Fee < 0 {
		return errors.New("fee cannot be negative")
	}

	if tx.Nonce == 0 {
		return errors.New("nonce must be greater than zero")
	}

	return nil
}
