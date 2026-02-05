package writer

import (
	"bytes"
	"strings"
	"testing"

	"github.com/flokoe/skiff/internal/k8s"
	"gopkg.in/yaml.v3"
)

func TestWriteStdout(t *testing.T) {
	tests := []struct {
		name    string
		objects []k8s.Object
		wantErr bool
		check   func(t *testing.T, output string)
	}{
		{
			name: "single object",
			objects: []k8s.Object{
				{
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
			},
			wantErr: false,
			check: func(t *testing.T, output string) {
				// Should not have document separator for single object
				if strings.HasPrefix(output, "---") {
					t.Errorf("single object should not start with ---")
				}
				// Should be valid YAML
				var obj map[string]any
				if err := yaml.Unmarshal([]byte(output), &obj); err != nil {
					t.Errorf("invalid YAML: %v", err)
				}
			},
		},
		{
			name: "multiple objects",
			objects: []k8s.Object{
				{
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
				{
					APIVersion: "apps/v1",
					Kind:       "Deployment",
					Name:       "frontend",
					Data: map[string]any{
						"apiVersion": "apps/v1",
						"kind":       "Deployment",
						"metadata": map[string]any{
							"name": "frontend",
						},
					},
				},
			},
			wantErr: false,
			check: func(t *testing.T, output string) {
				// Split by document separator
				docs := strings.Split(output, "---\n")
				// First element should be empty (before first ---)
				if docs[0] != "" {
					t.Errorf("expected empty string before first document separator, got %q", docs[0])
				}
				// Should have 2 documents after splitting (plus the empty one)
				if len(docs) != 3 {
					t.Errorf("expected 3 parts (1 empty + 2 docs), got %d", len(docs))
				}
				// Each document should be valid YAML
				for i := 1; i < len(docs); i++ {
					var obj map[string]any
					if err := yaml.Unmarshal([]byte(docs[i]), &obj); err != nil {
						t.Errorf("document %d is invalid YAML: %v", i, err)
					}
				}
			},
		},
		{
			name:    "no objects",
			objects: []k8s.Object{},
			wantErr: false,
			check: func(t *testing.T, output string) {
				if output != "" {
					t.Errorf("expected empty output for no objects, got %q", output)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			err := WriteStdout(&buf, tt.objects)

			if (err != nil) != tt.wantErr {
				t.Errorf("WriteStdout() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.check != nil {
				tt.check(t, buf.String())
			}
		})
	}
}
