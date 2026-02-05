package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMain_Integration(t *testing.T) {
	tests := []struct {
		name        string
		setupFiles  map[string]string
		args        []string
		stdin       string
		wantExit    int
		checkStdout func(t *testing.T, stdout string)
		checkStderr func(t *testing.T, stderr string)
		checkFiles  func(t *testing.T, tmpDir string)
	}{
		{
			name: "success - simple run",
			setupFiles: map[string]string{
				"main.jsonnet": `{
					apiVersion: 'v1',
					kind: 'Namespace',
					metadata: { name: 'myapp' }
				}`,
			},
			args:     []string{},
			wantExit: 0,
			checkStdout: func(t *testing.T, stdout string) {
				if !strings.Contains(stdout, "Namespace/myapp") {
					t.Errorf("stdout should contain resource list")
				}
			},
			checkFiles: func(t *testing.T, tmpDir string) {
				if _, err := os.Stat(filepath.Join(tmpDir, "namespace-myapp.yaml")); os.IsNotExist(err) {
					t.Errorf("expected namespace-myapp.yaml to exist")
				}
			},
		},
		{
			name: "success - show mode",
			setupFiles: map[string]string{
				"test.jsonnet": `{
					apiVersion: 'v1',
					kind: 'Namespace',
					metadata: { name: 'myapp' }
				}`,
			},
			args:     []string{"--show", "test.jsonnet"},
			wantExit: 0,
			checkStdout: func(t *testing.T, stdout string) {
				if !strings.Contains(stdout, "apiVersion: v1") {
					t.Errorf("stdout should contain YAML")
				}
				if strings.Contains(stdout, "Namespace/myapp") {
					t.Errorf("stdout should not contain resource list in show mode")
				}
			},
		},
		{
			name: "success - no objects",
			setupFiles: map[string]string{
				"empty.jsonnet": `{ config: 'value' }`,
			},
			args:     []string{"empty.jsonnet"},
			wantExit: 0,
			checkStdout: func(t *testing.T, stdout string) {
				if stdout != "" {
					t.Errorf("stdout should be empty")
				}
			},
		},
		{
			name:     "error - file not found",
			args:     []string{"nonexistent.jsonnet"},
			wantExit: 1,
			checkStderr: func(t *testing.T, stderr string) {
				if !strings.Contains(stderr, "Error:") {
					t.Errorf("stderr should contain error message")
				}
			},
		},
		{
			name: "error - invalid jsonnet",
			setupFiles: map[string]string{
				"bad.jsonnet": `{ invalid syntax }`,
			},
			args:     []string{"bad.jsonnet"},
			wantExit: 1,
			checkStderr: func(t *testing.T, stderr string) {
				if !strings.Contains(stderr, "Error:") {
					t.Errorf("stderr should contain error message")
				}
			},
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

			// Change to tmpDir
			oldDir, err := os.Getwd()
			if err != nil {
				t.Fatalf("failed to get working directory: %v", err)
			}
			defer func() { _ = os.Chdir(oldDir) }()
			if err := os.Chdir(tmpDir); err != nil {
				t.Fatalf("failed to change directory: %v", err)
			}

			// Capture stdout and stderr
			var stdout, stderr bytes.Buffer
			exitCode := runMain(tt.args, &stdout, &stderr)

			if exitCode != tt.wantExit {
				t.Errorf("exit code = %d, want %d", exitCode, tt.wantExit)
				t.Logf("stdout: %s", stdout.String())
				t.Logf("stderr: %s", stderr.String())
			}

			if tt.checkStdout != nil {
				tt.checkStdout(t, stdout.String())
			}

			if tt.checkStderr != nil {
				tt.checkStderr(t, stderr.String())
			}

			if tt.checkFiles != nil {
				tt.checkFiles(t, tmpDir)
			}
		})
	}
}
