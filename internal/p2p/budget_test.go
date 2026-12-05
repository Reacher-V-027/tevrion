package p2p

import (
	"testing"

	"github.com/Reacher-V-027/tevrion/internal/chain"
)

func heavyBlock() chain.Block {
	txs := make([]chain.SignedTransaction, 100)
	for i := range txs {
		txs[i] = chain.SignedTransaction{Signature: make([]byte, chain.MaxTxBytes-24)}
	}
	return chain.Block{Txs: txs}
}

func TestTrimToBudgetCutsHeavyReply(t *testing.T) {
	blocks := make([]chain.Block, 20)
	for i := range blocks {
		blocks[i] = heavyBlock()
	}
	got := trimToBudget(blocks)
	if len(got) >= len(blocks) {
		t.Fatalf("heavy reply was not cut: %d blocks", len(got))
	}
	if len(got) < 1 {
		t.Fatal("reply must keep at least one block")
	}
}

func TestTrimToBudgetKeepsLightReply(t *testing.T) {
	blocks := make([]chain.Block, 50)
	got := trimToBudget(blocks)
	if len(got) != len(blocks) {
		t.Fatalf("light reply was cut: %d of %d", len(got), len(blocks))
	}
}
