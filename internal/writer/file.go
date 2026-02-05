// Package writer handles writing Kubernetes objects to files and stdout
package writer

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/flokoe/skiff/internal/k8s"
	"github.com/flokoe/skiff/internal/renderer"
)

// PromptFunc is a function that prompts the user about overwriting files
// It receives a list of conflicting files and returns whether to proceed
type PromptFunc func(conflictFiles []string) (bool, error)

// WriteFiles writes objects as YAML files to the output directory
// If files exist and overwrite is false, it calls the prompt function
func WriteFiles(outputDir string, objects []k8s.Object, overwrite bool, prompt PromptFunc) error {
	if len(objects) == 0 {
		// Ensure output directory exists even if no objects
		return os.MkdirAll(outputDir, 0755) //nolint:gosec // Output directories need to be accessible
	}

	// Ensure output directory exists
	if err := os.MkdirAll(outputDir, 0755); err != nil { //nolint:gosec // Output directories need to be accessible
		return err
	}

	// Check for existing files
	if !overwrite {
		var conflicts []string
		for _, obj := range objects {
			filename := obj.Filename()
			fullPath := filepath.Join(outputDir, filename)
			if _, err := os.Stat(fullPath); err == nil {
				conflicts = append(conflicts, filename)
			}
		}

		// If conflicts exist, prompt user
		if len(conflicts) > 0 {
			proceed, err := prompt(conflicts)
			if err != nil {
				return err
			}
			if !proceed {
				return errors.New("aborted by user")
			}
		}
	}

	// Write files
	for _, obj := range objects {
		yamlBytes, err := renderer.Render(obj)
		if err != nil {
			return err
		}

		filename := obj.Filename()
		fullPath := filepath.Join(outputDir, filename)

		if err := os.WriteFile(fullPath, yamlBytes, 0644); err != nil { //nolint:gosec // YAML files need to be readable
			return err
		}
	}

	return nil
}
