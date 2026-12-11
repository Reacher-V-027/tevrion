package main

import (
	"crypto/rand"
	"fmt"

	"github.com/decred/dcrd/dcrec/secp256k1/v4"

	"github.com/Reacher-V-027/tevrion/internal/chain"
	"github.com/Reacher-V-027/tevrion/internal/sig"
	"github.com/Reacher-V-027/tevrion/internal/walletseed"
)

const typeClassic byte = 1
const typeHybrid byte = 2

// rawKeyLen is the size of the secret inside the key file:
// one type byte plus the 32-byte wallet secret.
const rawKeyLen = 1 + walletseed.EntropyLen

// walletKey holds one wallet. Everything is derived from entropy, the
// same 32 bytes that are shown to the user as 24 recovery words.
// seed is nil for a classic (type 1) wallet.
type walletKey struct {
	entropy []byte
	priv    *secp256k1.PrivateKey
	seed    []byte
}

func walletKeyFromEntropy(entropy []byte, hybrid bool) (*walletKey, error) {
	ecdsaKey, mldsaSeed, err := walletseed.Derive(entropy)
	if err != nil {
		return nil, err
	}
	k := &walletKey{
		entropy: append([]byte(nil), entropy...),
		priv:    secp256k1.PrivKeyFromBytes(ecdsaKey),
	}
	if hybrid {
		if _, err := sig.MLDSAPublicKey(mldsaSeed); err != nil {
			return nil, err
		}
		k.seed = mldsaSeed
	}
	return k, nil
}

func newWalletKey(hybrid bool) (*walletKey, error) {
	entropy := make([]byte, walletseed.EntropyLen)
	if _, err := rand.Read(entropy); err != nil {
		return nil, err
	}
	return walletKeyFromEntropy(entropy, hybrid)
}

// parseWalletKey reads the secret stored in a key file: one type byte
// (1 classic, 2 hybrid) followed by the 32-byte wallet secret.
func parseWalletKey(raw []byte) (*walletKey, error) {
	if len(raw) != rawKeyLen {
		return nil, fmt.Errorf("key has a wrong length")
	}
	switch raw[0] {
	case typeClassic:
		return walletKeyFromEntropy(raw[1:], false)
	case typeHybrid:
		return walletKeyFromEntropy(raw[1:], true)
	}
	return nil, fmt.Errorf("key has an unknown type")
}

// raw returns the bytes stored (encrypted) in the key file.
func (k *walletKey) raw() []byte {
	t := typeClassic
	if k.seed != nil {
		t = typeHybrid
	}
	out := make([]byte, 0, rawKeyLen)
	out = append(out, t)
	out = append(out, k.entropy...)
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
