package writer

import (
	"bytes"
	"errors"
	"testing"

	"github.com/flokoe/skiff/internal/k8s"
)

func TestWriteStdoutMultipleDocs(t *testing.T) {
	objs := []k8s.Object{
		{Kind: "A", Name: "one"},
		{Kind: "B", Name: "two"},
	}

	render := func(obj k8s.Object) ([]byte, error) {
		switch obj.Kind {
		case "A":
			return []byte("a: 1\n"), nil
		case "B":
			return []byte("b: 2\n"), nil
		default:
			return nil, errors.New("unknown")
		}
	}

	var buf bytes.Buffer
	if err := WriteStdout(&buf, objs, render); err != nil {
		t.Fatalf("WriteStdout error = %v", err)
	}

	if got, want := buf.String(), "a: 1\n---\nb: 2\n"; got != want {
		t.Fatalf("stdout = %q, want %q", got, want)
	}
}

func TestWriteStdoutRenderError(t *testing.T) {
	objs := []k8s.Object{{Kind: "A", Name: "one"}}
	render := func(_ k8s.Object) ([]byte, error) {
		return nil, errors.New("boom")
	}

	var buf bytes.Buffer
	if err := WriteStdout(&buf, objs, render); err == nil {
		t.Fatalf("WriteStdout error = nil, want error")
	}
}

func TestWriteStdoutEmpty(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteStdout(&buf, nil, func(_ k8s.Object) ([]byte, error) {
		return []byte("ignored"), nil
	}); err != nil {
		t.Fatalf("WriteStdout error = %v", err)
	}
	if got := buf.String(); got != "" {
		t.Fatalf("stdout = %q, want empty", got)
	}
}
