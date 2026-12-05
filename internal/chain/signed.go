package chain

import (
	"encoding/binary"
	"encoding/hex"

	"github.com/Reacher-V-027/tevrion/internal/sig"
	"github.com/decred/dcrd/dcrec/secp256k1/v4"
)

// AddressFromPubKey derives an address from a public key.
// Type 1 (33-byte ECDSA key): the first 20 bytes of its double SHA-256
// hash, in hex (40 characters).
// Type 2 (hybrid key, HybridPubKeyLen bytes): the full 32-byte double
// SHA-256 hash of a domain label followed by the key, in hex
// (64 characters).
func AddressFromPubKey(pub []byte) string {
	if len(pub) == HybridPubKeyLen {
		buf := append([]byte("tevrion-addr-v2|"), pub...)
		h := sig.Hash(buf)
		return hex.EncodeToString(h[:])
	}
	h := sig.Hash(pub)
	return hex.EncodeToString(h[:20])
}

// SigningBytes is the exact data that the sender signs.
// The sender address type is part of it.
func (tx Transaction) SigningBytes() []byte {
	buf := []byte("tevrion-tx-v2|" + ChainID + "|")
	buf = append(buf, byte('0'+AddressType(tx.From)), '|')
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

// SignTransaction signs a transaction with the sender's private key
// (type 1 address).
func SignTransaction(priv *secp256k1.PrivateKey, tx Transaction) SignedTransaction {
	return SignedTransaction{
		Tx:        tx,
		PubKey:    sig.PublicKeyBytes(priv),
		Signature: sig.Sign(priv, tx.SigningBytes()),
	}
}

// SignHybridTransaction signs with both keys (type 2 address).
func SignHybridTransaction(priv *secp256k1.PrivateKey, seed []byte, tx Transaction) (SignedTransaction, error) {
	pub, err := sig.HybridPublicKey(priv, seed)
	if err != nil {
		return SignedTransaction{}, err
	}
	s, err := sig.HybridSign(priv, seed, tx.SigningBytes())
	if err != nil {
		return SignedTransaction{}, err
	}
	return SignedTransaction{Tx: tx, PubKey: pub, Signature: s}, nil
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
