package main

import (
	"fmt"

	"github.com/decred/dcrd/dcrec/secp256k1/v4"

	"github.com/Reacher-V-027/tevrion/internal/chain"
	"github.com/Reacher-V-027/tevrion/internal/sig"
)

const (
	classicKeyLen = 32 // ECDSA key only: type 1 address
	hybridKeyLen  = 64 // ECDSA key + ML-DSA seed: type 2 address
)

// walletKey holds one wallet key. seed is nil for a classic (type 1) key.
type walletKey struct {
	priv *secp256k1.PrivateKey
	seed []byte
}

func newWalletKey(hybrid bool) (*walletKey, error) {
	priv, err := sig.NewKey()
	if err != nil {
		return nil, err
	}
	k := &walletKey{priv: priv}
	if hybrid {
		seed, err := sig.NewMLDSASeed()
		if err != nil {
			return nil, err
		}
		k.seed = seed
	}
	return k, nil
}

// parseWalletKey reads the raw bytes of a key file: 32 bytes is a
// classic key, 64 bytes is a hybrid key. Any other length is refused.
func parseWalletKey(raw []byte) (*walletKey, error) {
	switch len(raw) {
	case classicKeyLen:
		return &walletKey{priv: secp256k1.PrivKeyFromBytes(raw)}, nil
	case hybridKeyLen:
		seed := append([]byte(nil), raw[classicKeyLen:]...)
		if _, err := sig.MLDSAPublicKey(seed); err != nil {
			return nil, err
		}
		priv := secp256k1.PrivKeyFromBytes(raw[:classicKeyLen])
		return &walletKey{priv: priv, seed: seed}, nil
	}
	return nil, fmt.Errorf("key has a wrong length")
}

// raw returns the bytes stored (encrypted) in the key file.
func (k *walletKey) raw() []byte {
	out := make([]byte, 0, hybridKeyLen)
	out = append(out, k.priv.Serialize()...)
	out = append(out, k.seed...)
	return out
}

func (k *walletKey) typeName() string {
	if k.seed == nil {
		return "1 (classic)"
	}
	return "2 (quantum-resistant hybrid)"
}

func (k *walletKey) pubKey() ([]byte, error) {
	if k.seed == nil {
		return sig.PublicKeyBytes(k.priv), nil
	}
	return sig.HybridPublicKey(k.priv, k.seed)
}

func (k *walletKey) address() string {
	pub, err := k.pubKey()
	if err != nil {
		fail("error:", err)
	}
	return chain.AddressFromPubKey(pub)
}

func (k *walletKey) sign(tx chain.Transaction) (chain.SignedTransaction, error) {
	if k.seed == nil {
		return chain.SignTransaction(k.priv, tx), nil
	}
	return chain.SignHybridTransaction(k.priv, k.seed, tx)
}
