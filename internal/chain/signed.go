package chain

import (
	"encoding/binary"
	"encoding/hex"

	"github.com/Reacher-V-027/tevrion/internal/sig"
	"github.com/decred/dcrd/dcrec/secp256k1/v4"
)

// AddressFromPubKey derives an address from a public key:
// the first 20 bytes of its double SHA-256 hash, in hex.
func AddressFromPubKey(pub []byte) string {
	h := sig.Hash(pub)
	return hex.EncodeToString(h[:20])
}

// SigningBytes is the exact data that the sender signs.
func (tx Transaction) SigningBytes() []byte {
	buf := []byte("tevrion-tx-v1|" + ChainID + "|")
	buf = append(buf, tx.From...)
	buf = append(buf, '|')
	buf = append(buf, tx.To...)
	buf = append(buf, '|')

	var n [24]byte
	binary.BigEndian.PutUint64(n[:8], uint64(tx.Amount))
	binary.BigEndian.PutUint64(n[8:16], tx.Nonce)
	binary.BigEndian.PutUint64(n[16:], uint64(tx.Fee))
	return append(buf, n[:]...)
}

// SignedTransaction is a transaction with the sender's public key and signature.
type SignedTransaction struct {
	Tx        Transaction
	PubKey    []byte
	Signature []byte
}

// SignTransaction signs a transaction with the sender's private key.
func SignTransaction(priv *secp256k1.PrivateKey, tx Transaction) SignedTransaction {
	return SignedTransaction{
		Tx:        tx,
		PubKey:    sig.PublicKeyBytes(priv),
		Signature: sig.Sign(priv, tx.SigningBytes()),
	}
}

// TransferSigned executes a transfer only if the signature is valid
// and the public key belongs to the sender address.
func (l *Ledger) TransferSigned(stx SignedTransaction) error {
	if err := stx.CheckSignature(); err != nil {
		return err
	}
	return l.Transfer(stx.Tx)
}

const ChainID = "tevrion-testnet-1"
