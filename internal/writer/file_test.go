package writer

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/flokoe/skiff/internal/k8s"
)

func TestWriteFiles(t *testing.T) {
	tests := []struct {
		name       string
		objects    []k8s.Object
		outputDir  string
		overwrite  bool
		setupFiles []string // files to create before running test
		promptResp bool     // response from mock prompt
		wantPrompt bool     // whether we expect prompt to be called
		wantErr    bool
		wantFiles  []string // files that should exist after
	}{
		{
			name: "write single file",
			objects: []k8s.Object{
				{
					APIVersion: "v1",
					Kind:       "Namespace",
					Name:       "myapp",
					Data: map[string]any{
						"apiVersion": "v1",
						"kind":       "Namespace",
						"metadata": map[string]any{
							"name": "myapp",
						},
					},
				},
			},
			outputDir: ".",
			overwrite: false,
			wantFiles: []string{"namespace-myapp.yaml"},
		},
		{
			name: "write multiple files",
			objects: []k8s.Object{
				{
					APIVersion: "v1",
					Kind:       "Namespace",
					Name:       "myapp",
					Data: map[string]any{
						"apiVersion": "v1",
						"kind":       "Namespace",
						"metadata": map[string]any{
							"name": "myapp",
						},
					},
				},
				{
					APIVersion: "apps/v1",
					Kind:       "Deployment",
					Name:       "frontend",
					Data: map[string]any{
						"apiVersion": "apps/v1",
						"kind":       "Deployment",
						"metadata": map[string]any{
							"name": "frontend",
						},
					},
				},
			},
			outputDir: ".",
			overwrite: false,
			wantFiles: []string{"namespace-myapp.yaml", "deployment-frontend.yaml"},
		},
		{
			name:      "create output directory",
			objects:   []k8s.Object{},
			outputDir: "newdir",
			overwrite: false,
			wantFiles: []string{},
		},
		{
			name: "prompt on existing file - user says yes",
			objects: []k8s.Object{
				{
					APIVersion: "v1",
					Kind:       "Namespace",
					Name:       "myapp",
					Data: map[string]any{
						"apiVersion": "v1",
						"kind":       "Namespace",
						"metadata": map[string]any{
							"name": "myapp",
						},
					},
				},
			},
			outputDir:  ".",
			overwrite:  false,
			setupFiles: []string{"namespace-myapp.yaml"},
			promptResp: true,
			wantPrompt: true,
			wantFiles:  []string{"namespace-myapp.yaml"},
		},
		{
			name: "prompt on existing file - user says no",
			objects: []k8s.Object{
				{
					APIVersion: "v1",
					Kind:       "Namespace",
					Name:       "myapp",
					Data: map[string]any{
						"apiVersion": "v1",
						"kind":       "Namespace",
						"metadata": map[string]any{
							"name": "myapp",
						},
					},
				},
			},
			outputDir:  ".",
			overwrite:  false,
			setupFiles: []string{"namespace-myapp.yaml"},
			promptResp: false,
			wantPrompt: true,
			wantErr:    true,
		},
		{
			name: "overwrite flag skips prompt",
			objects: []k8s.Object{
				{
					APIVersion: "v1",
					Kind:       "Namespace",
					Name:       "myapp",
					Data: map[string]any{
						"apiVersion": "v1",
						"kind":       "Namespace",
						"metadata": map[string]any{
							"name": "myapp",
						},
					},
				},
			},
			outputDir:  ".",
			overwrite:  true,
			setupFiles: []string{"namespace-myapp.yaml"},
			wantPrompt: false,
			wantFiles:  []string{"namespace-myapp.yaml"},
		},
		{
			name:      "no objects",
			objects:   []k8s.Object{},
			outputDir: ".",
			overwrite: false,
			wantFiles: []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			outputDir := filepath.Join(tmpDir, tt.outputDir)

			// Setup existing files
			for _, file := range tt.setupFiles {
				fullPath := filepath.Join(outputDir, file)
				if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil { //nolint:gosec // Test file setup
					t.Fatalf("failed to create directory: %v", err)
				}
				if err := os.WriteFile(fullPath, []byte("existing content"), 0644); err != nil { //nolint:gosec // Test file setup
					t.Fatalf("failed to write file: %v", err)
				}
			}

			// Mock prompt function
			promptCalled := false
			mockPrompt := func(_ []string) (bool, error) {
				promptCalled = true
				return tt.promptResp, nil
			}

			err := WriteFiles(outputDir, tt.objects, tt.overwrite, mockPrompt)

			if (err != nil) != tt.wantErr {
				t.Errorf("WriteFiles() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if promptCalled != tt.wantPrompt {
				t.Errorf("prompt called = %v, want %v", promptCalled, tt.wantPrompt)
			}

			// Check that expected files exist
			for _, file := range tt.wantFiles {
				fullPath := filepath.Join(outputDir, file)
				if _, err := os.Stat(fullPath); os.IsNotExist(err) {
					t.Errorf("expected file %s to exist", file)
				}
			}

			// Check that output directory exists
			if _, err := os.Stat(outputDir); os.IsNotExist(err) {
				t.Errorf("expected output directory %s to exist", outputDir)
			}
		})
	}
}
