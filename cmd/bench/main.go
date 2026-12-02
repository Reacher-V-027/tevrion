package main

import (
	"fmt"
	"time"

	"golang.org/x/crypto/argon2"
)

func main() {
	const runs = 20
	salt := make([]byte, 16)
	start := time.Now()
	for i := 0; i < runs; i++ {
		salt[0] = byte(i)
		argon2.IDKey([]byte("tevrion-bench"), salt, 2, 64*1024, 1, 32)
	}
	total := time.Since(start)
	fmt.Printf("runs: %d\n", runs)
	fmt.Printf("average per attempt: %d ms\n", (total / runs).Milliseconds())
	fmt.Printf("attempts per second: %.2f\n", float64(runs)/total.Seconds())
}
