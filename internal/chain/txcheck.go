package chain

import (
	"errors"

	"github.com/Reacher-V-027/tevrion/internal/sig"
)

// PubKeyLen is the only accepted public key size: compressed secp256k1.
// Other encodings of the same key are refused, so one key can never
// control two different addresses.
const PubKeyLen = 33

// CheckSignature verifies a signed transaction without touching balances.
func (stx SignedTransaction) CheckSignature() error {
	if err := stx.Tx.Validate(); err != nil {
		return err
	}
	if len(stx.PubKey) != PubKeyLen {
		return errors.New("public key must be 33 bytes (compressed)")
	}
	if AddressFromPubKey(stx.PubKey) != stx.Tx.From {
		return errors.New("public key does not match sender address")
	}
	if !sig.Verify(stx.PubKey, stx.Tx.SigningBytes(), stx.Signature) {
		return errors.New("invalid signature")
	}
	return nil
}
