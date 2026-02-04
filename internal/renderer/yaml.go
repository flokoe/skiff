// Package renderer provides YAML rendering for Kubernetes objects.
package renderer

import (
	"errors"

	"github.com/flokoe/skiff/internal/k8s"
	"gopkg.in/yaml.v3"
)

// Render converts a K8s object to YAML bytes.
func Render(obj *k8s.Object) ([]byte, error) {
	if obj.Data == nil {
		return nil, errors.New("object has no data")
	}
	return yaml.Marshal(obj.Data)
}
