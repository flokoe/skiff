// Package app provides the main application orchestration.
package app

import (
	"fmt"
	"io"

	"github.com/flokoe/skiff/internal/config"
	"github.com/flokoe/skiff/internal/jsonnet"
	"github.com/flokoe/skiff/internal/k8s"
	"github.com/flokoe/skiff/internal/writer"
)

// Run executes the application with the given configuration.
// Output is written to stdout. promptFn is called for overwrite prompts (can be nil if Overwrite is true).
func Run(cfg *config.Config, stdout io.Writer, promptFn writer.PromptFunc) error {
	data, err := jsonnet.Evaluate(cfg.InputFile)
	if err != nil {
		return fmt.Errorf("evaluating jsonnet: %w", err)
	}

	objects, err := k8s.Extract(data)
	if err != nil {
		return fmt.Errorf("extracting objects: %w", err)
	}

	if len(objects) == 0 {
		return nil
	}

	if cfg.ShowOnly {
		return writer.WriteStdout(stdout, objects)
	}

	written, err := writer.WriteFiles(cfg.OutputDir, objects, cfg.Overwrite, promptFn)
	if err != nil {
		return fmt.Errorf("writing files: %w", err)
	}

	for _, obj := range written {
		if _, err := fmt.Fprintln(stdout, obj.DisplayName()); err != nil {
			return fmt.Errorf("writing output: %w", err)
		}
	}

	return nil
}
