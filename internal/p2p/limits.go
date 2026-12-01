package p2p

import "net"

// maxConns is the number of incoming connections served at the same time.
const maxConns = 64

var connSlots = make(chan struct{}, maxConns)

// limited serves a connection only if a slot is free; otherwise it
// closes the connection immediately.
func (s *SyncNode) limited(conn net.Conn) {
	select {
	case connSlots <- struct{}{}:
		defer func() { <-connSlots }()
		s.handle(conn)
	default:
		conn.Close()
	}
}
