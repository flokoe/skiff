package writer_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/flokoe/skiff/internal/k8s"
	"github.com/flokoe/skiff/internal/writer"
)

func TestWriteStdout_SingleObject(t *testing.T) {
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

	var buf bytes.Buffer
	err := writer.WriteStdout(&buf, objects)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "apiVersion: v1") {
		t.Error("expected output to contain 'apiVersion: v1'")
	}
	if !strings.Contains(output, "kind: Namespace") {
		t.Error("expected output to contain 'kind: Namespace'")
	}
}

func TestWriteStdout_MultipleObjects(t *testing.T) {
	objects := []*k8s.Object{
		{
			APIVersion: "v1",
			Kind:       "ConfigMap",
			Name:       "config",
			Data: map[string]any{
				"apiVersion": "v1",
				"kind":       "ConfigMap",
				"metadata":   map[string]any{"name": "config"},
			},
		},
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

	var buf bytes.Buffer
	err := writer.WriteStdout(&buf, objects)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := buf.String()

	separatorCount := strings.Count(output, "---")
	if separatorCount != 2 {
		t.Errorf("expected 2 separators, got %d", separatorCount)
	}

	if !strings.HasPrefix(output, "---\n") {
		t.Error("expected output to start with ---")
	}
}

func TestWriteStdout_EmptyObjects(t *testing.T) {
	var buf bytes.Buffer
	err := writer.WriteStdout(&buf, []*k8s.Object{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if buf.Len() != 0 {
		t.Errorf("expected empty output, got %q", buf.String())
	}
}
