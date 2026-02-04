package k8s_test

import (
	"testing"

	"github.com/flokoe/skiff/internal/k8s"
)

func TestObject_Filename(t *testing.T) {
	tests := []struct {
		name     string
		obj      k8s.Object
		expected string
	}{
		{
			name: "simple deployment",
			obj: k8s.Object{
				Kind: "Deployment",
				Name: "frontend",
			},
			expected: "deployment-frontend.yaml",
		},
		{
			name: "namespace",
			obj: k8s.Object{
				Kind: "Namespace",
				Name: "myapp",
			},
			expected: "namespace-myapp.yaml",
		},
		{
			name: "mixed case kind and name",
			obj: k8s.Object{
				Kind: "ConfigMap",
				Name: "MyConfig",
			},
			expected: "configmap-myconfig.yaml",
		},
		{
			name: "already lowercase",
			obj: k8s.Object{
				Kind: "service",
				Name: "api",
			},
			expected: "service-api.yaml",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.obj.Filename()
			if got != tt.expected {
				t.Errorf("Filename() = %q, want %q", got, tt.expected)
			}
		})
	}
}

func TestObject_DisplayName(t *testing.T) {
	tests := []struct {
		name     string
		obj      k8s.Object
		expected string
	}{
		{
			name: "deployment",
			obj: k8s.Object{
				Kind: "Deployment",
				Name: "frontend",
			},
			expected: "Deployment/frontend",
		},
		{
			name: "namespace",
			obj: k8s.Object{
				Kind: "Namespace",
				Name: "myapp",
			},
			expected: "Namespace/myapp",
		},
		{
			name: "preserves original case",
			obj: k8s.Object{
				Kind: "ConfigMap",
				Name: "MyConfig",
			},
			expected: "ConfigMap/MyConfig",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.obj.DisplayName()
			if got != tt.expected {
				t.Errorf("DisplayName() = %q, want %q", got, tt.expected)
			}
		})
	}
}
