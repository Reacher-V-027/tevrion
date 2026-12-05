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
func TestOversizedTxRefused(t *testing.T) {
	c := NewChain(1794700800)

	stx := SignedTransaction{Signature: make([]byte, MaxTxBytes)}
	err := c.checkHeader(Block{Txs: []SignedTransaction{stx}})
	if err == nil || err.Error() != "transaction too large" {
		t.Fatalf("expected transaction too large, got %v", err)
	}
}

func TestBlockOverByteLimitRefused(t *testing.T) {
	c := NewChain(1794700800)

	one := SignedTransaction{Signature: make([]byte, MaxTxBytes-24)}
	count := MaxBlockBytes/MaxTxBytes + 1
	txs := make([]SignedTransaction, count)
	for i := range txs {
		txs[i] = one
	}
	err := c.checkHeader(Block{Txs: txs})
	if err == nil || err.Error() != "block too large" {
		t.Fatalf("expected block too large, got %v", err)
	}
}

func TestBlockAtByteLimitNotRefusedForSize(t *testing.T) {
	c := NewChain(1794700800)

	one := SignedTransaction{Signature: make([]byte, MaxTxBytes-24)}
	count := MaxBlockBytes / MaxTxBytes
	txs := make([]SignedTransaction, count)
	for i := range txs {
		txs[i] = one
	}
	err := c.checkHeader(Block{Txs: txs})
	if err != nil && (err.Error() == "block too large" || err.Error() == "transaction too large") {
		t.Fatalf("block exactly at the byte limit was refused for size: %v", err)
	}
}
