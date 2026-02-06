// Package app wires together the Skiff workflow.
package app

import (
	"fmt"
	"io"

	"github.com/flokoe/skiff/internal/config"
	"github.com/flokoe/skiff/internal/k8s"
	"github.com/flokoe/skiff/internal/writer"
)

// App wires the core Skiff workflow.
type App struct {
	Evaluate    func(string) (any, error)
	Extract     func(any) ([]k8s.Object, error)
	Render      writer.Renderer
	WriteStdout func(io.Writer, []k8s.Object, writer.Renderer) error
	WriteFiles  func(string, []k8s.Object, writer.Renderer, bool, writer.Prompt) (bool, error)
	Prompt      writer.Prompt
	Stdout      io.Writer
}

// Run executes the workflow based on configuration.
func (a App) Run(cfg config.Config) error {
	stdout := a.Stdout
	if stdout == nil {
		stdout = io.Discard
	}

	data, err := a.Evaluate(cfg.InputFile)
	if err != nil {
		return err
	}

	objects, err := a.Extract(data)
	if err != nil {
		return err
	}
	if len(objects) == 0 {
		return nil
	}

	if cfg.ShowOnly {
		return a.WriteStdout(stdout, objects, a.Render)
	}

	wrote, err := a.WriteFiles(cfg.OutputDir, objects, a.Render, cfg.Overwrite, a.Prompt)
	if err != nil {
		return err
	}
	if wrote {
		for _, obj := range objects {
			if _, err := fmt.Fprintln(stdout, obj.DisplayName()); err != nil {
				return err
			}
		}
	}

	return nil
}
