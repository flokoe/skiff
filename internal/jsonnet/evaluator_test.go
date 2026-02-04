package jsonnet_test

import (
	"path/filepath"
	"testing"

	"github.com/flokoe/skiff/internal/jsonnet"
)

func TestEvaluate_Simple(t *testing.T) {
	path := filepath.Join("testdata", "simple.jsonnet")
	result, err := jsonnet.Evaluate(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	data, ok := result.(map[string]any)
	if !ok {
		t.Fatal("expected map result")
	}

	ns, ok := data["namespace"].(map[string]any)
	if !ok {
		t.Fatal("expected namespace in result")
	}

	if ns["kind"] != "Namespace" {
		t.Errorf("expected kind=Namespace, got %v", ns["kind"])
	}
}

func TestEvaluate_WithImport(t *testing.T) {
	path := filepath.Join("testdata", "with_import.jsonnet")
	result, err := jsonnet.Evaluate(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	data, ok := result.(map[string]any)
	if !ok {
		t.Fatal("expected map result")
	}

	ns, ok := data["namespace"].(map[string]any)
	if !ok {
		t.Fatal("expected namespace in result")
	}

	metadata, ok := ns["metadata"].(map[string]any)
	if !ok {
		t.Fatal("expected metadata")
	}

	if metadata["name"] != "imported" {
		t.Errorf("expected name=imported, got %v", metadata["name"])
	}
}

func TestEvaluate_SyntaxError(t *testing.T) {
	path := filepath.Join("testdata", "syntax_error.jsonnet")
	_, err := jsonnet.Evaluate(path)
	if err == nil {
		t.Error("expected error for syntax error")
	}
}

func TestEvaluate_NonExistentFile(t *testing.T) {
	path := filepath.Join("testdata", "nonexistent.jsonnet")
	_, err := jsonnet.Evaluate(path)
	if err == nil {
		t.Error("expected error for non-existent file")
	}
}
