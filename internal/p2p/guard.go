package p2p

import (
	"encoding/json"
	"io"
	"net"
	"time"
)

// bans is the shared list of misbehaving addresses.
var bans = newBanList()

// handle serves one incoming connection and punishes bad behavior.
func (s *SyncNode) handle(conn net.Conn) {
	defer conn.Close()
	host := hostOf(conn)
	if bans.isBanned(host) {
		return
	}
	conn.SetDeadline(time.Now().Add(ioTimeout))
	var req Request
	if err := json.NewDecoder(io.LimitReader(conn, maxMsgBytes)).Decode(&req); err != nil {
		bans.punish(host, penaltyBadMessage)
		return
	}
	switch req.Type {
	case "get_blocks":
		if req.From < 0 {
			bans.punish(host, penaltyBadMessage)
			return
		}
		blocks := s.chain.BlocksFrom(req.From)
		if len(blocks) > MaxBlocksPerMsg {
			blocks = blocks[:MaxBlocksPerMsg]
		}
		blocks = trimToBudget(blocks)
		json.NewEncoder(conn).Encode(Response{Type: "blocks", Blocks: blocks})
	case "new_block":
		if req.Block == nil {
			bans.punish(host, penaltyBadMessage)
			return
		}
		if !bans.allowBlock(host) {
			bans.punish(host, penaltyFlood)
			json.NewEncoder(conn).Encode(Response{Type: "rejected"})
			return
		}
		if err := s.applyLimited(*req.Block); err != nil {
			if isBadBlockError(err) {
				bans.punish(host, penaltyBadBlock)
			}
			json.NewEncoder(conn).Encode(Response{Type: "rejected"})
			return
		}
		json.NewEncoder(conn).Encode(Response{Type: "accepted"})
		go s.Broadcast(*req.Block)
			case "get_peers":
		s.servePeers(conn, host)
	case "announce":
		s.handleAnnounce(conn, host, req)
	case "get_account":
		s.serveAccount(conn, req)
	case "new_tx":
		if req.Tx == nil {
			bans.punish(host, penaltyBadMessage)
			return
		}
		if !s.AddTx(*req.Tx) {
			json.NewEncoder(conn).Encode(Response{Type: "rejected"})
			return
		}
		json.NewEncoder(conn).Encode(Response{Type: "accepted"})
		go s.BroadcastTx(*req.Tx)
	}
}
