// Package jsonnet handles Jsonnet file evaluation
package jsonnet

import (
	"encoding/json"
	"path/filepath"

	"github.com/google/go-jsonnet"
)

// Evaluate processes a Jsonnet file and returns the result as a Go value
// Imports are resolved relative to the entry file's directory
func Evaluate(inputFile string) (any, error) {
	vm := jsonnet.MakeVM()

	// Set the import callback to resolve imports relative to the input file directory
	baseDir := filepath.Dir(inputFile)
	vm.Importer(&jsonnet.FileImporter{
		JPaths: []string{baseDir},
	})

	// Evaluate the Jsonnet file
	jsonStr, err := vm.EvaluateFile(inputFile)
	if err != nil {
		return nil, err
	}

	// Parse JSON to Go value
	var result any
	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		return nil, err
	}

	return result, nil
}
