// Package renderer handles YAML rendering of Kubernetes objects
package renderer

import (
	"github.com/flokoe/skiff/internal/k8s"
	"gopkg.in/yaml.v3"
)

// Render converts a Kubernetes object to YAML bytes
func Render(obj k8s.Object) ([]byte, error) {
	return yaml.Marshal(obj.Data)
}
