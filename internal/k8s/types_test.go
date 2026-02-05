package k8s

import "testing"

func TestObject_Filename(t *testing.T) {
	tests := []struct {
		name string
		obj  Object
		want string
	}{
		{
			name: "basic deployment",
			obj: Object{
				Kind: "Deployment",
				Name: "frontend",
			},
			want: "deployment-frontend.yaml",
		},
		{
			name: "namespace with uppercase",
			obj: Object{
				Kind: "Namespace",
				Name: "MyApp",
			},
			want: "namespace-myapp.yaml",
		},
		{
			name: "mixed case kind and name",
			obj: Object{
				Kind: "ConfigMap",
				Name: "App-Config",
			},
			want: "configmap-app-config.yaml",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.obj.Filename()
			if got != tt.want {
				t.Errorf("Filename() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestObject_DisplayName(t *testing.T) {
	tests := []struct {
		name string
		obj  Object
		want string
	}{
		{
			name: "basic deployment",
			obj: Object{
				Kind: "Deployment",
				Name: "frontend",
			},
			want: "Deployment/frontend",
		},
		{
			name: "namespace",
			obj: Object{
				Kind: "Namespace",
				Name: "myapp",
			},
			want: "Namespace/myapp",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.obj.DisplayName()
			if got != tt.want {
				t.Errorf("DisplayName() = %q, want %q", got, tt.want)
			}
		})
	}
}
