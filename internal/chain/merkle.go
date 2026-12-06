package chain

import (
	"encoding/hex"

	"github.com/Reacher-V-027/tevrion/internal/sig"
)

const (
	merkleLeafLabel  = "tevrion-merkle-leaf-v1|"
	merkleNodeLabel  = "tevrion-merkle-node-v1|"
	merkleEmptyLabel = "tevrion-merkle-empty-v1"
)

// merkleLeaf hashes one transaction as a leaf, with its own label.
func merkleLeaf(stx SignedTransaction) []byte {
	data := append([]byte(merkleLeafLabel), txHash(stx)...)
	return sig.Hash(data)
}

// merkleNode hashes two children as an inner node, with a different label.
func merkleNode(left, right []byte) []byte {
	data := make([]byte, 0, len(merkleNodeLabel)+len(left)+len(right))
	data = append(data, merkleNodeLabel...)
	data = append(data, left...)
	data = append(data, right...)
	return sig.Hash(data)
}

// MerkleRoot summarizes all transactions of a block in one hash.
// Leaves and inner nodes use different labels, and an odd last
// element is carried up unchanged (never duplicated).
func MerkleRoot(txs []SignedTransaction) string {
	if len(txs) == 0 {
		return hex.EncodeToString(sig.Hash([]byte(merkleEmptyLabel)))
	}
	level := make([][]byte, len(txs))
	for i, tx := range txs {
		level[i] = merkleLeaf(tx)
	}
	for len(level) > 1 {
		next := make([][]byte, 0, (len(level)+1)/2)
		for i := 0; i+1 < len(level); i += 2 {
			next = append(next, merkleNode(level[i], level[i+1]))
		}
		if len(level)%2 == 1 {
			next = append(next, level[len(level)-1])
		}
		level = next
	}
	return hex.EncodeToString(level[0])
}
