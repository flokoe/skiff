package k8s

import "testing"

func TestObjectFilename(t *testing.T) {
	obj := Object{Kind: "Deployment", Name: "MyApp"}
	if got, want := obj.Filename(), "deployment-myapp.yaml"; got != want {
		t.Fatalf("Filename() = %q, want %q", got, want)
	}
}

func TestObjectDisplayName(t *testing.T) {
	obj := Object{Kind: "ConfigMap", Name: "cache"}
	if got, want := obj.DisplayName(), "ConfigMap/cache"; got != want {
		t.Fatalf("DisplayName() = %q, want %q", got, want)
	}
}
