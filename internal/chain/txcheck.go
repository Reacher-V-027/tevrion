package chain

import (
	"errors"

	"github.com/Reacher-V-027/tevrion/internal/sig"
)

// PubKeyLen is the only accepted public key size for type 1 addresses:
// compressed secp256k1. Other encodings of the same key are refused,
// so one key can never control two different addresses.
const PubKeyLen = 33

// HybridPubKeyLen is the only accepted public key size for type 2
// addresses: 33 bytes ECDSA + 1952 bytes ML-DSA-65.
const HybridPubKeyLen = 1985

// CheckSignature verifies a signed transaction without touching balances.
// The sender address length decides which rule applies, and the key
// length must match it, so a type 1 key can never act for a type 2 address.
func (stx SignedTransaction) CheckSignature() error {
	if err := stx.Tx.Validate(); err != nil {
		return err
	}

	switch AddressType(stx.Tx.From) {
	case AddrTypeLegacy:
		if len(stx.PubKey) != PubKeyLen {
			return errors.New("public key must be 33 bytes (compressed)")
		}
		if AddressFromPubKey(stx.PubKey) != stx.Tx.From {
			return errors.New("public key does not match sender address")
		}
		if !sig.Verify(stx.PubKey, stx.Tx.SigningBytes(), stx.Signature) {
			return errors.New("invalid signature")
		}
	case AddrTypeHybrid:
		if len(stx.PubKey) != HybridPubKeyLen {
			return errors.New("hybrid public key has the wrong size")
		}
		if AddressFromPubKey(stx.PubKey) != stx.Tx.From {
			return errors.New("public key does not match sender address")
		}
		if !sig.HybridVerify(stx.PubKey, stx.Tx.SigningBytes(), stx.Signature) {
			return errors.New("invalid signature")
		}
	default:
		return errors.New("unknown address type")
	}
	return nil
}
