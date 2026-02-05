// Package config handles CLI argument parsing
package config

import (
	"errors"
)

// Config holds the CLI configuration
type Config struct {
	InputFile string
	OutputDir string
	Overwrite bool
	ShowOnly  bool
}

// Parse parses command-line arguments into a Config
func Parse(args []string) (Config, error) {
	cfg := Config{
		InputFile: "main.jsonnet",
		OutputDir: ".",
		Overwrite: false,
		ShowOnly:  false,
	}

	// Separate flags from positional args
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

	// Process positional args
	if len(positional) > 2 {
		return Config{}, errors.New("too many arguments")
	}

	if len(positional) >= 1 {
		cfg.InputFile = positional[0]
	}

	if len(positional) >= 2 {
		cfg.OutputDir = positional[1]
	}

	// --show ignores output directory
	if cfg.ShowOnly {
		cfg.OutputDir = "."
	}

	return cfg, nil
}
