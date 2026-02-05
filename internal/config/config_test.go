package config

import (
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
			name: "input file with --overwrite",
			args: []string{"custom.jsonnet", "--overwrite"},
			want: Config{
				InputFile: "custom.jsonnet",
				OutputDir: ".",
				Overwrite: true,
				ShowOnly:  false,
			},
		},
		{
			name: "input and output with --overwrite",
			args: []string{"custom.jsonnet", "/tmp/output", "--overwrite"},
			want: Config{
				InputFile: "custom.jsonnet",
				OutputDir: "/tmp/output",
				Overwrite: true,
				ShowOnly:  false,
			},
		},
		{
			name: "input file with --show",
			args: []string{"custom.jsonnet", "--show"},
			want: Config{
				InputFile: "custom.jsonnet",
				OutputDir: ".",
				Overwrite: false,
				ShowOnly:  true,
			},
		},
		{
			name: "input and output with --show (output ignored)",
			args: []string{"custom.jsonnet", "/tmp/output", "--show"},
			want: Config{
				InputFile: "custom.jsonnet",
				OutputDir: ".",
				Overwrite: false,
				ShowOnly:  true,
			},
		},
		{
			name: "--overwrite before args",
			args: []string{"--overwrite", "custom.jsonnet"},
			want: Config{
				InputFile: "custom.jsonnet",
				OutputDir: ".",
				Overwrite: true,
				ShowOnly:  false,
			},
		},
		{
			name: "--show before args",
			args: []string{"--show", "custom.jsonnet"},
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
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.args)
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
