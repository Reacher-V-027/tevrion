package p2p

import (
	"sort"

	"github.com/Reacher-V-027/tevrion/internal/chain"
)

type poolItem struct {
	key string
	stx chain.SignedTransaction
}

func (s *SyncNode) forget(items []poolItem) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, it := range items {
		delete(s.pool, it.key)
	}
}

// orderByFee orders pool transactions for a block: the highest fee
// first, but every sender's transactions stay in nonce order (a
// transaction cannot be applied before the ones it depends on).
// Ties are broken by sender address, so the result is deterministic.
func orderByFee(items []poolItem) []poolItem {
	bySender := make(map[string][]poolItem)
	for _, it := range items {
		from := it.stx.Tx.From
		bySender[from] = append(bySender[from], it)
	}
	senders := make([]string, 0, len(bySender))
	for from, list := range bySender {
		l := list
		sort.Slice(l, func(i, j int) bool {
			return l[i].stx.Tx.Nonce < l[j].stx.Tx.Nonce
		})
		senders = append(senders, from)
	}
	sort.Strings(senders)

	next := make(map[string]int, len(senders))
	out := make([]poolItem, 0, len(items))
	for len(out) < len(items) {
		best := ""
		found := false
		for _, from := range senders {
			i := next[from]
			if i >= len(bySender[from]) {
				continue
			}
			if !found || bySender[from][i].stx.Tx.Fee > bySender[best][next[best]].stx.Tx.Fee {
				best = from
				found = true
			}
		}
		out = append(out, bySender[best][next[best]])
		next[best]++
	}
	return out
}

// MineBlock mines a block from the waiting transactions (highest
// fee first, each sender in nonce order), pays the reward to miner,
// removes the mined transactions from the pool and broadcasts the
// block to peers. Invalid transactions are dropped from the pool.
// The proof of work runs outside the chain lock and is abandoned
// if a new block arrives.
func (s *SyncNode) MineBlock(miner string, t int64) (chain.Block, error) {
	s.mu.Lock()
	items := make([]poolItem, 0, len(s.pool))
	for k, v := range s.pool {
		items = append(items, poolItem{k, v})
	}
	s.mu.Unlock()

	items = orderByFee(items)
	txs := make([]chain.SignedTransaction, len(items))
	for i, it := range items {
		txs[i] = it.stx
	}

	blk, included, rejected, err := s.chain.PrepareBlock(miner, txs, t)
	if err != nil {
		return chain.Block{}, err
	}
	pick := func(idx []int) []poolItem {
		out := make([]poolItem, 0, len(idx))
		for _, i := range idx {
			out = append(out, items[i])
		}
		return out
	}
	s.forget(pick(rejected))

	start := s.chain.Tip().Hash
	mined, err := s.chain.MineCandidate(blk, func() bool {
		return s.chain.Tip().Hash != start
	})
	if err != nil {
		return chain.Block{}, err
	}
	s.forget(pick(included))
	s.Broadcast(mined)
	return mined, nil
}
