package chain

// Consensus size limits. Changing them after launch would split the network.
const (
	MaxTxBytes    = 8 * 1024
	MaxBlockBytes = 2 * 1024 * 1024
)

// SizeBytes is the canonical size of a signed transaction used by the
// size rules. It does not depend on how the transaction is stored.
func (stx SignedTransaction) SizeBytes() int {
	return len(stx.Tx.From) + len(stx.Tx.To) + 24 + len(stx.PubKey) + len(stx.Signature)
}
