package chain

import "fmt"

type Config struct {
	ChainID      string
	Name         string
	Denom        string
	DisplayName  string
	Bech32Prefix string
}

func DefaultConfig() Config {
	return Config{
		ChainID:      "tevrion-1",
		Name:         "TEVRION",
		Denom:        "uthq",
		DisplayName:  "THQ",
		Bech32Prefix: "thq",
	}
}

func (c Config) Validate() error {
	if c.ChainID == "" || c.Name == "" {
		return fmt.Errorf("invalid TEVRION configuration")
	}
	return nil
}
