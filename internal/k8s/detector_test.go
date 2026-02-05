package k8s

import (
	"testing"
)

func TestIsValidK8sObject(t *testing.T) {
	tests := []struct {
		name string
		data map[string]any
		want bool
	}{
		{
			name: "valid object with all required fields",
			data: map[string]any{
				"apiVersion": "v1",
				"kind":       "Namespace",
				"metadata": map[string]any{
					"name": "myapp",
				},
			},
			want: true,
		},
		{
			name: "missing apiVersion",
			data: map[string]any{
				"kind": "Namespace",
				"metadata": map[string]any{
					"name": "myapp",
				},
			},
			want: false,
		},
		{
			name: "missing kind",
			data: map[string]any{
				"apiVersion": "v1",
				"metadata": map[string]any{
					"name": "myapp",
				},
			},
			want: false,
		},
		{
			name: "missing metadata",
			data: map[string]any{
				"apiVersion": "v1",
				"kind":       "Namespace",
			},
			want: false,
		},
		{
			name: "missing metadata.name",
			data: map[string]any{
				"apiVersion": "v1",
				"kind":       "Namespace",
				"metadata":   map[string]any{},
			},
			want: false,
		},
		{
			name: "apiVersion not a string",
			data: map[string]any{
				"apiVersion": 123,
				"kind":       "Namespace",
				"metadata": map[string]any{
					"name": "myapp",
				},
			},
			want: false,
		},
		{
			name: "kind not a string",
			data: map[string]any{
				"apiVersion": "v1",
				"kind":       123,
				"metadata": map[string]any{
					"name": "myapp",
				},
			},
			want: false,
		},
		{
			name: "metadata.name not a string",
			data: map[string]any{
				"apiVersion": "v1",
				"kind":       "Namespace",
				"metadata": map[string]any{
					"name": 123,
				},
			},
			want: false,
		},
		{
			name: "metadata not a map",
			data: map[string]any{
				"apiVersion": "v1",
				"kind":       "Namespace",
				"metadata":   "not a map",
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isValidK8sObject(tt.data)
			if got != tt.want {
				t.Errorf("isValidK8sObject() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestExtract(t *testing.T) {
	tests := []struct {
		name    string
		data    any
		want    []Object
		wantErr bool
		errMsg  string
	}{
		{
			name: "single object at root",
			data: map[string]any{
				"apiVersion": "v1",
				"kind":       "Namespace",
				"metadata": map[string]any{
					"name": "myapp",
				},
			},
			want: []Object{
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
		},
		{
			name: "nested objects in map",
			data: map[string]any{
				"namespace": map[string]any{
					"apiVersion": "v1",
					"kind":       "Namespace",
					"metadata": map[string]any{
						"name": "myapp",
					},
				},
				"deployment": map[string]any{
					"apiVersion": "apps/v1",
					"kind":       "Deployment",
					"metadata": map[string]any{
						"name": "frontend",
					},
				},
			},
			want: []Object{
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
		},
		{
			name: "objects in array",
			data: []any{
				map[string]any{
					"apiVersion": "v1",
					"kind":       "Namespace",
					"metadata": map[string]any{
						"name": "myapp",
					},
				},
				map[string]any{
					"apiVersion": "apps/v1",
					"kind":       "Deployment",
					"metadata": map[string]any{
						"name": "frontend",
					},
				},
			},
			want: []Object{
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
		},
		{
			name: "deeply nested structure",
			data: map[string]any{
				"resources": map[string]any{
					"deployments": []any{
						map[string]any{
							"apiVersion": "apps/v1",
							"kind":       "Deployment",
							"metadata": map[string]any{
								"name": "backend",
							},
						},
					},
				},
			},
			want: []Object{
				{
					APIVersion: "apps/v1",
					Kind:       "Deployment",
					Name:       "backend",
					Data: map[string]any{
						"apiVersion": "apps/v1",
						"kind":       "Deployment",
						"metadata": map[string]any{
							"name": "backend",
						},
					},
				},
			},
		},
		{
			name: "ignores invalid objects",
			data: map[string]any{
				"valid": map[string]any{
					"apiVersion": "v1",
					"kind":       "Namespace",
					"metadata": map[string]any{
						"name": "myapp",
					},
				},
				"invalid": map[string]any{
					"apiVersion": "v1",
					"kind":       "Namespace",
					// missing metadata.name
					"metadata": map[string]any{},
				},
			},
			want: []Object{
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
		},
		{
			name: "handles primitives without panicking",
			data: map[string]any{
				"string":  "value",
				"number":  123,
				"boolean": true,
				"valid": map[string]any{
					"apiVersion": "v1",
					"kind":       "Namespace",
					"metadata": map[string]any{
						"name": "myapp",
					},
				},
			},
			want: []Object{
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
		},
		{
			name: "no objects found",
			data: map[string]any{
				"config": "value",
				"settings": map[string]any{
					"key": "value",
				},
			},
			want: []Object{},
		},
		{
			name: "duplicate kind/name",
			data: map[string]any{
				"first": map[string]any{
					"apiVersion": "v1",
					"kind":       "Namespace",
					"metadata": map[string]any{
						"name": "myapp",
					},
				},
				"second": map[string]any{
					"apiVersion": "v1",
					"kind":       "Namespace",
					"metadata": map[string]any{
						"name": "myapp",
					},
				},
			},
			wantErr: true,
			errMsg:  "duplicate object: Namespace/myapp",
		},
		{
			name: "sorted by kind then name",
			data: map[string]any{
				"dep1": map[string]any{
					"apiVersion": "apps/v1",
					"kind":       "Deployment",
					"metadata": map[string]any{
						"name": "zebra",
					},
				},
				"dep2": map[string]any{
					"apiVersion": "apps/v1",
					"kind":       "Deployment",
					"metadata": map[string]any{
						"name": "alpha",
					},
				},
				"ns": map[string]any{
					"apiVersion": "v1",
					"kind":       "Namespace",
					"metadata": map[string]any{
						"name": "myapp",
					},
				},
			},
			want: []Object{
				{
					APIVersion: "apps/v1",
					Kind:       "Deployment",
					Name:       "alpha",
					Data: map[string]any{
						"apiVersion": "apps/v1",
						"kind":       "Deployment",
						"metadata": map[string]any{
							"name": "alpha",
						},
					},
				},
				{
					APIVersion: "apps/v1",
					Kind:       "Deployment",
					Name:       "zebra",
					Data: map[string]any{
						"apiVersion": "apps/v1",
						"kind":       "Deployment",
						"metadata": map[string]any{
							"name": "zebra",
						},
					},
				},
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
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Extract(tt.data)
			if tt.wantErr {
				if err == nil {
					t.Errorf("Extract() expected error but got none")
					return
				}
				if tt.errMsg != "" && err.Error() != tt.errMsg {
					t.Errorf("Extract() error = %q, want %q", err.Error(), tt.errMsg)
				}
				return
			}
			if err != nil {
				t.Errorf("Extract() unexpected error: %v", err)
				return
			}
			if len(got) != len(tt.want) {
				t.Errorf("Extract() got %d objects, want %d", len(got), len(tt.want))
				return
			}
			for i := range got {
				if got[i].APIVersion != tt.want[i].APIVersion {
					t.Errorf("Object[%d].APIVersion = %q, want %q", i, got[i].APIVersion, tt.want[i].APIVersion)
				}
				if got[i].Kind != tt.want[i].Kind {
					t.Errorf("Object[%d].Kind = %q, want %q", i, got[i].Kind, tt.want[i].Kind)
				}
				if got[i].Name != tt.want[i].Name {
					t.Errorf("Object[%d].Name = %q, want %q", i, got[i].Name, tt.want[i].Name)
				}
			}
		})
	}
}
