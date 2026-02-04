package renderer_test

import (
	"strings"
	"testing"

	"github.com/flokoe/skiff/internal/k8s"
	"github.com/flokoe/skiff/internal/renderer"
)

func TestRender(t *testing.T) {
	obj := &k8s.Object{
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
	}

	result, err := renderer.Render(obj)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	yaml := string(result)

	if !strings.Contains(yaml, "apiVersion: v1") {
		t.Error("expected yaml to contain 'apiVersion: v1'")
	}
	if !strings.Contains(yaml, "kind: Namespace") {
		t.Error("expected yaml to contain 'kind: Namespace'")
	}
	if !strings.Contains(yaml, "name: myapp") {
		t.Error("expected yaml to contain 'name: myapp'")
	}
}

func TestRender_ComplexObject(t *testing.T) {
	obj := &k8s.Object{
		APIVersion: "apps/v1",
		Kind:       "Deployment",
		Name:       "frontend",
		Data: map[string]any{
			"apiVersion": "apps/v1",
			"kind":       "Deployment",
			"metadata": map[string]any{
				"name": "frontend",
				"labels": map[string]any{
					"app": "frontend",
				},
			},
			"spec": map[string]any{
				"replicas": 3,
				"selector": map[string]any{
					"matchLabels": map[string]any{
						"app": "frontend",
					},
				},
			},
		},
	}

	result, err := renderer.Render(obj)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	yaml := string(result)

	if !strings.Contains(yaml, "replicas: 3") {
		t.Error("expected yaml to contain 'replicas: 3'")
	}
	if !strings.Contains(yaml, "app: frontend") {
		t.Error("expected yaml to contain 'app: frontend'")
	}
}

func TestRender_NilData(t *testing.T) {
	obj := &k8s.Object{
		APIVersion: "v1",
		Kind:       "Namespace",
		Name:       "test",
		Data:       nil,
	}

	_, err := renderer.Render(obj)
	if err == nil {
		t.Error("expected error for nil data")
	}
}
