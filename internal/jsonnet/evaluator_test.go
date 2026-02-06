package jsonnet

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEvaluateFileSupportsRelativeImports(t *testing.T) {
	dir := t.TempDir()
	libPath := filepath.Join(dir, "lib.libsonnet")
	mainPath := filepath.Join(dir, "main.jsonnet")

	libContent := "{ obj: { apiVersion: 'v1', kind: 'Namespace', metadata: { name: 'demo' } } }"
	mainContent := "local lib = import 'lib.libsonnet'; { obj: lib.obj }"

	if err := os.WriteFile(libPath, []byte(libContent), 0o600); err != nil {
		t.Fatalf("WriteFile lib error = %v", err)
	}
	if err := os.WriteFile(mainPath, []byte(mainContent), 0o600); err != nil {
		t.Fatalf("WriteFile main error = %v", err)
	}

	result, err := EvaluateFile(mainPath)
	if err != nil {
		t.Fatalf("EvaluateFile error = %v", err)
	}

	root, ok := result.(map[string]any)
	if !ok {
		t.Fatalf("result type = %T, want map[string]any", result)
	}
	obj, ok := root["obj"].(map[string]any)
	if !ok {
		t.Fatalf("root.obj type = %T, want map[string]any", root["obj"])
	}
	if got, want := obj["kind"], "Namespace"; got != want {
		t.Fatalf("obj.kind = %v, want %v", got, want)
	}
}

func TestEvaluateFileSyntaxError(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.jsonnet")
	if err := os.WriteFile(path, []byte("{ foo: "), 0o600); err != nil {
		t.Fatalf("WriteFile error = %v", err)
	}

	if _, err := EvaluateFile(path); err == nil {
		t.Fatalf("EvaluateFile error = nil, want syntax error")
	}
}

func TestEvaluateFileMissingFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "missing.jsonnet")
	if _, err := EvaluateFile(path); err == nil {
		t.Fatalf("EvaluateFile error = nil, want missing file error")
	}
}
