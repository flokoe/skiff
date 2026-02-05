// Package config provides CLI configuration parsing.
package config

import (
	"flag"
	"fmt"
	"io"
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
// Diagnostic output (usage, errors) is written to output.
func Parse(args []string, output io.Writer) (*Config, error) {
	cfg := &Config{
		InputFile: "main.jsonnet",
		OutputDir: ".",
	}

	fs := flag.NewFlagSet("sk", flag.ContinueOnError)
	fs.SetOutput(output)

	fs.BoolVar(&cfg.Overwrite, "overwrite", false, "overwrite existing output files")
	fs.BoolVar(&cfg.ShowOnly, "show", false, "display YAML to stdout instead of writing files")

	fs.Usage = func() {
		_, _ = fmt.Fprint(output, `Usage: sk [flags] [input.jsonnet [output-dir]]

Evaluate Jsonnet files, extract Kubernetes objects, and write each object
as a separate YAML file. By default it reads main.jsonnet and writes
to the current directory.

Flags:
`)
		fs.PrintDefaults()
	}

	if err := fs.Parse(args); err != nil {
		return nil, err
	}

	positional := fs.Args()
	if len(positional) > 2 {
		_, _ = fmt.Fprintln(output, "too many arguments")
		fs.Usage()
		return nil, fmt.Errorf("too many arguments")
	}

	if len(positional) >= 1 {
		cfg.InputFile = positional[0]
	}
	if len(positional) >= 2 {
		cfg.OutputDir = positional[1]
	}

	return cfg, nil
}
