package config_test

import (
	"bytes"
	"errors"
	"flag"
	"io"
	"strings"
	"testing"

	"github.com/flokoe/skiff/internal/config"
)

func TestParse_NoArgs(t *testing.T) {
	cfg, err := config.Parse([]string{}, io.Discard)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.InputFile != "main.jsonnet" {
		t.Errorf("InputFile = %q, want %q", cfg.InputFile, "main.jsonnet")
	}
	if cfg.OutputDir != "." {
		t.Errorf("OutputDir = %q, want %q", cfg.OutputDir, ".")
	}
	if cfg.Overwrite {
		t.Error("Overwrite should be false by default")
	}
	if cfg.ShowOnly {
		t.Error("ShowOnly should be false by default")
	}
}

func TestParse_OneArg(t *testing.T) {
	cfg, err := config.Parse([]string{"custom.jsonnet"}, io.Discard)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.InputFile != "custom.jsonnet" {
		t.Errorf("InputFile = %q, want %q", cfg.InputFile, "custom.jsonnet")
	}
	if cfg.OutputDir != "." {
		t.Errorf("OutputDir = %q, want %q", cfg.OutputDir, ".")
	}
}

func TestParse_TwoArgs(t *testing.T) {
	cfg, err := config.Parse([]string{"custom.jsonnet", "/tmp/output"}, io.Discard)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.InputFile != "custom.jsonnet" {
		t.Errorf("InputFile = %q, want %q", cfg.InputFile, "custom.jsonnet")
	}
	if cfg.OutputDir != "/tmp/output" {
		t.Errorf("OutputDir = %q, want %q", cfg.OutputDir, "/tmp/output")
	}
}

func TestParse_TooManyArgs(t *testing.T) {
	_, err := config.Parse([]string{"a", "b", "c"}, io.Discard)
	if err == nil {
		t.Error("expected error for too many args")
	}
}

func TestParse_OverwriteFlag(t *testing.T) {
	cfg, err := config.Parse([]string{"-overwrite"}, io.Discard)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !cfg.Overwrite {
		t.Error("Overwrite should be true")
	}
	if cfg.InputFile != "main.jsonnet" {
		t.Errorf("InputFile = %q, want %q", cfg.InputFile, "main.jsonnet")
	}
}

func TestParse_ShowFlag(t *testing.T) {
	cfg, err := config.Parse([]string{"-show"}, io.Discard)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !cfg.ShowOnly {
		t.Error("ShowOnly should be true")
	}
}

func TestParse_ShowFlag_WithArgs(t *testing.T) {
	cfg, err := config.Parse([]string{"-show", "custom.jsonnet", "/tmp/output"}, io.Discard)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !cfg.ShowOnly {
		t.Error("ShowOnly should be true")
	}
	if cfg.InputFile != "custom.jsonnet" {
		t.Errorf("InputFile = %q, want %q", cfg.InputFile, "custom.jsonnet")
	}
	if cfg.OutputDir != "/tmp/output" {
		t.Errorf("OutputDir = %q, want %q", cfg.OutputDir, "/tmp/output")
	}
}

func TestParse_BothFlags(t *testing.T) {
	cfg, err := config.Parse([]string{"-overwrite", "-show", "custom.jsonnet"}, io.Discard)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !cfg.Overwrite {
		t.Error("Overwrite should be true")
	}
	if !cfg.ShowOnly {
		t.Error("ShowOnly should be true")
	}
	if cfg.InputFile != "custom.jsonnet" {
		t.Errorf("InputFile = %q, want %q", cfg.InputFile, "custom.jsonnet")
	}
}

func TestParse_DoubleDashFlags(t *testing.T) {
	cfg, err := config.Parse([]string{"--overwrite", "--show"}, io.Discard)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !cfg.Overwrite {
		t.Error("Overwrite should be true")
	}
	if !cfg.ShowOnly {
		t.Error("ShowOnly should be true")
	}
}

func TestParse_HelpFlag(t *testing.T) {
	var buf bytes.Buffer
	_, err := config.Parse([]string{"-help"}, &buf)
	if !errors.Is(err, flag.ErrHelp) {
		t.Fatalf("expected flag.ErrHelp, got %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "Usage: sk [flags] [input.jsonnet [output-dir]]") {
		t.Errorf("unexpected usage, got:\n%s", output)
	}
	if !strings.Contains(output, "-overwrite") {
		t.Error("expected -overwrite in usage")
	}
	if !strings.Contains(output, "-show") {
		t.Error("expected -show in usage")
	}
}

func TestParse_UnknownFlag(t *testing.T) {
	_, err := config.Parse([]string{"-unknown"}, io.Discard)
	if err == nil {
		t.Fatal("expected error for unknown flag")
	}
}
