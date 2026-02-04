// Package writer provides output writers for K8s objects.
package writer

import (
	"io"

	"github.com/flokoe/skiff/internal/k8s"
	"github.com/flokoe/skiff/internal/renderer"
)

// WriteStdout writes K8s objects to a writer as multi-document YAML.
// Each document is separated by "---".
func WriteStdout(w io.Writer, objects []*k8s.Object) error {
	for _, obj := range objects {
		if _, err := w.Write([]byte("---\n")); err != nil {
			return err
		}

		yaml, err := renderer.Render(obj)
		if err != nil {
			return err
		}

		if _, err := w.Write(yaml); err != nil {
			return err
		}
	}
	return nil
}
