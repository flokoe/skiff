// Package k8s provides types and utilities for working with Kubernetes objects.
package k8s

import (
	"fmt"
	"strings"
)

// Object represents a Kubernetes object with its essential fields.
type Object struct {
	APIVersion string
	Kind       string
	Name       string
	Data       map[string]any
}

// Filename returns the output filename in lowercase format: <kind>-<name>.yaml
func (o *Object) Filename() string {
	return fmt.Sprintf("%s-%s.yaml", strings.ToLower(o.Kind), strings.ToLower(o.Name))
}

// DisplayName returns the display format: <Kind>/<name>
func (o *Object) DisplayName() string {
	return fmt.Sprintf("%s/%s", o.Kind, o.Name)
}
