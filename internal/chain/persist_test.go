package chain

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStoreAppendOnly(t *testing.T) {
	p := filepath.Join(t.TempDir(), "chain.jsonl")
	c := mineAs(t, testMiner, 3, 0)
	if err := c.Save(p); err != nil {
		t.Fatal(err)
	}
	st := NewStore(p, c)
	for i := 4; i <= 6; i++ {
		if _, err := c.AddMinedBlock(testMiner, nil, testGenesis+int64(i)*600); err != nil {
			t.Fatal(err)
		}
	}
	n, err := st.Sync(c)
	if err != nil || n != 3 {
		t.Fatalf("appended %d blocks, err %v", n, err)
	}
	if n, _ := st.Sync(c); n != 0 {
		t.Fatalf("nothing new, but wrote %d", n)
	}
	d, err := LoadChain(p, setup8)
	if err != nil {
		t.Fatal(err)
	}
	if d.Len() != 7 || d.Tip().Hash != c.Tip().Hash {
		t.Fatalf("reloaded chain differs: length %d", d.Len())
	}
}

func TestStoreRewritesAfterReorg(t *testing.T) {
	p := filepath.Join(t.TempDir(), "chain.jsonl")
	long := mineAs(t, testMiner, 6, 0)
	short := mineAs(t, testMiner1, 3, 1)
	if err := short.Save(p); err != nil {
		t.Fatal(err)
	}
	st := NewStore(p, short)
	ok, err := short.TryReorg(long.BlocksFrom(0), setup8)
	if err != nil || !ok {
		t.Fatalf("reorg failed: %v %v", ok, err)
	}
	if _, err := st.Sync(short); err != nil {
		t.Fatal(err)
	}
	d, err := LoadChain(p, setup8)
	if err != nil {
		t.Fatal(err)
	}
	if d.Tip().Hash != long.Tip().Hash {
		t.Fatal("file does not hold the new chain")
	}
}

func TestRepairTornTail(t *testing.T) {
	p := filepath.Join(t.TempDir(), "chain.jsonl")
	c := mineAs(t, testMiner, 2, 0)
	if err := c.Save(p); err != nil {
		t.Fatal(err)
	}
	if fixed, err := RepairTornTail(p); err != nil || fixed {
		t.Fatalf("an intact file must be left alone: %v %v", fixed, err)
	}
	f, err := os.OpenFile(p, os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	f.WriteString(`{"Height":3,"Ti`)
	f.Close()
	if _, err := LoadChain(p, setup8); err == nil {
		t.Fatal("a torn file must not load before the repair")
	}
	if fixed, err := RepairTornTail(p); err != nil || !fixed {
		t.Fatalf("repair failed: %v %v", fixed, err)
	}
	d, err := LoadChain(p, setup8)
	if err != nil || d.Len() != 3 {
		t.Fatalf("repaired file: length and error: %v", err)
	}
}
