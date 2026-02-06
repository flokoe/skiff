package config

import (
	"bytes"
	"errors"
	"flag"
	"io"
	"testing"
)

func TestParseDefaults(t *testing.T) {
	cfg, err := Parse([]string{}, io.Discard)
	if err != nil {
		t.Fatalf("Parse error = %v", err)
	}
	if cfg.InputFile != "main.jsonnet" {
		t.Fatalf("InputFile = %q, want %q", cfg.InputFile, "main.jsonnet")
	}
	if cfg.OutputDir != "." {
		t.Fatalf("OutputDir = %q, want %q", cfg.OutputDir, ".")
	}
	if cfg.Overwrite {
		t.Fatalf("Overwrite = true, want false")
	}
	if cfg.ShowOnly {
		t.Fatalf("ShowOnly = true, want false")
	}
}

func TestParseOneArg(t *testing.T) {
	cfg, err := Parse([]string{"custom.jsonnet"}, io.Discard)
	if err != nil {
		t.Fatalf("Parse error = %v", err)
	}
	if cfg.InputFile != "custom.jsonnet" {
		t.Fatalf("InputFile = %q, want %q", cfg.InputFile, "custom.jsonnet")
	}
	if cfg.OutputDir != "." {
		t.Fatalf("OutputDir = %q, want %q", cfg.OutputDir, ".")
	}
}

func TestParseTwoArgs(t *testing.T) {
	cfg, err := Parse([]string{"main.jsonnet", "out"}, io.Discard)
	if err != nil {
		t.Fatalf("Parse error = %v", err)
	}
	if cfg.InputFile != "main.jsonnet" {
		t.Fatalf("InputFile = %q, want %q", cfg.InputFile, "main.jsonnet")
	}
	if cfg.OutputDir != "out" {
		t.Fatalf("OutputDir = %q, want %q", cfg.OutputDir, "out")
	}
}

func TestParseTooManyArgs(t *testing.T) {
	if _, err := Parse([]string{"a", "b", "c"}, io.Discard); err == nil {
		t.Fatalf("Parse error = nil, want error")
	}
}

func TestParseFlags(t *testing.T) {
	cfg, err := Parse([]string{"--overwrite", "--show", "input.jsonnet"}, io.Discard)
	if err != nil {
		t.Fatalf("Parse error = %v", err)
	}
	if !cfg.Overwrite {
		t.Fatalf("Overwrite = false, want true")
	}
	if !cfg.ShowOnly {
		t.Fatalf("ShowOnly = false, want true")
	}
	if cfg.InputFile != "input.jsonnet" {
		t.Fatalf("InputFile = %q, want %q", cfg.InputFile, "input.jsonnet")
	}
}

func TestParseShowAllowsTwoArgs(t *testing.T) {
	_, err := Parse([]string{"--show", "input.jsonnet", "out"}, io.Discard)
	if err != nil {
		t.Fatalf("Parse error = %v", err)
	}
}

func TestParseHelpWritesUsage(t *testing.T) {
	var output bytes.Buffer
	_, err := Parse([]string{"--help"}, &output)
	if !errors.Is(err, flag.ErrHelp) {
		t.Fatalf("Parse error = %v, want %v", err, flag.ErrHelp)
	}
	expected := usageHeader + flagDefaults()
	if output.String() != expected {
		t.Fatalf("usage output = %q, want %q", output.String(), expected)
	}
}

func flagDefaults() string {
	fs := flag.NewFlagSet("sk", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.Bool("overwrite", false, "overwrite existing output files")
	fs.Bool("show", false, "display YAML to stdout instead of writing files")

	var output bytes.Buffer
	fs.SetOutput(&output)
	fs.PrintDefaults()
	return output.String()
}
