package chain

import "testing"

// Fair launch: genesis creates no accounts and mints no coins,
// so it must always succeed and be safe to call again.
func TestApplyGenesisFairLaunch(t *testing.T) {
	c := NewChain(1000)
	if err := ApplyGenesis(c); err != nil {
		t.Fatal(err)
	}
	if err := ApplyGenesis(c); err != nil {
		t.Fatal(err)
	}
}
