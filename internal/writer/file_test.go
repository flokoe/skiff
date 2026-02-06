package writer

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/flokoe/skiff/internal/k8s"
)

func TestWriteFilesCreatesDirAndWrites(t *testing.T) {
	root := t.TempDir()
	outDir := filepath.Join(root, "out")

	objs := []k8s.Object{
		{Kind: "ConfigMap", Name: "Alpha"},
		{Kind: "Namespace", Name: "beta"},
	}

	render := func(obj k8s.Object) ([]byte, error) {
		return []byte("kind: " + obj.Kind + "\n"), nil
	}

	wrote, err := WriteFiles(outDir, objs, render, true, nil)
	if err != nil {
		t.Fatalf("WriteFiles error = %v", err)
	}
	if !wrote {
		t.Fatalf("WriteFiles wrote = false, want true")
	}

	for _, obj := range objs {
		path := filepath.Join(outDir, obj.Filename())
		// #nosec G304 -- reading file from test temp dir.
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("ReadFile error = %v", err)
		}
		if got := string(data); got == "" {
			t.Fatalf("file %s empty", path)
		}
	}
}

func TestWriteFilesPromptDecline(t *testing.T) {
	root := t.TempDir()
	outDir := filepath.Join(root, "out")
	if err := os.MkdirAll(outDir, 0o750); err != nil {
		t.Fatalf("MkdirAll error = %v", err)
	}

	obj := k8s.Object{Kind: "Deployment", Name: "api"}
	existingPath := filepath.Join(outDir, obj.Filename())
	if err := os.WriteFile(existingPath, []byte("old"), 0o600); err != nil {
		t.Fatalf("WriteFile error = %v", err)
	}

	called := false
	prompt := func(conflicts []string) (bool, error) {
		called = true
		if len(conflicts) != 1 || conflicts[0] != obj.Filename() {
			return false, errors.New("unexpected conflicts")
		}
		return false, nil
	}

	render := func(_ k8s.Object) ([]byte, error) {
		return []byte("new"), nil
	}

	wrote, err := WriteFiles(outDir, []k8s.Object{obj}, render, false, prompt)
	if err != nil {
		t.Fatalf("WriteFiles error = %v", err)
	}
	if wrote {
		t.Fatalf("WriteFiles wrote = true, want false")
	}
	if !called {
		t.Fatalf("prompt not called")
	}

	// #nosec G304 -- reading file from test temp dir.
	data, err := os.ReadFile(existingPath)
	if err != nil {
		t.Fatalf("ReadFile error = %v", err)
	}
	if got := string(data); got != "old" {
		t.Fatalf("file content = %q, want %q", got, "old")
	}
}

func TestWriteFilesPromptAccept(t *testing.T) {
	root := t.TempDir()
	outDir := filepath.Join(root, "out")
	if err := os.MkdirAll(outDir, 0o750); err != nil {
		t.Fatalf("MkdirAll error = %v", err)
	}

	obj := k8s.Object{Kind: "Deployment", Name: "api"}
	existingPath := filepath.Join(outDir, obj.Filename())
	if err := os.WriteFile(existingPath, []byte("old"), 0o600); err != nil {
		t.Fatalf("WriteFile error = %v", err)
	}

	prompt := func(_ []string) (bool, error) {
		return true, nil
	}

	render := func(_ k8s.Object) ([]byte, error) {
		return []byte("new"), nil
	}

	wrote, err := WriteFiles(outDir, []k8s.Object{obj}, render, false, prompt)
	if err != nil {
		t.Fatalf("WriteFiles error = %v", err)
	}
	if !wrote {
		t.Fatalf("WriteFiles wrote = false, want true")
	}

	// #nosec G304 -- reading file from test temp dir.
	data, err := os.ReadFile(existingPath)
	if err != nil {
		t.Fatalf("ReadFile error = %v", err)
	}
	if got := string(data); got != "new" {
		t.Fatalf("file content = %q, want %q", got, "new")
	}
}
