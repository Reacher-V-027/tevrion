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

// Address types. The type is implied by the address length:
// type 1 is 40 hex characters (ECDSA key), type 2 is 64 hex characters
// (hybrid ECDSA + ML-DSA key).
const (
	AddrTypeLegacy = 1
	AddrTypeHybrid = 2

	addrLenLegacy = 40
	addrLenHybrid = 64
)

// AddressType returns 1 or 2 for a well-sized address, 0 otherwise.
func AddressType(addr string) int {
	switch len(addr) {
	case addrLenLegacy:
		return AddrTypeLegacy
	case addrLenHybrid:
		return AddrTypeHybrid
	}
	return 0
}

// IsValidAddress reports whether s is a canonical address:
// 40 characters (type 1) or 64 characters (type 2),
// digits and lowercase a-f only.
func IsValidAddress(s string) bool {
	if len(s) != addrLenLegacy && len(s) != addrLenHybrid {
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
