//go:build !tevtest

package p2p

// bookAllowLoopback is a constant false in the real node, so the compiler
// removes the loopback exception completely.
const bookAllowLoopback = false
