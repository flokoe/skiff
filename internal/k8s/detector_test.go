package k8s_test

import (
	"testing"

	"github.com/flokoe/skiff/internal/k8s"
)

func TestIsValidK8sObject(t *testing.T) {
	tests := []struct {
		name     string
		data     map[string]any
		expected bool
	}{
		{
			name: "valid object",
			data: map[string]any{
				"apiVersion": "v1",
				"kind":       "Namespace",
				"metadata":   map[string]any{"name": "test"},
			},
			expected: true,
		},
		{
			name: "missing apiVersion",
			data: map[string]any{
				"kind":     "Namespace",
				"metadata": map[string]any{"name": "test"},
			},
			expected: false,
		},
		{
			name: "missing kind",
			data: map[string]any{
				"apiVersion": "v1",
				"metadata":   map[string]any{"name": "test"},
			},
			expected: false,
		},
		{
			name: "missing metadata",
			data: map[string]any{
				"apiVersion": "v1",
				"kind":       "Namespace",
			},
			expected: false,
		},
		{
			name: "missing metadata.name",
			data: map[string]any{
				"apiVersion": "v1",
				"kind":       "Namespace",
				"metadata":   map[string]any{"labels": map[string]any{}},
			},
			expected: false,
		},
		{
			name: "apiVersion not string",
			data: map[string]any{
				"apiVersion": 123,
				"kind":       "Namespace",
				"metadata":   map[string]any{"name": "test"},
			},
			expected: false,
		},
		{
			name: "kind not string",
			data: map[string]any{
				"apiVersion": "v1",
				"kind":       123,
				"metadata":   map[string]any{"name": "test"},
			},
			expected: false,
		},
		{
			name: "metadata.name not string",
			data: map[string]any{
				"apiVersion": "v1",
				"kind":       "Namespace",
				"metadata":   map[string]any{"name": 123},
			},
			expected: false,
		},
		{
			name: "metadata not map",
			data: map[string]any{
				"apiVersion": "v1",
				"kind":       "Namespace",
				"metadata":   "not-a-map",
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := k8s.IsValidK8sObject(tt.data)
			if got != tt.expected {
				t.Errorf("IsValidK8sObject() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestExtract(t *testing.T) {
	tests := []struct {
		name          string
		data          any
		expectedCount int
		expectedNames []string
		expectError   bool
	}{
		{
			name: "single object at root",
			data: map[string]any{
				"apiVersion": "v1",
				"kind":       "Namespace",
				"metadata":   map[string]any{"name": "myns"},
			},
			expectedCount: 1,
			expectedNames: []string{"Namespace/myns"},
		},
		{
			name: "nested objects in map",
			data: map[string]any{
				"namespace": map[string]any{
					"apiVersion": "v1",
					"kind":       "Namespace",
					"metadata":   map[string]any{"name": "myapp"},
				},
				"configmap": map[string]any{
					"apiVersion": "v1",
					"kind":       "ConfigMap",
					"metadata":   map[string]any{"name": "config"},
				},
			},
			expectedCount: 2,
			expectedNames: []string{"ConfigMap/config", "Namespace/myapp"},
		},
		{
			name: "objects in array",
			data: map[string]any{
				"deployments": []any{
					map[string]any{
						"apiVersion": "apps/v1",
						"kind":       "Deployment",
						"metadata":   map[string]any{"name": "frontend"},
					},
					map[string]any{
						"apiVersion": "apps/v1",
						"kind":       "Deployment",
						"metadata":   map[string]any{"name": "backend"},
					},
				},
			},
			expectedCount: 2,
			expectedNames: []string{"Deployment/backend", "Deployment/frontend"},
		},
		{
			name: "mixed nesting",
			data: map[string]any{
				"namespace": map[string]any{
					"apiVersion": "v1",
					"kind":       "Namespace",
					"metadata":   map[string]any{"name": "myapp"},
				},
				"deployments": []any{
					map[string]any{
						"apiVersion": "apps/v1",
						"kind":       "Deployment",
						"metadata":   map[string]any{"name": "frontend"},
						"spec":       map[string]any{"replicas": 2},
					},
				},
			},
			expectedCount: 2,
			expectedNames: []string{"Deployment/frontend", "Namespace/myapp"},
		},
		{
			name: "ignores invalid objects",
			data: map[string]any{
				"valid": map[string]any{
					"apiVersion": "v1",
					"kind":       "Namespace",
					"metadata":   map[string]any{"name": "test"},
				},
				"invalid": map[string]any{
					"kind": "Namespace",
				},
			},
			expectedCount: 1,
			expectedNames: []string{"Namespace/test"},
		},
		{
			name:          "primitive value returns empty",
			data:          "just a string",
			expectedCount: 0,
			expectedNames: []string{},
		},
		{
			name:          "nil returns empty",
			data:          nil,
			expectedCount: 0,
			expectedNames: []string{},
		},
		{
			name:          "empty map returns empty",
			data:          map[string]any{},
			expectedCount: 0,
			expectedNames: []string{},
		},
		{
			name: "deeply nested",
			data: map[string]any{
				"level1": map[string]any{
					"level2": map[string]any{
						"level3": []any{
							map[string]any{
								"apiVersion": "v1",
								"kind":       "Secret",
								"metadata":   map[string]any{"name": "deep"},
							},
						},
					},
				},
			},
			expectedCount: 1,
			expectedNames: []string{"Secret/deep"},
		},
		{
			name: "duplicate kind/name causes error",
			data: map[string]any{
				"first": map[string]any{
					"apiVersion": "v1",
					"kind":       "Namespace",
					"metadata":   map[string]any{"name": "dup"},
				},
				"second": map[string]any{
					"apiVersion": "v1",
					"kind":       "Namespace",
					"metadata":   map[string]any{"name": "dup"},
				},
			},
			expectError: true,
		},
		{
			name: "sorted by kind then name",
			data: map[string]any{
				"z": map[string]any{
					"apiVersion": "v1",
					"kind":       "Namespace",
					"metadata":   map[string]any{"name": "zns"},
				},
				"a": map[string]any{
					"apiVersion": "v1",
					"kind":       "ConfigMap",
					"metadata":   map[string]any{"name": "acm"},
				},
				"b": map[string]any{
					"apiVersion": "v1",
					"kind":       "Namespace",
					"metadata":   map[string]any{"name": "ans"},
				},
			},
			expectedCount: 3,
			expectedNames: []string{"ConfigMap/acm", "Namespace/ans", "Namespace/zns"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			objects, err := k8s.Extract(tt.data)
			if tt.expectError {
				if err == nil {
					t.Error("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}
			if len(objects) != tt.expectedCount {
				t.Errorf("got %d objects, want %d", len(objects), tt.expectedCount)
			}
			for i, obj := range objects {
				if i < len(tt.expectedNames) && obj.DisplayName() != tt.expectedNames[i] {
					t.Errorf("object[%d] = %q, want %q", i, obj.DisplayName(), tt.expectedNames[i])
				}
			}
		})
	}
}
