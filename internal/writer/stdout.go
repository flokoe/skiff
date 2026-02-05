package writer

import (
	"io"

	"github.com/flokoe/skiff/internal/k8s"
	"github.com/flokoe/skiff/internal/renderer"
)

// WriteStdout writes objects as YAML to the provided writer
// Multiple objects are separated by "---"
func WriteStdout(w io.Writer, objects []k8s.Object) error {
	if len(objects) == 0 {
		return nil
	}

	for i, obj := range objects {
		yamlBytes, err := renderer.Render(obj)
		if err != nil {
			return err
		}

		// For multiple objects, prefix each with ---
		if len(objects) > 1 {
			if _, err := w.Write([]byte("---\n")); err != nil {
				return err
			}
		}

		if _, err := w.Write(yamlBytes); err != nil {
			return err
		}

		// Add newline after each object except the last
		if i < len(objects)-1 {
			if _, err := w.Write([]byte("\n")); err != nil {
				return err
			}
		}
	}

	return nil
}
