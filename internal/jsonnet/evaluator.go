// Package jsonnet provides Jsonnet file evaluation.
package jsonnet

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/google/go-jsonnet"
)

// Evaluate reads and evaluates a Jsonnet file, returning the result as Go types.
// Imports are resolved relative to the entry file's directory.
func Evaluate(path string) (any, error) {
	content, err := os.ReadFile(path) //nolint:gosec // CLI tool intentionally reads user-provided files
	if err != nil {
		return nil, err
	}

	vm := jsonnet.MakeVM()

	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	dir := filepath.Dir(absPath)

	vm.Importer(&jsonnet.FileImporter{
		JPaths: []string{dir},
	})

	jsonStr, err := vm.EvaluateAnonymousSnippet(absPath, string(content))
	if err != nil {
		return nil, err
	}

	var result any
	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		return nil, err
	}

	return result, nil
}
