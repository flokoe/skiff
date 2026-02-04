package writer

import (
	"os"
	"path/filepath"

	"github.com/flokoe/skiff/internal/k8s"
	"github.com/flokoe/skiff/internal/renderer"
)

// PromptFunc is a function that prompts for overwrite confirmation.
// It receives a list of conflicting files and returns true if overwrite is allowed.
type PromptFunc func(conflictingFiles []string) (bool, error)

// WriteFiles writes K8s objects to files in the output directory.
// Returns the list of objects that were written.
// If overwrite is true, existing files are overwritten without prompting.
// If overwrite is false and files exist, promptFn is called to confirm.
func WriteFiles(outputDir string, objects []*k8s.Object, overwrite bool, promptFn PromptFunc) ([]*k8s.Object, error) {
	if len(objects) == 0 {
		return nil, nil
	}

	if err := os.MkdirAll(outputDir, 0o755); err != nil { //nolint:gosec // intentional 755 for shared output dir
		return nil, err
	}

	if !overwrite && promptFn != nil {
		conflicts := findConflicts(outputDir, objects)
		if len(conflicts) > 0 {
			proceed, err := promptFn(conflicts)
			if err != nil {
				return nil, err
			}
			if !proceed {
				return nil, nil
			}
		}
	}

	var written []*k8s.Object
	for _, obj := range objects {
		yaml, err := renderer.Render(obj)
		if err != nil {
			return written, err
		}

		path := filepath.Join(outputDir, obj.Filename())
		if err := os.WriteFile(path, yaml, 0o644); err != nil { //nolint:gosec // intentional 644 for shareable YAML
			return written, err
		}
		written = append(written, obj)
	}

	return written, nil
}

func findConflicts(outputDir string, objects []*k8s.Object) []string {
	var conflicts []string
	for _, obj := range objects {
		path := filepath.Join(outputDir, obj.Filename())
		if _, err := os.Stat(path); err == nil {
			conflicts = append(conflicts, path)
		}
	}
	return conflicts
}
