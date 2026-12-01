package chain

import (
	"fmt"
	"testing"

	"golang.org/x/crypto/argon2"
)

func BenchmarkArgon2(b *testing.B) {
	for _, mem := range []uint32{64, 1024, 16 * 1024, 64 * 1024, 256 * 1024} {
		for _, passes := range []uint32{1, 2} {
			name := fmt.Sprintf("mem%dKiB_t%d", mem, passes)
			b.Run(name, func(b *testing.B) {
				for i := 0; i < b.N; i++ {
					argon2.IDKey([]byte("tevrion-bench"), powSalt, passes, mem, 1, 32)
				}
			})
		}
	}
}
