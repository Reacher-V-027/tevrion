package chain

import (
	"encoding/hex"

	"golang.org/x/crypto/argon2"
)

// Proof-of-work parameters. These are consensus rules: every node must
// use the same values. The defaults are the strong network values
// (64 MiB of memory, 2 passes). Tests switch to tiny values with
// UseFastPowForTests so they stay fast.
var (
	powTime      uint32 = 2
	powMemoryKiB uint32 = 64 * 1024
	powThreads   uint8  = 1
)

const powKeyLen uint32 = 32

// powSalt is a fixed domain-separation salt for the proof of work.
var powSalt = []byte("tevrion-pow-v1")

// UseFastPowForTests lowers the proof-of-work cost. It must only be
// called from tests, before any block is mined or checked.
func UseFastPowForTests() {
	powTime = 1
	powMemoryKiB = 64
}

// powHash runs the block hash through Argon2id and returns the result as
// hex. The block hash stays SHA-256 and identifies the block; this value
// is only what the difficulty is checked against.
func powHash(blockHashHex string) string {
	out := argon2.IDKey([]byte(blockHashHex), powSalt,
		powTime, powMemoryKiB, powThreads, powKeyLen)
	return hex.EncodeToString(out)
}

// meetsPow reports whether the block hash satisfies the difficulty
// after the Argon2id step.
func meetsPow(blockHashHex string, bits int) bool {
	return meetsTarget(powHash(blockHashHex), bits)
}
