// Package content loads the contracts and manual pages that ship with the game.
package content

import (
	"bytes"
	"embed"
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/jeremydwelch/hack-for-hire/internal/game"
)

//go:embed base.yaml contracts/*.yaml
var files embed.FS

// LoadBase reads what the player's machine always has.
func LoadBase() (game.Base, error) {
	var b game.Base
	err := load("base.yaml", &b)
	return b, err
}

// LoadContracts reads every contract, ordered by file name.
func LoadContracts() ([]game.Contract, error) {
	entries, err := files.ReadDir("contracts")
	if err != nil {
		return nil, err
	}
	var out []game.Contract
	for _, e := range entries {
		var c game.Contract
		if err := load("contracts/"+e.Name(), &c); err != nil {
			return nil, err
		}
		if err := c.Validate(); err != nil {
			return nil, fmt.Errorf("%s: %w", e.Name(), err)
		}
		c.ID = contractID(e.Name())
		out = append(out, c)
	}
	return out, nil
}

// contractID drops the number that orders the files, so a contract can move:
// 01-spare-key.yaml is spare-key.
func contractID(file string) string {
	_, id, _ := strings.Cut(strings.TrimSuffix(file, ".yaml"), "-")
	return id
}

func load(name string, into any) error {
	data, err := files.ReadFile(name)
	if err != nil {
		return err
	}
	if err := decode(data, into); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

// decode rejects unknown fields, so a typo is an error and not a silent default.
func decode(data []byte, into any) error {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	return dec.Decode(into)
}
