package chain

import (
	"encoding/hex"
	"testing"
)

func merkleTestTx(n byte) SignedTransaction {
	return SignedTransaction{PubKey: []byte{1}, Signature: []byte{n}}
}

func TestMerkleOddCountNotDuplicated(t *testing.T) {
	a, b, c := merkleTestTx(1), merkleTestTx(2), merkleTestTx(3)
	three := MerkleRoot([]SignedTransaction{a, b, c})
	four := MerkleRoot([]SignedTransaction{a, b, c, c})
	if three == four {
		t.Fatal("odd list and list with duplicated last item must differ")
	}
}

func TestMerkleOrderAndContentMatter(t *testing.T) {
	a, b := merkleTestTx(1), merkleTestTx(2)
	ab := MerkleRoot([]SignedTransaction{a, b})
	ba := MerkleRoot([]SignedTransaction{b, a})
	if ab == ba {
		t.Fatal("order must change the root")
	}
	if ab != MerkleRoot([]SignedTransaction{a, b}) {
		t.Fatal("root must be deterministic")
	}
	if ab == MerkleRoot([]SignedTransaction{a, merkleTestTx(9)}) {
		t.Fatal("changing a transaction must change the root")
	}
}

func TestMerkleLeafIsLabelled(t *testing.T) {
	a := merkleTestTx(1)
	single := MerkleRoot([]SignedTransaction{a})
	if single == hex.EncodeToString(txHash(a)) {
		t.Fatal("a single-leaf root must not equal the bare transaction hash")
	}
}

func TestMerkleEmptyIsStable(t *testing.T) {
	if MerkleRoot(nil) != MerkleRoot([]SignedTransaction{}) {
		t.Fatal("empty roots must match")
	}
	if MerkleRoot(nil) == MerkleRoot([]SignedTransaction{merkleTestTx(1)}) {
		t.Fatal("empty root must differ from a non-empty one")
	}
}
