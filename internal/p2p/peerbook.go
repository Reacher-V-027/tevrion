package p2p

import (
	"encoding/json"
	"errors"
	"math/rand/v2"
	"net/netip"
	"os"
	"sort"
	"sync"
)

// PeerBook is the address book of the node. It has two tables:
// "tried" holds addresses we connected to ourselves, "fresh" holds
// addresses we only heard about. Rules that protect against eclipse
// attacks: a tried address is never pushed out by a new one, every
// source and every network group has a small quota, and only
// public IP addresses are accepted.
const (
	bookMaxTried      = 256
	bookMaxFresh      = 1024
	bookMaxTriedGroup = 2
	bookMaxFreshGroup = 4
	bookMaxSource     = 32
	bookMaxFreshFails = 3
	bookMaxTriedFails = 30
	bookTriedGrace    = 14 * 24 * 3600
	bookRetryGap      = 30
	bookMaxShare      = 20
)

var bookV6Global = netip.MustParsePrefix("2000::/3")

var bookV6Doc = netip.MustParsePrefix("2001:db8::/32")

var bookV4Private = bookPrefixes(
	"0.0.0.0/8", "10.0.0.0/8", "100.64.0.0/10", "127.0.0.0/8",
	"169.254.0.0/16", "172.16.0.0/12", "192.0.0.0/24", "192.0.2.0/24",
	"192.168.0.0/16", "198.18.0.0/15", "198.51.100.0/24",
	"203.0.113.0/24", "224.0.0.0/4", "240.0.0.0/4",
)

func bookPrefixes(list ...string) []netip.Prefix {
	out := make([]netip.Prefix, 0, len(list))
	for _, s := range list {
		out = append(out, netip.MustParsePrefix(s))
	}
	return out
}

// bookPublic reports whether ip is a normal public internet address.
func bookPublic(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsValid() || ip.Zone() != "" {
		return false
	}
	if ip.Is6() {
		return bookV6Global.Contains(ip) && !bookV6Doc.Contains(ip)
	}
	for _, p := range bookV4Private {
		if p.Contains(ip) {
			return false
		}
	}
	return true
}

// bookNormalize accepts only "public-IP:port" and returns its canonical form.
func bookNormalize(addr string) (string, bool) {
	ap, err := netip.ParseAddrPort(addr)
	if err != nil || ap.Port() == 0 {
		return "", false
	}
	ip := ap.Addr().Unmap()
	if !bookPublic(ip) {
		return "", false
	}
	return netip.AddrPortFrom(ip, ap.Port()).String(), true
}

// bookGroup returns the /24 (IPv4) or /48 (IPv6) network of an address.
func bookGroup(ip netip.Addr) string {
	ip = ip.Unmap()
	bits := 48
	if ip.Is4() {
		bits = 24
	}
	p, err := ip.Prefix(bits)
	if err != nil {
		return ""
	}
	return p.String()
}

func bookGroupOf(addr string) string {
	ap, err := netip.ParseAddrPort(addr)
	if err != nil {
		return ""
	}
	return bookGroup(ap.Addr())
}

// bookSourceOf names the source of an announcement by the sender's network group.
func bookSourceOf(host string) string {
	ip, err := netip.ParseAddr(host)
	if err != nil {
		return "named"
	}
	return bookGroup(ip)
}

type bookEntry struct {
	Addr    string `json:"addr"`
	Source  string `json:"source"`
	LastOK  int64  `json:"last_ok"`
	LastTry int64  `json:"last_try"`
	Fails   int    `json:"fails"`
}

type bookFile struct {
	Tried []bookEntry `json:"tried"`
	Fresh []bookEntry `json:"new"`
}

type PeerBook struct {
	mu    sync.Mutex
	path  string
	tried map[string]*bookEntry
	fresh map[string]*bookEntry
}

func NewPeerBook(path string) *PeerBook {
	return &PeerBook{
		path:  path,
		tried: map[string]*bookEntry{},
		fresh: map[string]*bookEntry{},
	}
}

func (b *PeerBook) countGroup(m map[string]*bookEntry, group string) int {
	n := 0
	for a := range m {
		if bookGroupOf(a) == group {
			n++
		}
	}
	return n
}

func (b *PeerBook) countSource(source string) int {
	n := 0
	for _, e := range b.fresh {
		if e.Source == source {
			n++
		}
	}
	return n
}

// Counts returns the number of tried and fresh addresses.
func (b *PeerBook) Counts() (tried, fresh int) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.tried), len(b.fresh)
}

