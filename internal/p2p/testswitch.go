package p2p

// bookAllowLoopback is false in the real node and is never set by any flag
// or command. Only _test.go files set it, so local tests can use 127.0.0.1.
var bookAllowLoopback bool
