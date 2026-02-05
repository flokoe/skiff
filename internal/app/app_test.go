package app

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/flokoe/skiff/internal/config"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name        string
		setupFiles  map[string]string
		cfg         config.Config
		promptResp  bool
		wantPrompt  bool
		wantErr     bool
		checkStdout func(t *testing.T, stdout string)
		checkFiles  func(t *testing.T, outputDir string)
	}{
		{
			name: "simple jsonnet to files",
			setupFiles: map[string]string{
				"test.jsonnet": `{
					apiVersion: 'v1',
					kind: 'Namespace',
					metadata: { name: 'myapp' }
				}`,
			},
			cfg: config.Config{
				InputFile: "test.jsonnet",
				OutputDir: "output",
				Overwrite: false,
				ShowOnly:  false,
			},
			checkStdout: func(t *testing.T, stdout string) {
				// Should print resource list
				if !strings.Contains(stdout, "Namespace/myapp") {
					t.Errorf("stdout should contain resource list, got: %q", stdout)
				}
			},
			checkFiles: func(t *testing.T, outputDir string) {
				// Check file exists
				if _, err := os.Stat(filepath.Join(outputDir, "namespace-myapp.yaml")); os.IsNotExist(err) {
					t.Errorf("expected namespace-myapp.yaml to exist")
				}
			},
		},
		{
			name: "show mode - output to stdout only",
			setupFiles: map[string]string{
				"test.jsonnet": `{
					apiVersion: 'v1',
					kind: 'Namespace',
					metadata: { name: 'myapp' }
				}`,
			},
			cfg: config.Config{
				InputFile: "test.jsonnet",
				OutputDir: ".",
				Overwrite: false,
				ShowOnly:  true,
			},
			checkStdout: func(t *testing.T, stdout string) {
				// Should contain YAML
				if !strings.Contains(stdout, "apiVersion: v1") {
					t.Errorf("stdout should contain YAML, got: %q", stdout)
				}
				// Should NOT contain resource list
				if strings.Contains(stdout, "Namespace/myapp") {
					t.Errorf("stdout should not contain resource list in show mode, got: %q", stdout)
				}
			},
			checkFiles: func(t *testing.T, outputDir string) {
				// No files should be created
				if _, err := os.Stat(filepath.Join(outputDir, "namespace-myapp.yaml")); !os.IsNotExist(err) {
					t.Errorf("no files should be created in show mode")
				}
			},
		},
		{
			name: "no objects found",
			setupFiles: map[string]string{
				"empty.jsonnet": `{ config: 'value' }`,
			},
			cfg: config.Config{
				InputFile: "empty.jsonnet",
				OutputDir: "output",
				Overwrite: false,
				ShowOnly:  false,
			},
			checkStdout: func(t *testing.T, stdout string) {
				// Should be empty
				if stdout != "" {
					t.Errorf("stdout should be empty for no objects, got: %q", stdout)
				}
			},
			checkFiles: func(t *testing.T, outputDir string) {
				// Directory should exist but be empty
				entries, err := os.ReadDir(outputDir)
				if err != nil {
					if !os.IsNotExist(err) {
						t.Errorf("unexpected error reading output dir: %v", err)
					}
					return
				}
				if len(entries) > 0 {
					t.Errorf("output dir should be empty, got %d entries", len(entries))
				}
			},
		},
		{
			name: "multiple objects sorted",
			setupFiles: map[string]string{
				"multi.jsonnet": `{
					deployment: {
						apiVersion: 'apps/v1',
						kind: 'Deployment',
						metadata: { name: 'frontend' }
					},
					namespace: {
						apiVersion: 'v1',
						kind: 'Namespace',
						metadata: { name: 'myapp' }
					}
				}`,
			},
			cfg: config.Config{
				InputFile: "multi.jsonnet",
				OutputDir: "output",
				Overwrite: false,
				ShowOnly:  false,
			},
			checkStdout: func(t *testing.T, stdout string) {
				// Should be sorted by Kind/Name
				lines := strings.Split(strings.TrimSpace(stdout), "\n")
				if len(lines) != 2 {
					t.Errorf("expected 2 lines, got %d: %q", len(lines), stdout)
					return
				}
				if lines[0] != "Deployment/frontend" {
					t.Errorf("first line should be Deployment/frontend, got: %q", lines[0])
				}
				if lines[1] != "Namespace/myapp" {
					t.Errorf("second line should be Namespace/myapp, got: %q", lines[1])
				}
			},
		},
		{
			name: "invalid jsonnet",
			setupFiles: map[string]string{
				"bad.jsonnet": `{ invalid syntax }`,
			},
			cfg: config.Config{
				InputFile: "bad.jsonnet",
				OutputDir: "output",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()

			// Setup files
			for filename, content := range tt.setupFiles {
				fullPath := filepath.Join(tmpDir, filename)
				if err := os.WriteFile(fullPath, []byte(content), 0644); err != nil { //nolint:gosec // Test file setup
					t.Fatalf("failed to write file: %v", err)
				}
			}

			// Update config paths to use tmpDir
			cfg := tt.cfg
			cfg.InputFile = filepath.Join(tmpDir, cfg.InputFile)
			if !cfg.ShowOnly {
				cfg.OutputDir = filepath.Join(tmpDir, cfg.OutputDir)
			}

			// Mock prompt
			promptCalled := false
			mockPrompt := func(_ []string) (bool, error) {
				promptCalled = true
				return tt.promptResp, nil
			}

			// Capture stdout
			var stdout bytes.Buffer

			err := Run(cfg, &stdout, mockPrompt)

			if (err != nil) != tt.wantErr {
				t.Errorf("Run() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if promptCalled != tt.wantPrompt {
				t.Errorf("prompt called = %v, want %v", promptCalled, tt.wantPrompt)
			}

			if tt.checkStdout != nil {
				tt.checkStdout(t, stdout.String())
			}

			if tt.checkFiles != nil && !cfg.ShowOnly {
				tt.checkFiles(t, cfg.OutputDir)
			}
		})
	}
}
