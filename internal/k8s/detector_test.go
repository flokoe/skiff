package k8s

import (
	"strings"
	"testing"
)

func TestExtractFindsNestedObjects(t *testing.T) {
	input := map[string]any{
		"items": []any{
			map[string]any{
				"apiVersion": "v1",
				"kind":       "Namespace",
				"metadata": map[string]any{
					"name": "alpha",
				},
			},
		},
		"child": map[string]any{
			"wrapped": map[string]any{
				"apiVersion": "apps/v1",
				"kind":       "Deployment",
				"metadata": map[string]any{
					"name": "web",
				},
			},
		},
	}

	objects, err := Extract(input)
	if err != nil {
		t.Fatalf("Extract() error = %v", err)
	}
	if len(objects) != 2 {
		t.Fatalf("Extract() len = %d, want 2", len(objects))
	}
	if got, want := objects[0].DisplayName(), "Deployment/web"; got != want {
		t.Fatalf("objects[0] = %q, want %q", got, want)
	}
	if got, want := objects[1].DisplayName(), "Namespace/alpha"; got != want {
		t.Fatalf("objects[1] = %q, want %q", got, want)
	}
}

func TestExtractIgnoresInvalidObjects(t *testing.T) {
	input := []any{
		map[string]any{
			"apiVersion": "v1",
			"kind":       "ConfigMap",
			"metadata":   map[string]any{},
		},
		map[string]any{
			"apiVersion": "v1",
			"kind":       "ConfigMap",
			"metadata": map[string]any{
				"name": "valid",
			},
		},
	}

	objects, err := Extract(input)
	if err != nil {
		t.Fatalf("Extract() error = %v", err)
	}
	if len(objects) != 1 {
		t.Fatalf("Extract() len = %d, want 1", len(objects))
	}
	if got, want := objects[0].DisplayName(), "ConfigMap/valid"; got != want {
		t.Fatalf("objects[0] = %q, want %q", got, want)
	}
}

func TestExtractHandlesPrimitives(t *testing.T) {
	input := []any{1, "x", true, nil}
	objects, err := Extract(input)
	if err != nil {
		t.Fatalf("Extract() error = %v", err)
	}
	if len(objects) != 0 {
		t.Fatalf("Extract() len = %d, want 0", len(objects))
	}
}

func TestExtractSortedByKindAndName(t *testing.T) {
	input := []any{
		map[string]any{
			"apiVersion": "v1",
			"kind":       "Beta",
			"metadata": map[string]any{
				"name": "a",
			},
		},
		map[string]any{
			"apiVersion": "v1",
			"kind":       "Alpha",
			"metadata": map[string]any{
				"name": "z",
			},
		},
	}

	objects, err := Extract(input)
	if err != nil {
		t.Fatalf("Extract() error = %v", err)
	}
	if got, want := objects[0].DisplayName(), "Alpha/z"; got != want {
		t.Fatalf("objects[0] = %q, want %q", got, want)
	}
	if got, want := objects[1].DisplayName(), "Beta/a"; got != want {
		t.Fatalf("objects[1] = %q, want %q", got, want)
	}
}

func TestExtractDuplicateCollision(t *testing.T) {
	input := []any{
		map[string]any{
			"apiVersion": "apps/v1",
			"kind":       "Deployment",
			"metadata": map[string]any{
				"name": "frontend",
			},
		},
		map[string]any{
			"apiVersion": "apps/v1",
			"kind":       "Deployment",
			"metadata": map[string]any{
				"name": "frontend",
			},
		},
	}

	_, err := Extract(input)
	if err == nil {
		t.Fatalf("Extract() error = nil, want duplicate error")
	}
	if got := err.Error(); !strings.Contains(got, "Deployment/frontend") {
		t.Fatalf("error = %q, want collision to mention Deployment/frontend", got)
	}
}
