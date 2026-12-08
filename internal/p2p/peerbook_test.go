package p2p

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBookNormalize(t *testing.T) {
	good := map[string]string{
		"8.8.8.8:9333":           "8.8.8.8:9333",
		"[2606:4700::1111]:9333": "[2606:4700::1111]:9333",
		"[::ffff:8.8.8.8]:9333":  "8.8.8.8:9333",
	}
	for in, want := range good {
		got, ok := bookNormalize(in)
		if !ok || got != want {
			t.Fatalf("%s: got %q %v, want %q", in, got, ok, want)
		}
	}
	bad := []string{
		"127.0.0.1:9333", "10.0.0.1:9333", "192.168.1.5:9333",
		"172.16.0.1:9333", "100.64.0.1:9333", "0.0.0.0:9333",
		"255.255.255.255:9333", "example.com:9333", "8.8.8.8:0",
		"8.8.8.8", "8.8.8.8:99999", "[::1]:9333", "[fe80::1]:9333",
		"[2001:db8::1]:9333", "[::ffff:127.0.0.1]:9333", "",
	}
	for _, in := range bad {
		if _, ok := bookNormalize(in); ok {
			t.Fatalf("%q should be refused", in)
		}
	}
}

func TestBookGroupQuota(t *testing.T) {
	b := NewPeerBook("")
	added := 0
	for i := 1; i <= 10; i++ {
		if b.AddNew(fmt.Sprintf("8.8.8.%d:9333", i), "src") {
			added++
		}
	}
	if added != bookMaxFreshGroup {
		t.Fatalf("group quota: added %d, want %d", added, bookMaxFreshGroup)
	}
}

func TestBookSourceQuota(t *testing.T) {
	b := NewPeerBook("")
	added := 0
	for i := 0; i < 100; i++ {
		if b.AddNew(fmt.Sprintf("20.%d.0.1:9333", i), "s1") {
			added++
		}
	}
	if added != bookMaxSource {
		t.Fatalf("source quota: added %d, want %d", added, bookMaxSource)
	}
	if !b.AddNew("21.0.0.1:9333", "s2") {
		t.Fatal("another source must still be able to add")
	}
}

func TestBookTriedNeverPushedOut(t *testing.T) {
	b := NewPeerBook("")
	first := "30.0.0.1:9333"
	for i := 0; i < 16; i++ {
		for j := 0; j < 16; j++ {
			if !b.MarkGood(fmt.Sprintf("30.%d.%d.1:9333", i, j), 100) {
				t.Fatalf("could not fill tried at %d %d", i, j)
			}
		}
	}
	if b.MarkGood("31.0.0.1:9333", 200) {
		t.Fatal("a new address must not enter a full tried table")
	}
	tr, _ := b.Counts()
	if tr != bookMaxTried || !b.Has(first) {
		t.Fatalf("tried changed: %d", tr)
	}
}

func TestBookMarkGoodMovesAndGroupLimit(t *testing.T) {
	b := NewPeerBook("")
	for i := 1; i <= 3; i++ {
		b.AddNew(fmt.Sprintf("40.0.0.%d:9333", i), "src")
	}
	ok := 0
	for i := 1; i <= 3; i++ {
		if b.MarkGood(fmt.Sprintf("40.0.0.%d:9333", i), 10) {
			ok++
		}
	}
	tr, fr := b.Counts()
	if ok != bookMaxTriedGroup || tr != bookMaxTriedGroup || fr != 3-bookMaxTriedGroup {
		t.Fatalf("ok=%d tried=%d fresh=%d", ok, tr, fr)
	}
}

func TestBookFailures(t *testing.T) {
	b := NewPeerBook("")
	b.AddNew("50.0.0.1:9333", "src")
	for i := 0; i < bookMaxFreshFails; i++ {
		b.MarkFailed("50.0.0.1:9333", 5)
	}
	if b.Has("50.0.0.1:9333") {
		t.Fatal("fresh address must be dropped after repeated failures")
	}
	b.MarkGood("51.0.0.1:9333", 1000)
	for i := 0; i < 100; i++ {
		b.MarkFailed("51.0.0.1:9333", 1001)
	}
	if !b.Has("51.0.0.1:9333") {
		t.Fatal("good old address must survive a short outage")
	}
	b.MarkFailed("51.0.0.1:9333", 1000+bookTriedGrace+1)
	if b.Has("51.0.0.1:9333") {
		t.Fatal("address dead for a long time must be dropped")
	}
}

