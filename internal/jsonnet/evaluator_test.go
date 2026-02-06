package jsonnet

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestEvaluateFileDoesNotExist(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "missing.jsonnet")
	if _, err := Evaluate(path); err == nil {
		t.Error("expected error for non-existent file")
	}
}

func TestEvaluateFileSyntaxError(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.jsonnet")
	if err := os.WriteFile(path, []byte("{ foo: "), 0o600); err != nil {
		t.Fatalf("WriteFile error = %v", err)
	}

	if _, err := Evaluate(path); err == nil {
		t.Error("expected error for syntax error")
	}
}

func TestEvaluateSuccess(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "good.jsonnet")
	if err := os.WriteFile(path, []byte("{ foo: 'bar', baz: 42 }"), 0o600); err != nil {
		t.Fatalf("WriteFile error = %v", err)
	}

	result, err := Evaluate(path)
	if err != nil {
		t.Fatalf("Failed Evaluate error = %v", err)
	}

	expected := map[string]any{
		"foo": "bar",
		"baz": 42,
	}

	if reflect.DeepEqual(result, expected) {
		t.Errorf("Evaluate() = %v, want %v", result, expected)
	}
}
