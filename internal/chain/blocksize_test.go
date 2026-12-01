package chain

import "testing"

func TestBlockTooManyTxsRefused(t *testing.T) {
	c := NewChain(1794700800)

	big := Block{Txs: make([]SignedTransaction, MaxBlockTxs+1)}
	err := c.checkHeader(big)
	if err == nil {
		t.Fatal("block over the transaction limit was accepted")
	}
	if err.Error() != "block has too many transactions" {
		t.Fatalf("wrong error: %v", err)
	}
}

func TestBlockAtLimitNotRefusedForSize(t *testing.T) {
	c := NewChain(1794700800)

	full := Block{Txs: make([]SignedTransaction, MaxBlockTxs)}
	err := c.checkHeader(full)
	if err != nil && err.Error() == "block has too many transactions" {
		t.Fatal("block exactly at the limit was refused for size")
	}
}
