// Package app orchestrates the main application logic
package app

import (
	"fmt"
	"io"

	"github.com/flokoe/skiff/internal/config"
	"github.com/flokoe/skiff/internal/jsonnet"
	"github.com/flokoe/skiff/internal/k8s"
	"github.com/flokoe/skiff/internal/writer"
)

// Run executes the main application logic
func Run(cfg config.Config, stdout io.Writer, prompt writer.PromptFunc) error {
	// Evaluate Jsonnet file
	data, err := jsonnet.Evaluate(cfg.InputFile)
	if err != nil {
		return err
	}

	// Extract K8s objects
	objects, err := k8s.Extract(data)
	if err != nil {
		return err
	}

	// Handle different output modes
	if cfg.ShowOnly {
		// Show mode: write YAML to stdout, no resource list
		return writer.WriteStdout(stdout, objects)
	}

	// File mode: write files
	if err := writer.WriteFiles(cfg.OutputDir, objects, cfg.Overwrite, prompt); err != nil {
		return err
	}

	// Print resource list to stdout
	for _, obj := range objects {
		_, _ = fmt.Fprintln(stdout, obj.DisplayName())
	}

	return nil
}