// Has reports whether the address is already known.
func (b *PeerBook) Has(addr string) bool {
	a, ok := bookNormalize(addr)
	if !ok {
		return false
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.tried[a] != nil || b.fresh[a] != nil
}

// AddNew stores an address we only heard about. It never removes an
// existing good address, and it respects the quotas.
func (b *PeerBook) AddNew(addr, source string) bool {
	a, ok := bookNormalize(addr)
	if !ok {
		return false
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.tried[a] != nil || b.fresh[a] != nil {
		return false
	}
	if len(b.fresh) >= bookMaxFresh {
		return false
	}
	if b.countGroup(b.fresh, bookGroupOf(a)) >= bookMaxFreshGroup {
		return false
	}
	if b.countSource(source) >= bookMaxSource {
		return false
	}
	b.fresh[a] = &bookEntry{Addr: a, Source: source}
	return true
}

// MarkGood records a successful connection and moves the address to
// the tried table when there is room and the group quota allows it.
func (b *PeerBook) MarkGood(addr string, now int64) bool {
	a, ok := bookNormalize(addr)
	if !ok {
		return false
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if e := b.tried[a]; e != nil {
		e.LastOK, e.LastTry, e.Fails = now, now, 0
		return true
	}
	if len(b.tried) >= bookMaxTried {
		return false
	}
	if b.countGroup(b.tried, bookGroupOf(a)) >= bookMaxTriedGroup {
		return false
	}
	e := b.fresh[a]
	if e == nil {
		e = &bookEntry{Addr: a, Source: "self"}
	} else {
		delete(b.fresh, a)
	}
	e.LastOK, e.LastTry, e.Fails = now, now, 0
	b.tried[a] = e
	return true
}

// MarkFailed records a failed connection. Fresh addresses are dropped
// quickly; a tried address is dropped only after many failures over a
// long time.
func (b *PeerBook) MarkFailed(addr string, now int64) {
	a, ok := bookNormalize(addr)
	if !ok {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if e := b.fresh[a]; e != nil {
		e.Fails++
		e.LastTry = now
		if e.Fails >= bookMaxFreshFails {
			delete(b.fresh, a)
		}
		return
	}
	if e := b.tried[a]; e != nil {
		e.Fails++
		e.LastTry = now
		if e.Fails >= bookMaxTriedFails && now-e.LastOK > bookTriedGrace {
			delete(b.tried, a)
		}
	}
}

// Pick chooses up to n random addresses to connect to, alternating
// between tried and fresh ones. It skips addresses tried a moment ago
// and never returns two addresses of the same network group.
func (b *PeerBook) Pick(n int, now int64) []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	var t, f []*bookEntry
	for _, e := range b.tried {
		if now-e.LastTry >= bookRetryGap {
			t = append(t, e)
		}
	}
	for _, e := range b.fresh {
		if now-e.LastTry >= bookRetryGap {
			f = append(f, e)
		}
	}
	rand.Shuffle(len(t), func(i, j int) { t[i], t[j] = t[j], t[i] })
	rand.Shuffle(len(f), func(i, j int) { f[i], f[j] = f[j], f[i] })
	used := map[string]bool{}
	take := func(l *[]*bookEntry) *bookEntry {
		for len(*l) > 0 {
			e := (*l)[0]
			*l = (*l)[1:]
			g := bookGroupOf(e.Addr)
			if used[g] {
				continue
			}
			used[g] = true
			return e
		}
		return nil
	}
	out := make([]string, 0, n)
	for i := 0; len(out) < n; i++ {
		first, second := &t, &f
		if i%2 == 1 {
			first, second = &f, &t
		}
		e := take(first)
		if e == nil {
			e = take(second)
		}
		if e == nil {
			break
		}
		e.LastTry = now
		out = append(out, e.Addr)
	}
	return out
}
	for _, e := range b.fresh {
		if now-e.LastTry >= bookRetryGap {
			f = append(f, e)
		}
	}
	rand.Shuffle(len(t), func(i, j int) { t[i], t[j] = t[j], t[i] })
	rand.Shuffle(len(f), func(i, j int) { f[i], f[j] = f[j], f[i] })
	out := make([]string, 0, n)
	for i := 0; len(out) < n && (len(t) > 0 || len(f) > 0); i++ {
		var e *bookEntry
		if (i%2 == 0 && len(t) > 0) || len(f) == 0 {
			e, t = t[0], t[1:]
		} else {
			e, f = f[0], f[1:]
		}
		e.LastTry = now
		out = append(out, e.Addr)
	}
	return out
}

// Share returns random addresses we connected to ourselves. We never
// pass on addresses we only heard about.
func (b *PeerBook) Share() []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	list := make([]string, 0, len(b.tried))
	for a, e := range b.tried {
		if e.Fails == 0 {
			list = append(list, a)
		}
	}
	rand.Shuffle(len(list), func(i, j int) { list[i], list[j] = list[j], list[i] })
	if len(list) > bookMaxShare {
		list = list[:bookMaxShare]
	}
	return list
}

// Save writes the book to its file (temporary file, then rename).
func (b *PeerBook) Save() error {
	if b.path == "" {
		return nil
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	var f bookFile
	for _, e := range b.tried {
		f.Tried = append(f.Tried, *e)
	}
	for _, e := range b.fresh {
		f.Fresh = append(f.Fresh, *e)
	}
	sort.Slice(f.Tried, func(i, j int) bool { return f.Tried[i].Addr < f.Tried[j].Addr })
	sort.Slice(f.Fresh, func(i, j int) bool { return f.Fresh[i].Addr < f.Fresh[j].Addr })
	data, err := json.MarshalIndent(f, "", " ")
	if err != nil {
		return err
	}
	tmp := b.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, b.path)
}

// Load reads the book from its file. A missing file is not an error.
// Every address is checked again; bad or surplus entries are skipped.
func (b *PeerBook) Load() error {
	if b.path == "" {
		return nil
	}
	data, err := os.ReadFile(b.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var f bookFile
	if err := json.Unmarshal(data, &f); err != nil {
		return err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.loadInto(b.tried, f.Tried, bookMaxTried, bookMaxTriedGroup)
	b.loadInto(b.fresh, f.Fresh, bookMaxFresh, bookMaxFreshGroup)
	return nil
}

func (b *PeerBook) loadInto(m map[string]*bookEntry, list []bookEntry, maxN, maxGroup int) {
	for _, e := range list {
		a, ok := bookNormalize(e.Addr)
		if !ok || b.tried[a] != nil || b.fresh[a] != nil {
			continue
		}
		if len(m) >= maxN || b.countGroup(m, bookGroupOf(a)) >= maxGroup {
			continue
		}
		cp := e
		cp.Addr = a
		m[a] = &cp
	}
}
