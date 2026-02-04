package writer_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/flokoe/skiff/internal/k8s"
	"github.com/flokoe/skiff/internal/writer"
)

func TestWriteFiles_CreatesFiles(t *testing.T) {
	dir := t.TempDir()
	objects := []*k8s.Object{
		{
			APIVersion: "v1",
			Kind:       "Namespace",
			Name:       "myapp",
			Data: map[string]any{
				"apiVersion": "v1",
				"kind":       "Namespace",
				"metadata":   map[string]any{"name": "myapp"},
			},
		},
	}

	written, err := writer.WriteFiles(dir, objects, true, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(written) != 1 {
		t.Errorf("expected 1 file written, got %d", len(written))
	}

	content, err := os.ReadFile(filepath.Join(dir, "namespace-myapp.yaml")) //nolint:gosec // test file
	if err != nil {
		t.Fatalf("failed to read file: %v", err)
	}

	if !strings.Contains(string(content), "kind: Namespace") {
		t.Error("expected file to contain 'kind: Namespace'")
	}
}

func TestWriteFiles_CreatesOutputDir(t *testing.T) {
	dir := t.TempDir()
	outputDir := filepath.Join(dir, "subdir", "nested")
	objects := []*k8s.Object{
		{
			APIVersion: "v1",
			Kind:       "Namespace",
			Name:       "test",
			Data: map[string]any{
				"apiVersion": "v1",
				"kind":       "Namespace",
				"metadata":   map[string]any{"name": "test"},
			},
		},
	}

	_, err := writer.WriteFiles(outputDir, objects, true, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if _, err := os.Stat(filepath.Join(outputDir, "namespace-test.yaml")); err != nil {
		t.Errorf("file not created: %v", err)
	}
}

func TestWriteFiles_OverwritePrompt_Accepts(t *testing.T) {
	dir := t.TempDir()
	existingFile := filepath.Join(dir, "namespace-myapp.yaml")
	if err := os.WriteFile(existingFile, []byte("old content"), 0o600); err != nil {
		t.Fatal(err)
	}

	objects := []*k8s.Object{
		{
			APIVersion: "v1",
			Kind:       "Namespace",
			Name:       "myapp",
			Data: map[string]any{
				"apiVersion": "v1",
				"kind":       "Namespace",
				"metadata":   map[string]any{"name": "myapp"},
			},
		},
	}

	promptCalled := false
	promptFn := func(_ []string) (bool, error) {
		promptCalled = true
		return true, nil
	}

	_, err := writer.WriteFiles(dir, objects, false, promptFn)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !promptCalled {
		t.Error("expected prompt to be called")
	}

	content, err := os.ReadFile(existingFile) //nolint:gosec // test file
	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(string(content), "old content") {
		t.Error("expected file to be overwritten")
	}
}

func TestWriteFiles_OverwritePrompt_Declines(t *testing.T) {
	dir := t.TempDir()
	existingFile := filepath.Join(dir, "namespace-myapp.yaml")
	if err := os.WriteFile(existingFile, []byte("old content"), 0o600); err != nil {
		t.Fatal(err)
	}

	objects := []*k8s.Object{
		{
			APIVersion: "v1",
			Kind:       "Namespace",
			Name:       "myapp",
			Data: map[string]any{
				"apiVersion": "v1",
				"kind":       "Namespace",
				"metadata":   map[string]any{"name": "myapp"},
			},
		},
	}

	promptFn := func(_ []string) (bool, error) {
		return false, nil
	}

	written, err := writer.WriteFiles(dir, objects, false, promptFn)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(written) != 0 {
		t.Errorf("expected 0 files written when declined, got %d", len(written))
	}

	content, err := os.ReadFile(existingFile) //nolint:gosec // test file
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(string(content), "old content") {
		t.Error("expected file to NOT be overwritten")
	}
}

func TestWriteFiles_OverwriteFlag_SkipsPrompt(t *testing.T) {
	dir := t.TempDir()
	existingFile := filepath.Join(dir, "namespace-myapp.yaml")
	if err := os.WriteFile(existingFile, []byte("old content"), 0o600); err != nil {
		t.Fatal(err)
	}

	objects := []*k8s.Object{
		{
			APIVersion: "v1",
			Kind:       "Namespace",
			Name:       "myapp",
			Data: map[string]any{
				"apiVersion": "v1",
				"kind":       "Namespace",
				"metadata":   map[string]any{"name": "myapp"},
			},
		},
	}

	promptCalled := false
	promptFn := func(_ []string) (bool, error) {
		promptCalled = true
		return false, nil
	}

	_, err := writer.WriteFiles(dir, objects, true, promptFn)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if promptCalled {
		t.Error("prompt should not be called when overwrite=true")
	}
}

func TestWriteFiles_EmptyObjects(t *testing.T) {
	dir := t.TempDir()

	written, err := writer.WriteFiles(dir, []*k8s.Object{}, true, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(written) != 0 {
		t.Errorf("expected 0 files, got %d", len(written))
	}
}

func TestWriteFiles_NoConflicts_SkipsPrompt(t *testing.T) {
	dir := t.TempDir()
	objects := []*k8s.Object{
		{
			APIVersion: "v1",
			Kind:       "Namespace",
			Name:       "myapp",
			Data: map[string]any{
				"apiVersion": "v1",
				"kind":       "Namespace",
				"metadata":   map[string]any{"name": "myapp"},
			},
		},
	}

	promptCalled := false
	promptFn := func(_ []string) (bool, error) {
		promptCalled = true
		return true, nil
	}

	_, err := writer.WriteFiles(dir, objects, false, promptFn)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if promptCalled {
		t.Error("prompt should not be called when no files exist")
	}
}
