package p2p

import (
	"encoding/json"
	"net"
)

// serveAccount answers a get_account request with the balance and
// the last used nonce of an address.
func (s *SyncNode) serveAccount(conn net.Conn, req Request) {
	resp := Response{Type: "account"}
	if acc, err := s.chain.Ledger().GetAccount(req.Addr); err == nil {
		resp.Balance = acc.Balance
		resp.Nonce = acc.Nonce
	}
	json.NewEncoder(conn).Encode(resp)
}
