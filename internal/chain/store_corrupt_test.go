package chain

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// savedGenesis saves a fresh chain and returns the file path.
func savedGenesis(t *testing.T) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "chain.dat")
	if err := NewChain(1000).Save(p); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestLoadRoundTrip(t *testing.T) {
	p := savedGenesis(t)
	c, err := LoadChain(p, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.blocks) != 1 {
		t.Fatalf("expected 1 block, got %d", len(c.blocks))
	}
}

func TestLoadMissingFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "nope.dat")
	if _, err := LoadChain(p, nil); err == nil {
		t.Fatal("a missing file must give an error")
	}
}

func TestLoadEmptyFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "empty.dat")
	if err := os.WriteFile(p, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadChain(p, nil); err == nil {
		t.Fatal("an empty file must give an error")
	}
}

func TestLoadGarbageFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "garbage.dat")
	if err := os.WriteFile(p, []byte("not json at all\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadChain(p, nil); err == nil {
		t.Fatal("garbage must give an error")
	}
}

func TestLoadTruncatedFile(t *testing.T) {
	p := savedGenesis(t)
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, data[:len(data)/2], 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadChain(p, nil); err == nil {
		t.Fatal("a truncated file must give an error")
	}
}

func TestLoadTamperedGenesis(t *testing.T) {
	p := savedGenesis(t)
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	var b Block
	if err := json.Unmarshal(data, &b); err != nil {
		t.Fatal(err)
	}
	b.Time = b.Time + 1
	out, err := json.Marshal(b)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, append(out, '\n'), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadChain(p, nil); err == nil {
		t.Fatal("a tampered genesis must give an error")
	}
}

func TestLoadForgedSecondBlock(t *testing.T) {
	p := savedGenesis(t)
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	fake, err := json.Marshal(Block{Height: 1})
	if err != nil {
		t.Fatal(err)
	}
	data = append(data, fake...)
	data = append(data, '\n')
	if err := os.WriteFile(p, data, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadChain(p, nil); err == nil {
		t.Fatal("a forged block in the file must give an error")
	}
}
