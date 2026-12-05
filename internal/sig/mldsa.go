package sig

import "crypto/mldsa"

// mldsaContext separates Tevrion signatures from any other use of ML-DSA.
const mldsaContext = "tevrion-mldsa-v1"

// NewMLDSASeed creates a new ML-DSA-65 private key and returns its
// 32-byte seed. The seed is the private key material: keep it secret.
func NewMLDSASeed() ([]byte, error) {
	sk, err := mldsa.GenerateKey(mldsa.MLDSA65())
	if err != nil {
		return nil, err
	}
	return sk.Bytes(), nil
}

func mldsaKey(seed []byte) (*mldsa.PrivateKey, error) {
	return mldsa.NewPrivateKey(mldsa.MLDSA65(), seed)
}

// MLDSAPublicKey returns the encoded public key for a seed.
func MLDSAPublicKey(seed []byte) ([]byte, error) {
	sk, err := mldsaKey(seed)
	if err != nil {
		return nil, err
	}
	return sk.PublicKey().Bytes(), nil
}

// MLDSASign signs data with the key made from seed (deterministic).
func MLDSASign(seed, data []byte) ([]byte, error) {
	sk, err := mldsaKey(seed)
	if err != nil {
		return nil, err
	}
	return sk.SignDeterministic(data, &mldsa.Options{Context: mldsaContext})
}

// MLDSAVerify reports whether sigBytes is a valid signature of data.
// Malformed keys or signatures simply return false.
func MLDSAVerify(pubBytes, data, sigBytes []byte) bool {
	pk, err := mldsa.NewPublicKey(mldsa.MLDSA65(), pubBytes)
	if err != nil {
		return false
	}
	return mldsa.Verify(pk, data, sigBytes, &mldsa.Options{Context: mldsaContext}) == nil
}
