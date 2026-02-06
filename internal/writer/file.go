// Package writer handles outputting rendered objects.
package writer

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/flokoe/skiff/internal/k8s"
)

// Prompt decides whether to overwrite existing files.
type Prompt func(conflicts []string) (bool, error)

// WriteFiles renders objects and writes them to outputDir.
// It returns whether any files were written.
func WriteFiles(outputDir string, objects []k8s.Object, render Renderer, overwrite bool, prompt Prompt) (bool, error) {
	if len(objects) == 0 {
		return false, nil
	}
	if err := os.MkdirAll(outputDir, 0o750); err != nil {
		return false, err
	}

	conflicts := existingFiles(outputDir, objects)
	if len(conflicts) > 0 && !overwrite {
		if prompt == nil {
			return false, fmt.Errorf("overwrite prompt required")
		}
		ok, err := prompt(conflicts)
		if err != nil {
			return false, err
		}
		if !ok {
			return false, nil
		}
	}

	for _, obj := range objects {
		data, err := render(obj)
		if err != nil {
			return false, err
		}
		path := filepath.Join(outputDir, obj.Filename())
		if err := os.WriteFile(path, data, 0o600); err != nil {
			return false, err
		}
	}

	return true, nil
}

func existingFiles(outputDir string, objects []k8s.Object) []string {
	var conflicts []string
	for _, obj := range objects {
		path := filepath.Join(outputDir, obj.Filename())
		if _, err := os.Stat(path); err == nil {
			conflicts = append(conflicts, obj.Filename())
		}
	}
	return conflicts
}
