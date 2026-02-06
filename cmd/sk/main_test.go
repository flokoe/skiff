package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunBadArgs(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"a", "b", "c"}, &stdout, &stderr, strings.NewReader(""))
	if code == 0 {
		t.Fatalf("exit code = 0, want non-zero")
	}
	if stderr.Len() == 0 {
		t.Fatalf("stderr empty, want error")
	}
}

func TestRunShowOnly(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "main.jsonnet")
	content := "{ apiVersion: 'v1', kind: 'ConfigMap', metadata: { name: 'demo' } }"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("WriteFile error = %v", err)
	}

	var stdout, stderr bytes.Buffer
	code := run([]string{"--show", path}, &stdout, &stderr, strings.NewReader(""))
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	out := stdout.String()
	if !strings.Contains(out, "kind: ConfigMap") {
		t.Fatalf("stdout missing YAML kind, got %q", out)
	}
	if strings.Contains(out, "ConfigMap/demo") {
		t.Fatalf("stdout contains resource list, got %q", out)
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
}
