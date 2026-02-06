package k8s

import "strings"

// Object represents a Kubernetes object extracted from Jsonnet output.
type Object struct {
	APIVersion string
	Kind       string
	Name       string
	Data       map[string]any
}

// Filename returns the file name for the object in <kind>-<name>.yaml format.
func (o Object) Filename() string {
	return strings.ToLower(o.Kind + "-" + o.Name + ".yaml")
}

// DisplayName returns the display name in <kind>/<name> format.
func (o Object) DisplayName() string {
	return o.Kind + "/" + o.Name
}
