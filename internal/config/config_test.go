package config

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    Config
		wantErr bool
	}{
		{
			name: "no args - defaults",
			args: []string{},
			want: Config{
				InputFile: "main.jsonnet",
				OutputDir: ".",
				Overwrite: false,
				ShowOnly:  false,
			},
		},
		{
			name: "one arg - input file",
			args: []string{"custom.jsonnet"},
			want: Config{
				InputFile: "custom.jsonnet",
				OutputDir: ".",
				Overwrite: false,
				ShowOnly:  false,
			},
		},
		{
			name: "two args - input and output",
			args: []string{"custom.jsonnet", "/tmp/output"},
			want: Config{
				InputFile: "custom.jsonnet",
				OutputDir: "/tmp/output",
				Overwrite: false,
				ShowOnly:  false,
			},
		},
		{
			name: "with --overwrite flag",
			args: []string{"--overwrite"},
			want: Config{
				InputFile: "main.jsonnet",
				OutputDir: ".",
				Overwrite: true,
				ShowOnly:  false,
			},
		},
		{
			name: "with --show flag",
			args: []string{"--show"},
			want: Config{
				InputFile: "main.jsonnet",
				OutputDir: ".",
				Overwrite: false,
				ShowOnly:  true,
			},
		},
		{
			name: "--overwrite with input file",
			args: []string{"--overwrite", "custom.jsonnet"},
			want: Config{
				InputFile: "custom.jsonnet",
				OutputDir: ".",
				Overwrite: true,
				ShowOnly:  false,
			},
		},
		{
			name: "--overwrite with input and output",
			args: []string{"--overwrite", "custom.jsonnet", "/tmp/output"},
			want: Config{
				InputFile: "custom.jsonnet",
				OutputDir: "/tmp/output",
				Overwrite: true,
				ShowOnly:  false,
			},
		},
		{
			name: "--show with input file",
			args: []string{"--show", "custom.jsonnet"},
			want: Config{
				InputFile: "custom.jsonnet",
				OutputDir: ".",
				Overwrite: false,
				ShowOnly:  true,
			},
		},
		{
			name: "--show with input and output (output ignored)",
			args: []string{"--show", "custom.jsonnet", "/tmp/output"},
			want: Config{
				InputFile: "custom.jsonnet",
				OutputDir: ".",
				Overwrite: false,
				ShowOnly:  true,
			},
		},
		{
			name:    "too many args",
			args:    []string{"file1", "file2", "file3"},
			wantErr: true,
		},
		{
			name: "both flags",
			args: []string{"--overwrite", "--show"},
			want: Config{
				InputFile: "main.jsonnet",
				OutputDir: ".",
				Overwrite: true,
				ShowOnly:  true,
			},
		},
		{
			name:    "unknown flag",
			args:    []string{"--verbose"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.args, io.Discard)
			if (err != nil) != tt.wantErr {
				t.Errorf("Parse() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr {
				return
			}

			if got.InputFile != tt.want.InputFile {
				t.Errorf("InputFile = %q, want %q", got.InputFile, tt.want.InputFile)
			}
			if got.OutputDir != tt.want.OutputDir {
				t.Errorf("OutputDir = %q, want %q", got.OutputDir, tt.want.OutputDir)
			}
			if got.Overwrite != tt.want.Overwrite {
				t.Errorf("Overwrite = %v, want %v", got.Overwrite, tt.want.Overwrite)
			}
			if got.ShowOnly != tt.want.ShowOnly {
				t.Errorf("ShowOnly = %v, want %v", got.ShowOnly, tt.want.ShowOnly)
			}
		})
	}
}

func TestParse_Help(t *testing.T) {
	var buf bytes.Buffer
	_, err := Parse([]string{"--help"}, &buf)

	if !errors.Is(err, ErrHelp) {
		t.Fatalf("expected ErrHelp, got %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "Usage:") {
		t.Errorf("help output should contain Usage, got %q", output)
	}
	if !strings.Contains(output, "-overwrite") {
		t.Errorf("help output should describe -overwrite flag, got %q", output)
	}
	if !strings.Contains(output, "-show") {
		t.Errorf("help output should describe -show flag, got %q", output)
	}
}
