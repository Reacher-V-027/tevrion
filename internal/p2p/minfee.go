package p2p

// MinRelayFee is the lowest fee (in units of 1e-8) that this node accepts
// into its pool and relays to peers. It is a relay rule, not a consensus
// rule: a block may still contain lower fees.
const MinRelayFee int64 = 1000
