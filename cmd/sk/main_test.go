package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMain_ShowMode(t *testing.T) {
	testdata := t.TempDir()
	writeFile(t, filepath.Join(testdata, "test.jsonnet"), `{
		ns: {
			apiVersion: "v1",
			kind: "Namespace",
			metadata: { name: "test" },
		},
	}`)

	var stdout, stderr bytes.Buffer
	code := run([]string{"--show", filepath.Join(testdata, "test.jsonnet")}, &stdout, &stderr)

	if code != 0 {
		t.Errorf("expected exit code 0, got %d: %s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "kind: Namespace") {
		t.Error("expected YAML output")
	}
}

func TestMain_FileMode(t *testing.T) {
	testdata := t.TempDir()
	writeFile(t, filepath.Join(testdata, "test.jsonnet"), `{
		ns: {
			apiVersion: "v1",
			kind: "Namespace",
			metadata: { name: "test" },
		},
	}`)

	var stdout, stderr bytes.Buffer
	code := run([]string{"--overwrite", filepath.Join(testdata, "test.jsonnet"), testdata}, &stdout, &stderr)

	if code != 0 {
		t.Errorf("expected exit code 0, got %d: %s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "Namespace/test") {
		t.Error("expected resource list output")
	}

	if _, err := os.Stat(filepath.Join(testdata, "namespace-test.yaml")); err != nil {
		t.Error("expected file to be created")
	}
}

func TestMain_InvalidArgs(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"a", "b", "c"}, &stdout, &stderr)

	if code != 1 {
		t.Errorf("expected exit code 1, got %d", code)
	}
	if !strings.Contains(stderr.String(), "too many arguments") {
		t.Errorf("expected error message, got: %s", stderr.String())
	}
}

func TestMain_HelpFlag(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"-help"}, &stdout, &stderr)

	if code != 0 {
		t.Errorf("expected exit code 0, got %d", code)
	}
	if !strings.Contains(stderr.String(), "Usage: sk") {
		t.Error("expected usage output")
	}
}

func TestMain_FileNotFound(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"/nonexistent/file.jsonnet"}, &stdout, &stderr)

	if code != 1 {
		t.Errorf("expected exit code 1, got %d", code)
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}
