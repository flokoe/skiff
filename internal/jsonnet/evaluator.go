// Package jsonnet evaluates Jsonnet files into Go structures.
package jsonnet

import (
	"encoding/json"
	"path/filepath"

	jsonnet "github.com/google/go-jsonnet"
)

// EvaluateFile evaluates a Jsonnet file and returns the decoded data structure.
func EvaluateFile(path string) (any, error) {
	vm := jsonnet.MakeVM()
	vm.Importer(&jsonnet.FileImporter{JPaths: []string{filepath.Dir(path)}})

	output, err := vm.EvaluateFile(path)
	if err != nil {
		return nil, err
	}

	var result any
	if err := json.Unmarshal([]byte(output), &result); err != nil {
		return nil, err
	}

	return result, nil
}
