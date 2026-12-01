package p2p

import (
	"fmt"
	"testing"

	"github.com/Reacher-V-027/tevrion/internal/chain"
)

func feeItem(from string, nonce uint64, fee int64) poolItem {
	return poolItem{
		key: fmt.Sprintf("%s-%d", from, nonce),
		stx: chain.SignedTransaction{
			Tx: chain.Transaction{From: from, Nonce: nonce, Fee: fee},
		},
	}
}

func keysOf(items []poolItem) []string {
	out := make([]string, len(items))
	for i, it := range items {
		out[i] = it.key
	}
	return out
}

func TestOrderByFeeHighestFirstKeepsNonceOrder(t *testing.T) {
	items := []poolItem{
		feeItem("a", 2, 100),
		feeItem("a", 1, 5),
		feeItem("b", 1, 50),
		feeItem("c", 1, 60),
	}
	got := keysOf(orderByFee(items))
	want := []string{"c-1", "b-1", "a-1", "a-2"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("order %v, want %v", got, want)
		}
	}
}

func TestOrderByFeeTieIsDeterministic(t *testing.T) {
	items := []poolItem{
		feeItem("b", 1, 10),
		feeItem("a", 1, 10),
	}
	got := keysOf(orderByFee(items))
	if got[0] != "a-1" || got[1] != "b-1" {
		t.Fatalf("order %v, want [a-1 b-1]", got)
	}
}
