// Package config handles CLI argument parsing.
package config

import (
	"errors"
	"flag"
	"fmt"
	"io"
)

// Config captures CLI options and positional arguments.
type Config struct {
	InputFile string
	OutputDir string
	Overwrite bool
	ShowOnly  bool
}

const usageHeader = `Usage: sk [flags] [input.jsonnet [output-dir]]

Evaluate Jsonnet files, extract Kubernetes objects, and write each object
as a separate YAML file. By default it reads main.jsonnet and writes
to the current directory.

Flags:
`

// Parse parses CLI arguments into a Config.
func Parse(args []string, output io.Writer) (Config, error) {
	cfg := Config{
		InputFile: "main.jsonnet",
		OutputDir: ".",
	}

	if output == nil {
		output = io.Discard
	}

	fs := flag.NewFlagSet("sk", flag.ContinueOnError)
	fs.BoolVar(&cfg.Overwrite, "overwrite", false, "overwrite existing output files")
	fs.BoolVar(&cfg.ShowOnly, "show", false, "display YAML to stdout instead of writing files")
	fs.SetOutput(output)
	fs.Usage = func() {
		_, _ = fmt.Fprint(output, usageHeader)
		fs.PrintDefaults()
	}

	if err := fs.Parse(args); err != nil {
		return Config{}, err
	}

	positional := fs.Args()
	if len(positional) > 2 {
		return Config{}, errors.New("too many arguments")
	}
	if len(positional) >= 1 {
		cfg.InputFile = positional[0]
	}
	if len(positional) == 2 {
		cfg.OutputDir = positional[1]
	}

	return cfg, nil
}
