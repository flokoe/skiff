// Package jsonnet provides Jsonnet file evaluation and conversion to Go values.
package jsonnet

import (
	"encoding/json"

	"github.com/google/go-jsonnet"
)

// Evaluate evaluates a Jsonnet file at the given path and returns the result as a Go value.
func Evaluate(path string) (any, error) {
	vm := jsonnet.MakeVM()

	jsonString, err := vm.EvaluateFile(path)
	if err != nil {
		return nil, err
	}

	var result any
	if err := json.Unmarshal([]byte(jsonString), &result); err != nil {
		return nil, err
	}

	return result, nil
}
