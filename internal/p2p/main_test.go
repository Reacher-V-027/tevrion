package p2p

import (
	"os"
	"testing"

	"github.com/Reacher-V-027/tevrion/internal/chain"
)

func TestMain(m *testing.M) {
	chain.UseFastPowForTests()
	os.Exit(m.Run())
}
