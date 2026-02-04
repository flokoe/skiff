package app_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/flokoe/skiff/internal/app"
	"github.com/flokoe/skiff/internal/config"
)

func TestRun_ShowMode(t *testing.T) {
	testdata := setupTestdata(t)
	writeFile(t, filepath.Join(testdata, "simple.jsonnet"), `{
		ns: {
			apiVersion: "v1",
			kind: "Namespace",
			metadata: { name: "test" },
		},
	}`)

	var stdout bytes.Buffer
	cfg := &config.Config{
		InputFile: filepath.Join(testdata, "simple.jsonnet"),
		OutputDir: testdata,
		ShowOnly:  true,
	}

	err := app.Run(cfg, &stdout, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := stdout.String()
	if !strings.Contains(output, "---") {
		t.Error("expected YAML document separator")
	}
	if !strings.Contains(output, "kind: Namespace") {
		t.Error("expected 'kind: Namespace' in output")
	}
	if strings.Contains(output, "Namespace/test") {
		t.Error("resource list should not be in show mode output")
	}
}

func TestRun_FileMode(t *testing.T) {
	testdata := setupTestdata(t)
	writeFile(t, filepath.Join(testdata, "simple.jsonnet"), `{
		ns: {
			apiVersion: "v1",
			kind: "Namespace",
			metadata: { name: "test" },
		},
	}`)

	var stdout bytes.Buffer
	cfg := &config.Config{
		InputFile: filepath.Join(testdata, "simple.jsonnet"),
		OutputDir: testdata,
		Overwrite: true,
	}

	err := app.Run(cfg, &stdout, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := stdout.String()
	if !strings.Contains(output, "Namespace/test") {
		t.Error("expected resource list in output")
	}

	content, err := os.ReadFile(filepath.Join(testdata, "namespace-test.yaml")) //nolint:gosec // test
	if err != nil {
		t.Fatalf("file not created: %v", err)
	}
	if !strings.Contains(string(content), "kind: Namespace") {
		t.Error("expected YAML content in file")
	}
}

func TestRun_NoObjects(t *testing.T) {
	testdata := setupTestdata(t)
	writeFile(t, filepath.Join(testdata, "empty.jsonnet"), `{}`)

	var stdout bytes.Buffer
	cfg := &config.Config{
		InputFile: filepath.Join(testdata, "empty.jsonnet"),
		OutputDir: testdata,
		Overwrite: true,
	}

	err := app.Run(cfg, &stdout, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if stdout.Len() != 0 {
		t.Errorf("expected empty output, got %q", stdout.String())
	}
}

func TestRun_MultipleObjects_Sorted(t *testing.T) {
	testdata := setupTestdata(t)
	writeFile(t, filepath.Join(testdata, "multi.jsonnet"), `{
		z: {
			apiVersion: "v1",
			kind: "Namespace",
			metadata: { name: "zns" },
		},
		a: {
			apiVersion: "v1",
			kind: "ConfigMap",
			metadata: { name: "acm" },
		},
	}`)

	var stdout bytes.Buffer
	cfg := &config.Config{
		InputFile: filepath.Join(testdata, "multi.jsonnet"),
		OutputDir: testdata,
		Overwrite: true,
	}

	err := app.Run(cfg, &stdout, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := stdout.String()
	cmIndex := strings.Index(output, "ConfigMap/acm")
	nsIndex := strings.Index(output, "Namespace/zns")
	if cmIndex == -1 || nsIndex == -1 {
		t.Errorf("expected both resources, got: %s", output)
	}
	if cmIndex > nsIndex {
		t.Error("expected ConfigMap to come before Namespace (sorted by kind)")
	}
}

func TestRun_FileNotFound(t *testing.T) {
	var stdout bytes.Buffer
	cfg := &config.Config{
		InputFile: "/nonexistent/file.jsonnet",
		OutputDir: "/tmp",
	}

	err := app.Run(cfg, &stdout, nil)
	if err == nil {
		t.Error("expected error for nonexistent file")
	}
}

func TestRun_DuplicateObjects(t *testing.T) {
	testdata := setupTestdata(t)
	writeFile(t, filepath.Join(testdata, "dup.jsonnet"), `{
		a: {
			apiVersion: "v1",
			kind: "Namespace",
			metadata: { name: "dup" },
		},
		b: {
			apiVersion: "v1",
			kind: "Namespace",
			metadata: { name: "dup" },
		},
	}`)

	var stdout bytes.Buffer
	cfg := &config.Config{
		InputFile: filepath.Join(testdata, "dup.jsonnet"),
		OutputDir: testdata,
	}

	err := app.Run(cfg, &stdout, nil)
	if err == nil {
		t.Error("expected error for duplicate objects")
	}
}

func setupTestdata(t *testing.T) string {
	t.Helper()
	return t.TempDir()
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}
