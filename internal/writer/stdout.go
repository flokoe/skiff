package writer

import (
	"io"

	"github.com/flokoe/skiff/internal/k8s"
)

// Renderer renders a Kubernetes object into YAML bytes.
type Renderer func(k8s.Object) ([]byte, error)

// WriteStdout writes rendered YAML documents to the provided writer.
func WriteStdout(w io.Writer, objects []k8s.Object, render Renderer) error {
	for i, obj := range objects {
		if i > 0 {
			if _, err := io.WriteString(w, "---\n"); err != nil {
				return err
			}
		}
		data, err := render(obj)
		if err != nil {
			return err
		}
		if _, err := w.Write(data); err != nil {
			return err
		}
	}
	return nil
}
