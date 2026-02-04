package config_test

import (
	"testing"

	"github.com/flokoe/skiff/internal/config"
)

func TestParse_NoArgs(t *testing.T) {
	cfg, err := config.Parse([]string{})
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
	cfg, err := config.Parse([]string{"custom.jsonnet"})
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
	cfg, err := config.Parse([]string{"custom.jsonnet", "/tmp/output"})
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
	_, err := config.Parse([]string{"a", "b", "c"})
	if err == nil {
		t.Error("expected error for too many args")
	}
}

func TestParse_OverwriteFlag(t *testing.T) {
	cfg, err := config.Parse([]string{"--overwrite"})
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
	cfg, err := config.Parse([]string{"--show"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !cfg.ShowOnly {
		t.Error("ShowOnly should be true")
	}
}

func TestParse_ShowFlag_WithArgs(t *testing.T) {
	cfg, err := config.Parse([]string{"--show", "custom.jsonnet", "/tmp/output"})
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
	cfg, err := config.Parse([]string{"--overwrite", "--show", "custom.jsonnet"})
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

func TestParse_FlagAfterArgs(t *testing.T) {
	cfg, err := config.Parse([]string{"custom.jsonnet", "--overwrite"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !cfg.Overwrite {
		t.Error("Overwrite should be true")
	}
	if cfg.InputFile != "custom.jsonnet" {
		t.Errorf("InputFile = %q, want %q", cfg.InputFile, "custom.jsonnet")
	}
}
