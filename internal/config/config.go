// Package config provides CLI configuration parsing.
package config

import (
	"errors"
)

// Config holds the CLI configuration.
type Config struct {
	InputFile string
	OutputDir string
	Overwrite bool
	ShowOnly  bool
}

// Parse parses command-line arguments into a Config.
// Args should be os.Args[1:] (without the program name).
func Parse(args []string) (*Config, error) {
	cfg := &Config{
		InputFile: "main.jsonnet",
		OutputDir: ".",
	}

	var positional []string
	for _, arg := range args {
		switch arg {
		case "--overwrite":
			cfg.Overwrite = true
		case "--show":
			cfg.ShowOnly = true
		default:
			positional = append(positional, arg)
		}
	}

	if len(positional) > 2 {
		return nil, errors.New("too many arguments: expected [INPUT_FILE] [OUTPUT_DIR]")
	}

	if len(positional) >= 1 {
		cfg.InputFile = positional[0]
	}
	if len(positional) >= 2 {
		cfg.OutputDir = positional[1]
	}

	return cfg, nil
}
