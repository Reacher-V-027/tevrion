// Package walletseed derives all wallet keys from one 32-byte secret.
// The same 32 bytes are shown to the user as 24 recovery words.
package walletseed

import (
	"crypto/sha256"
	"errors"
	"io"

	"github.com/decred/dcrd/dcrec/secp256k1/v4"
	"golang.org/x/crypto/hkdf"
)

// EntropyLen is the size of the wallet secret in bytes (256 bits).
const EntropyLen = 32

const (
	ecdsaLabel = "tevrion-wallet-v1/ecdsa/"
	mldsaLabel = "tevrion-wallet-v1/mldsa65"
)

// Derive returns the 32-byte ECDSA private key and the 32-byte ML-DSA
// seed for one wallet secret. The same input always gives the same output.
func Derive(entropy []byte) (ecdsaKey, mldsaSeed []byte, err error) {
	if len(entropy) != EntropyLen {
		return nil, nil, errors.New("wallet secret must be 32 bytes")
	}

	// The ECDSA key must be non-zero and below the curve order. This
	// almost never fails, but a counter makes the loop fully safe.
	for counter := 0; counter < 256; counter++ {
		info := append([]byte(ecdsaLabel), byte(counter))
		buf := make([]byte, 32)
		r := hkdf.New(sha256.New, entropy, nil, info)
		if _, err := io.ReadFull(r, buf); err != nil {
			return nil, nil, err
		}
		var s secp256k1.ModNScalar
		overflow := s.SetByteSlice(buf)
		zero := s.IsZero()
		s.Zero()
		if !overflow && !zero {
			ecdsaKey = buf
			break
		}
	}
	if ecdsaKey == nil {
		return nil, nil, errors.New("could not derive a valid key")
	}

	mldsaSeed = make([]byte, 32)
	r := hkdf.New(sha256.New, entropy, nil, []byte(mldsaLabel))
	if _, err := io.ReadFull(r, mldsaSeed); err != nil {
		return nil, nil, err
	}
	return ecdsaKey, mldsaSeed, nil
}
