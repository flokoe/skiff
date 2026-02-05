package k8s

import "strings"

// Object represents a Kubernetes object extracted from Jsonnet
type Object struct {
	APIVersion string
	Kind       string
	Name       string
	Data       map[string]any
}

// Filename returns the output filename for this object in the format <kind>-<name>.yaml (lowercase)
func (o *Object) Filename() string {
	kind := strings.ToLower(o.Kind)
	name := strings.ToLower(o.Name)
	return kind + "-" + name + ".yaml"
}

// DisplayName returns the display name for this object in the format <kind>/<name>
func (o *Object) DisplayName() string {
	return o.Kind + "/" + o.Name
}
