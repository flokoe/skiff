package jsonnet

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEvaluate(t *testing.T) {
	// Create temporary directory for test files
	tmpDir := t.TempDir()

	tests := []struct {
		name       string
		setupFiles map[string]string // filename -> content
		inputFile  string
		wantErr    bool
		errMsg     string
		validate   func(t *testing.T, result any)
	}{
		{
			name: "simple object",
			setupFiles: map[string]string{
				"test.jsonnet": `{
					apiVersion: 'v1',
					kind: 'Namespace',
					metadata: { name: 'myapp' }
				}`,
			},
			inputFile: "test.jsonnet",
			wantErr:   false,
			validate: func(t *testing.T, result any) {
				data, ok := result.(map[string]any)
				if !ok {
					t.Errorf("result is not a map")
					return
				}
				if data["apiVersion"] != "v1" {
					t.Errorf("apiVersion = %v, want v1", data["apiVersion"])
				}
			},
		},
		{
			name: "with relative import",
			setupFiles: map[string]string{
				"main.jsonnet": `
					local lib = import 'lib.libsonnet';
					lib.namespace('myapp')
				`,
				"lib.libsonnet": `{
					namespace(name):: {
						apiVersion: 'v1',
						kind: 'Namespace',
						metadata: { name: name }
					}
				}`,
			},
			inputFile: "main.jsonnet",
			wantErr:   false,
			validate: func(t *testing.T, result any) {
				data, ok := result.(map[string]any)
				if !ok {
					t.Errorf("result is not a map")
					return
				}
				if data["kind"] != "Namespace" {
					t.Errorf("kind = %v, want Namespace", data["kind"])
				}
				metadata, ok := data["metadata"].(map[string]any)
				if !ok {
					t.Errorf("metadata is not a map")
					return
				}
				if metadata["name"] != "myapp" {
					t.Errorf("metadata.name = %v, want myapp", metadata["name"])
				}
			},
		},
		{
			name: "syntax error",
			setupFiles: map[string]string{
				"bad.jsonnet": `{
					invalid syntax here
				}`,
			},
			inputFile: "bad.jsonnet",
			wantErr:   true,
		},
		{
			name:      "non-existent file",
			inputFile: "nonexistent.jsonnet",
			wantErr:   true,
		},
		{
			name: "import from subdirectory",
			setupFiles: map[string]string{
				"subdir/main.jsonnet": `
					local lib = import 'helpers/lib.libsonnet';
					lib.config
				`,
				"subdir/helpers/lib.libsonnet": `{
					config: { value: 'test' }
				}`,
			},
			inputFile: "subdir/main.jsonnet",
			wantErr:   false,
			validate: func(t *testing.T, result any) {
				data, ok := result.(map[string]any)
				if !ok {
					t.Errorf("result is not a map")
					return
				}
				if data["value"] != "test" {
					t.Errorf("value = %v, want test", data["value"])
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup test files
			for filename, content := range tt.setupFiles {
				fullPath := filepath.Join(tmpDir, filename)
				dir := filepath.Dir(fullPath)
				if err := os.MkdirAll(dir, 0755); err != nil { //nolint:gosec // Test file setup
					t.Fatalf("failed to create directory: %v", err)
				}
				if err := os.WriteFile(fullPath, []byte(content), 0644); err != nil { //nolint:gosec // Test file setup
					t.Fatalf("failed to write file: %v", err)
				}
			}

			inputPath := filepath.Join(tmpDir, tt.inputFile)
			got, err := Evaluate(inputPath)

			if tt.wantErr {
				if err == nil {
					t.Errorf("Evaluate() expected error but got none")
				}
				if tt.errMsg != "" && err.Error() != tt.errMsg {
					t.Errorf("Evaluate() error = %q, want %q", err.Error(), tt.errMsg)
				}
				return
			}

			if err != nil {
				t.Errorf("Evaluate() unexpected error: %v", err)
				return
			}

			if tt.validate != nil {
				tt.validate(t, got)
			}
		})
	}
}