func TestBookShareOnlyTried(t *testing.T) {
	b := NewPeerBook("")
	b.AddNew("60.0.0.1:9333", "src")
	b.MarkGood("61.0.0.1:9333", 1)
	list := b.Share()
	if len(list) != 1 || list[0] != "61.0.0.1:9333" {
		t.Fatalf("share returned %v", list)
	}
}

func TestBookPick(t *testing.T) {
	b := NewPeerBook("")
	for i := 0; i < 3; i++ {
		b.MarkGood(fmt.Sprintf("70.%d.0.1:9333", i), 1)
		b.AddNew(fmt.Sprintf("71.%d.0.1:9333", i), "src")
	}
	got := b.Pick(4, 1000)
	if len(got) != 4 {
		t.Fatalf("pick returned %d", len(got))
	}
	seen := map[string]bool{}
	for _, a := range got {
		if seen[a] {
			t.Fatal("duplicate in pick")
		}
		seen[a] = true
	}
	more := b.Pick(10, 1000)
	if len(more) != 2 {
		t.Fatalf("second pick returned %d, want 2", len(more))
	}
	if again := b.Pick(10, 1001); len(again) != 0 {
		t.Fatal("addresses tried a moment ago must be skipped")
	}
}

func TestBookSaveLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "peers.json")
	b := NewPeerBook(path)
	b.MarkGood("80.0.0.1:9333", 5)
	b.AddNew("81.0.0.1:9333", "src")
	if err := b.Save(); err != nil {
		t.Fatal(err)
	}
	c := NewPeerBook(path)
	if err := c.Load(); err != nil {
		t.Fatal(err)
	}
	tr, fr := c.Counts()
	if tr != 1 || fr != 1 || !c.Has("80.0.0.1:9333") || !c.Has("81.0.0.1:9333") {
		t.Fatalf("loaded tried=%d fresh=%d", tr, fr)
	}
}

func TestBookLoadEdgeCases(t *testing.T) {
	dir := t.TempDir()
	if err := NewPeerBook(filepath.Join(dir, "none.json")).Load(); err != nil {
		t.Fatalf("missing file must not be an error: %v", err)
	}
	bad := filepath.Join(dir, "bad.json")
	os.WriteFile(bad, []byte("not json"), 0o600)
	if err := NewPeerBook(bad).Load(); err == nil {
		t.Fatal("corrupt file must return an error")
	}
	inj := filepath.Join(dir, "inj.json")
	os.WriteFile(inj, []byte(`{"tried":[{"addr":"127.0.0.1:9333"},{"addr":"10.1.1.1:9333"}],"new":[{"addr":"90.0.0.1:9333"}]}`), 0o600)
	c := NewPeerBook(inj)
	if err := c.Load(); err != nil {
		t.Fatal(err)
	}
	tr, fr := c.Counts()
	if tr != 0 || fr != 1 {
		t.Fatalf("private addresses must be dropped: tried=%d fresh=%d", tr, fr)
	}
}
func TestBookPickDistinctGroups(t *testing.T) {
	b := NewPeerBook("")
	b.MarkGood("40.0.0.1:9333", 1)
	b.MarkGood("40.0.0.2:9333", 1)
	b.AddNew("41.0.0.1:9333", "src")
	b.AddNew("41.0.0.2:9333", "src")
	got := b.Pick(10, 1000)
	if len(got) != 2 {
		t.Fatalf("pick returned %d, want 2 (one per group): %v", len(got), got)
	}
	if bookGroupOf(got[0]) == bookGroupOf(got[1]) {
		t.Fatal("two addresses of one group in one round")
	}
}
