// Package config handles CLI argument parsing
package config

import (
	"errors"
	"flag"
	"fmt"
	"io"
)

// Config holds the CLI configuration
type Config struct {
	InputFile string
	OutputDir string
	Overwrite bool
	ShowOnly  bool
}

// ErrHelp is returned when -h or --help is passed.
var ErrHelp = flag.ErrHelp

// Parse parses command-line arguments into a Config.
// Usage and error messages are written to w.
func Parse(args []string, w io.Writer) (Config, error) {
	fs := flag.NewFlagSet("sk", flag.ContinueOnError)
	fs.SetOutput(w)

	var cfg Config
	fs.BoolVar(&cfg.Overwrite, "overwrite", false, "overwrite existing output files")
	fs.BoolVar(&cfg.ShowOnly, "show", false, "display YAML to stdout instead of writing files")

	fs.Usage = func() {
		_, _ = fmt.Fprintf(w, "Usage: sk [flags] [input.jsonnet [output-dir]]\n\n")
		_, _ = fmt.Fprintf(w, "Evaluate Jsonnet files, extract Kubernetes objects, and write each object\nas a separate YAML file. By default it reads main.jsonnet and writes\nto the current directory.\n\n")
		_, _ = fmt.Fprintf(w, "Flags:\n")
		fs.PrintDefaults()
	}

	if err := fs.Parse(args); err != nil {
		return Config{}, err
	}

	positional := fs.Args()
	if len(positional) > 2 {
		return Config{}, errors.New("too many arguments")
	}

	cfg.InputFile = "main.jsonnet"
	cfg.OutputDir = "."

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
