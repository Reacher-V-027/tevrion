package chain

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestStoreSaveLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "chain.dat")

	c := NewChain(1000)
	if err := c.SetDifficulty(8); err != nil {
		t.Fatal(err)
	}
	if err := c.ledger.CreateAccount(testAlice); err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= MaturityDepth+3; i++ {
		if _, err := c.AddMinedBlock(testAlice, nil, int64(1000+i)); err != nil {
			t.Fatal(err)
		}
	}
	if err := c.Save(path); err != nil {
		t.Fatal(err)
	}

	d, err := LoadChain(path, setup8)
	if err != nil {
		t.Fatal(err)
	}
	if d.Len() != c.Len() {
		t.Fatalf("length differs: %d vs %d", d.Len(), c.Len())
	}
	if d.Tip().Hash != c.Tip().Hash {
		t.Fatal("tip hash differs")
	}
	a1, _ := c.ledger.GetAccount(testAlice)
	a2, err := d.ledger.GetAccount(testAlice)
	if err != nil {
		t.Fatal(err)
	}
	if a1.Balance != a2.Balance {
		t.Fatalf("balance differs: %d vs %d", a1.Balance, a2.Balance)
	}
	if err := d.Verify(); err != nil {
		t.Fatal(err)
	}

	// tampering with the file must be detected
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	bad := bytes.Replace(data, []byte(`"Miner":"`+testAlice+`"`), []byte(`"Miner":"`+testBob+`"`), 1)
	if bytes.Equal(bad, data) {
		t.Fatal("tamper step changed nothing")
	}
	if err := os.WriteFile(path, bad, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadChain(path, setup8); err == nil {
		t.Fatal("tampered file was accepted")
	}
}
