// Package addrcheck adds a typo-detecting check code to wallet addresses.
// It is a convention of the wallet and the tools only. The consensus rules
// still use the plain 40 or 64 hex address (chain.IsValidAddress).
//
// Format: "tevr" + plain address + 8 check characters (lowercase hex).
package addrcheck

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
)

const (
	// Prefix starts every checked address.
	Prefix   = "tevr"
	checkLen = 8
	label    = "tevrion-address-check-v1"
)

var (
	// ErrFormat means the text is not shaped like a checked address.
	ErrFormat = errors.New("address must start with tevr and have the right length")
	// ErrChecksum means the check characters do not match: a typing mistake.
	ErrChecksum = errors.New("address check characters do not match: typing mistake")
)

func isLowerHex(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !(c >= '0' && c <= '9') && !(c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}

func checksum(raw string) string {
	h := sha256.Sum256([]byte(label + raw))
	return hex.EncodeToString(h[:4])
}

// Encode returns the checked form of a plain address.
func Encode(raw string) string {
	return Prefix + raw + checksum(raw)
}

// Decode checks a typed address and returns the plain address.
func Decode(s string) (string, error) {
	if !strings.HasPrefix(s, Prefix) {
		return "", ErrFormat
	}
	body := s[len(Prefix):]
	if len(body) != 40+checkLen && len(body) != 64+checkLen {
		return "", ErrFormat
	}
	raw := body[:len(body)-checkLen]
	check := body[len(body)-checkLen:]
	if !isLowerHex(raw) || !isLowerHex(check) {
		return "", ErrFormat
	}
	if check != checksum(raw) {
		return "", ErrChecksum
	}
	return raw, nil
}
