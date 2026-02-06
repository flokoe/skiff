package renderer

import (
	"reflect"
	"testing"

	"github.com/flokoe/skiff/internal/k8s"
	"gopkg.in/yaml.v3"
)

func TestRenderYAML(t *testing.T) {
	data := map[string]any{
		"apiVersion": "v1",
		"kind":       "ConfigMap",
		"metadata": map[string]any{
			"name": "app",
		},
		"data": map[string]any{
			"key": "value",
		},
	}
	obj := k8s.Object{APIVersion: "v1", Kind: "ConfigMap", Name: "app", Data: data}

	out, err := Render(obj)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	var decoded map[string]any
	if err := yaml.Unmarshal(out, &decoded); err != nil {
		t.Fatalf("yaml.Unmarshal error = %v", err)
	}

	if !reflect.DeepEqual(decoded, data) {
		t.Fatalf("decoded YAML = %#v, want %#v", decoded, data)
	}
}
