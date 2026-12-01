package chain

import (
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	UseFastPowForTests()
	os.Exit(m.Run())
}
