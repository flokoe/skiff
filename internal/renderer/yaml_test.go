package renderer

import (
	"strings"
	"testing"

	"github.com/flokoe/skiff/internal/k8s"
	"gopkg.in/yaml.v3"
)

func TestRender(t *testing.T) {
	tests := []struct {
		name    string
		obj     k8s.Object
		wantErr bool
	}{
		{
			name: "simple namespace",
			obj: k8s.Object{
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
			},
			wantErr: false,
		},
		{
			name: "deployment with nested spec",
			obj: k8s.Object{
				APIVersion: "apps/v1",
				Kind:       "Deployment",
				Name:       "frontend",
				Data: map[string]any{
					"apiVersion": "apps/v1",
					"kind":       "Deployment",
					"metadata": map[string]any{
						"name": "frontend",
					},
					"spec": map[string]any{
						"replicas": 2,
						"selector": map[string]any{
							"matchLabels": map[string]any{
								"app": "frontend",
							},
						},
					},
				},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Render(tt.obj)
			if (err != nil) != tt.wantErr {
				t.Errorf("Render() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr {
				return
			}

			// Verify output is valid YAML
			var decoded map[string]any
			if err := yaml.Unmarshal(got, &decoded); err != nil {
				t.Errorf("Render() produced invalid YAML: %v", err)
				return
			}

			// Verify key fields are present
			if decoded["apiVersion"] != tt.obj.APIVersion {
				t.Errorf("Render() apiVersion = %v, want %v", decoded["apiVersion"], tt.obj.APIVersion)
			}
			if decoded["kind"] != tt.obj.Kind {
				t.Errorf("Render() kind = %v, want %v", decoded["kind"], tt.obj.Kind)
			}

			// Verify metadata.name
			metadata, ok := decoded["metadata"].(map[string]any)
			if !ok {
				t.Errorf("Render() metadata is not a map")
				return
			}
			if metadata["name"] != tt.obj.Name {
				t.Errorf("Render() metadata.name = %v, want %v", metadata["name"], tt.obj.Name)
			}

			// Verify output doesn't have document separator
			if strings.HasPrefix(string(got), "---") {
				t.Errorf("Render() should not include document separator")
			}
		})
	}
}
