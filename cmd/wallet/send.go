package main

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/decred/dcrd/dcrec/secp256k1/v4"

	"github.com/Reacher-V-027/tevrion/internal/chain"
	"github.com/Reacher-V-027/tevrion/internal/p2p"
)

const unit = 100000000

// maxWhole is the supply cap in whole coins.
const maxWhole = 21000000

func loadKey() *secp256k1.PrivateKey {
	data, err := os.ReadFile(keyPath)
	if err != nil {
		fail("no key file:", err)
	}
	text := strings.TrimSpace(string(data))
	var raw []byte
	if strings.HasPrefix(text, keyFileHeader) {
		raw, err = decryptKey(text, readPassword("Password: "))
		if err != nil {
			fail("error:", err)
		}
	} else {
		fmt.Fprintln(os.Stderr, "Warning: this key file is not encrypted. Run: wallet protect")
		raw, err = hex.DecodeString(text)
		if err != nil {
			fail("key file is not valid")
		}
	}
	if len(raw) != 32 {
		fail("key file is not valid")
	}
	return secp256k1.PrivKeyFromBytes(raw)
}
func ask(node string, req p2p.Request) p2p.Response {
	conn, err := net.DialTimeout("tcp", node, 10*time.Second)
	if err != nil {
		fail("cannot reach the node:", err)
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(10 * time.Second))
	if err := json.NewEncoder(conn).Encode(req); err != nil {
		fail("error:", err)
	}
	var resp p2p.Response
	if err := json.NewDecoder(io.LimitReader(conn, 1<<20)).Decode(&resp); err != nil {
		fail("bad reply from the node:", err)
	}
	return resp
}

func show(v int64) string {
	return fmt.Sprintf("%d.%08d", v/unit, v%unit)
}

func allDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

func validAddress(s string) bool {
	if len(s) != 40 {
		return false
	}
	for _, c := range s {
		if !(c >= '0' && c <= '9') && !(c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}

func parseAmount(s string) (int64, error) {
	parts := strings.Split(s, ".")
	if len(parts) > 2 || !allDigits(parts[0]) {
		return 0, fmt.Errorf("bad amount")
	}
	whole, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || whole > maxWhole {
		return 0, fmt.Errorf("bad amount")
	}
	var frac int64
	if len(parts) == 2 {
		f := parts[1]
		if !allDigits(f) {
			return 0, fmt.Errorf("bad amount")
		}
		if len(f) > 8 {
			return 0, fmt.Errorf("at most 8 decimals")
		}
		f += strings.Repeat("0", 8-len(f))
		frac, err = strconv.ParseInt(f, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("bad amount")
		}
	}
	return whole*unit + frac, nil
}

func balance() {
	if len(os.Args) < 3 {
		fail("usage: wallet balance NODE_ADDRESS")
	}
	addr := addressOf(loadKey())
	resp := ask(os.Args[2], p2p.Request{Type: "get_account", Addr: addr})
	fmt.Println("Address:", addr)
	fmt.Println("Balance:", show(resp.Balance), chain.Symbol)
}

func send() {
	if len(os.Args) < 5 {
		fail("usage: wallet send NODE_ADDRESS TO_ADDRESS AMOUNT")
	}
	node, to := os.Args[2], os.Args[3]
	amount, err := parseAmount(os.Args[4])
	if err != nil || amount <= 0 {
		fail("invalid amount")
	}
	if !validAddress(to) {
		fail("invalid destination address (40 lowercase hex characters)")
	}
	priv := loadKey()
	from := addressOf(priv)
	fee := int64(p2p.MinRelayFee)
	acc := ask(node, p2p.Request{Type: "get_account", Addr: from})
	if acc.Balance < amount+fee {
		fail("not enough balance:", show(acc.Balance), chain.Symbol)
	}
	tx := chain.Transaction{From: from, To: to, Amount: amount, Fee: fee, Nonce: acc.Nonce + 1}
	stx := chain.SignTransaction(priv, tx)
	resp := ask(node, p2p.Request{Type: "new_tx", Tx: &stx})
	if resp.Type != "accepted" {
		fail("the node rejected the transaction")
	}
	fmt.Println("Sent", show(amount), chain.Symbol, "to", to, "with fee", show(fee))
}
