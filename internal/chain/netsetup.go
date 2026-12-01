package chain

import "errors"

// NetworkGenesisTime is the start time of the test network. A real launch
// uses its own genesis time and starts a fresh network.
const NetworkGenesisTime int64 = 1794700800

// NetworkSetup repeats the one-time steps of the network start: it checks
// that the chain belongs to this network, sets the starting difficulty and
// applies the genesis rules. It is the setup function of every real chain
// (loading from a file, syncing from a peer).
func NetworkSetup(c *Chain) error {
	if c.blocks[0].Time != NetworkGenesisTime {
		return errors.New("chain belongs to another network")
	}
	if err := c.SetDifficulty(InitialBits); err != nil {
		return err
	}
	return ApplyGenesis(c)
}

// NewNetworkChain creates a fresh chain of the network.
func NewNetworkChain() (*Chain, error) {
	c := NewChain(NetworkGenesisTime)
	if err := NetworkSetup(c); err != nil {
		return nil, err
	}
	return c, nil
}
