package sig

import "github.com/decred/dcrd/dcrec/secp256k1/v4"

// Sizes of the hybrid (type 2) key material.
const (
	ECPubKeyLen     = 33
	MLDSAPubKeyLen  = 1952
	MLDSASigLen     = 3309
	HybridPubKeyLen = ECPubKeyLen + MLDSAPubKeyLen
)

// HybridPublicKey returns the ECDSA public key followed by the ML-DSA one.
func HybridPublicKey(priv *secp256k1.PrivateKey, seed []byte) ([]byte, error) {
	mpub, err := MLDSAPublicKey(seed)
	if err != nil {
		return nil, err
	}
	out := append([]byte(nil), PublicKeyBytes(priv)...)
	return append(out, mpub...), nil
}

// HybridSign returns the ECDSA signature followed by the ML-DSA signature.
func HybridSign(priv *secp256k1.PrivateKey, seed, data []byte) ([]byte, error) {
	m, err := MLDSASign(seed, data)
	if err != nil {
		return nil, err
	}
	out := append([]byte(nil), Sign(priv, data)...)
	return append(out, m...), nil
}

// HybridVerify accepts only if BOTH signatures are valid.
func HybridVerify(pubBytes, data, sigBytes []byte) bool {
	if len(pubBytes) != HybridPubKeyLen {
		return false
	}
	if len(sigBytes) <= MLDSASigLen {
		return false
	}
	cut := len(sigBytes) - MLDSASigLen
	okEC := Verify(pubBytes[:ECPubKeyLen], data, sigBytes[:cut])
	okML := MLDSAVerify(pubBytes[ECPubKeyLen:], data, sigBytes[cut:])
	return okEC && okML
}
