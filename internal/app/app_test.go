package app

import (
	"bytes"
	"errors"
	"io"
	"testing"

	"github.com/flokoe/skiff/internal/config"
	"github.com/flokoe/skiff/internal/k8s"
	"github.com/flokoe/skiff/internal/writer"
)

func TestRunNoObjects(t *testing.T) {
	buf := &bytes.Buffer{}
	app := App{
		Evaluate: func(_ string) (any, error) { return map[string]any{}, nil },
		Extract:  func(_ any) ([]k8s.Object, error) { return nil, nil },
		Render:   func(_ k8s.Object) ([]byte, error) { return nil, nil },
		WriteStdout: func(_ io.Writer, _ []k8s.Object, _ writer.Renderer) error {
			return errors.New("should not be called")
		},
		WriteFiles: func(_ string, _ []k8s.Object, _ writer.Renderer, _ bool, _ writer.Prompt) (bool, error) {
			return false, errors.New("should not be called")
		},
		Prompt: nil,
		Stdout: buf,
	}

	if err := app.Run(config.Config{}); err != nil {
		t.Fatalf("Run error = %v", err)
	}
	if got := buf.String(); got != "" {
		t.Fatalf("stdout = %q, want empty", got)
	}
}

func TestRunShowOnly(t *testing.T) {
	buf := &bytes.Buffer{}
	called := false
	app := App{
		Evaluate: func(_ string) (any, error) { return map[string]any{}, nil },
		Extract: func(_ any) ([]k8s.Object, error) {
			return []k8s.Object{{Kind: "ConfigMap", Name: "cfg"}}, nil
		},
		Render: func(obj k8s.Object) ([]byte, error) { return []byte("kind: " + obj.Kind + "\n"), nil },
		WriteStdout: func(w io.Writer, _ []k8s.Object, _ writer.Renderer) error {
			called = true
			_, _ = w.Write([]byte("doc"))
			return nil
		},
		WriteFiles: func(_ string, _ []k8s.Object, _ writer.Renderer, _ bool, _ writer.Prompt) (bool, error) {
			return false, errors.New("should not be called")
		},
		Prompt: nil,
		Stdout: buf,
	}

	cfg := config.Config{ShowOnly: true}
	if err := app.Run(cfg); err != nil {
		t.Fatalf("Run error = %v", err)
	}
	if !called {
		t.Fatalf("WriteStdout not called")
	}
	if got := buf.String(); got != "doc" {
		t.Fatalf("stdout = %q, want %q", got, "doc")
	}
}

func TestRunWritesFilesAndPrintsList(t *testing.T) {
	buf := &bytes.Buffer{}
	app := App{
		Evaluate: func(_ string) (any, error) { return map[string]any{}, nil },
		Extract: func(_ any) ([]k8s.Object, error) {
			return []k8s.Object{{Kind: "Namespace", Name: "demo"}}, nil
		},
		Render: func(obj k8s.Object) ([]byte, error) { return []byte("kind: " + obj.Kind + "\n"), nil },
		WriteStdout: func(_ io.Writer, _ []k8s.Object, _ writer.Renderer) error {
			return errors.New("should not be called")
		},
		WriteFiles: func(_ string, _ []k8s.Object, _ writer.Renderer, _ bool, _ writer.Prompt) (bool, error) {
			return true, nil
		},
		Prompt: nil,
		Stdout: buf,
	}

	cfg := config.Config{OutputDir: "out"}
	if err := app.Run(cfg); err != nil {
		t.Fatalf("Run error = %v", err)
	}
	if got := buf.String(); got != "Namespace/demo\n" {
		t.Fatalf("stdout = %q, want %q", got, "Namespace/demo\n")
	}
}

func TestRunWriteFilesSkipped(t *testing.T) {
	buf := &bytes.Buffer{}
	app := App{
		Evaluate: func(_ string) (any, error) { return map[string]any{}, nil },
		Extract: func(_ any) ([]k8s.Object, error) {
			return []k8s.Object{{Kind: "Namespace", Name: "demo"}}, nil
		},
		Render: func(obj k8s.Object) ([]byte, error) { return []byte("kind: " + obj.Kind + "\n"), nil },
		WriteStdout: func(_ io.Writer, _ []k8s.Object, _ writer.Renderer) error {
			return errors.New("should not be called")
		},
		WriteFiles: func(_ string, _ []k8s.Object, _ writer.Renderer, _ bool, _ writer.Prompt) (bool, error) {
			return false, nil
		},
		Prompt: nil,
		Stdout: buf,
	}

	cfg := config.Config{OutputDir: "out"}
	if err := app.Run(cfg); err != nil {
		t.Fatalf("Run error = %v", err)
	}
	if got := buf.String(); got != "" {
		t.Fatalf("stdout = %q, want empty", got)
	}
}
