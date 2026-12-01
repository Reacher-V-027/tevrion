package sig

import (
	"crypto/sha256"

	"github.com/decred/dcrd/dcrec/secp256k1/v4"
	"github.com/decred/dcrd/dcrec/secp256k1/v4/ecdsa"
)

// NewKey generates a new private key (secp256k1, same curve as Bitcoin).
func NewKey() (*secp256k1.PrivateKey, error) {
	return secp256k1.GeneratePrivateKey()
}

// PublicKeyBytes returns the compressed public key (33 bytes).
func PublicKeyBytes(priv *secp256k1.PrivateKey) []byte {
	return priv.PubKey().SerializeCompressed()
}

// Hash is double SHA-256, like Bitcoin.
func Hash(data []byte) []byte {
	h1 := sha256.Sum256(data)
	h2 := sha256.Sum256(h1[:])
	return h2[:]
}

// Sign signs data with the private key and returns a DER signature.
func Sign(priv *secp256k1.PrivateKey, data []byte) []byte {
	return ecdsa.Sign(priv, Hash(data)).Serialize()
}

// Verify checks a signature against a public key and data.
func Verify(pubBytes, data, sigBytes []byte) bool {
	pub, err := secp256k1.ParsePubKey(pubBytes)
	if err != nil {
		return false
	}
	s, err := ecdsa.ParseDERSignature(sigBytes)
	if err != nil {
		return false
	}
	return s.Verify(Hash(data), pub)
}
