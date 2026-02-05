// Package k8s provides Kubernetes object detection and extraction
package k8s

import (
	"fmt"
	"sort"
)

// isValidK8sObject checks if a map contains the required fields for a Kubernetes object
func isValidK8sObject(data map[string]any) bool {
	// Check apiVersion
	apiVersion, ok := data["apiVersion"]
	if !ok {
		return false
	}
	if _, ok := apiVersion.(string); !ok {
		return false
	}

	// Check kind
	kind, ok := data["kind"]
	if !ok {
		return false
	}
	if _, ok := kind.(string); !ok {
		return false
	}

	// Check metadata
	metadata, ok := data["metadata"]
	if !ok {
		return false
	}
	metadataMap, ok := metadata.(map[string]any)
	if !ok {
		return false
	}

	// Check metadata.name
	name, ok := metadataMap["name"]
	if !ok {
		return false
	}
	if _, ok := name.(string); !ok {
		return false
	}

	return true
}

// Extract recursively walks through data to find all valid Kubernetes objects
// Returns objects sorted by Kind/Name for stable output
// Returns an error if duplicate Kind/Name combinations are found
func Extract(data any) ([]Object, error) {
	objects := make(map[string]Object)

	if err := extractRecursive(data, objects); err != nil {
		return nil, err
	}

	// Convert map to slice
	result := make([]Object, 0, len(objects))
	for _, obj := range objects {
		result = append(result, obj)
	}

	// Sort by Kind/Name
	sort.Slice(result, func(i, j int) bool {
		if result[i].Kind != result[j].Kind {
			return result[i].Kind < result[j].Kind
		}
		return result[i].Name < result[j].Name
	})

	return result, nil
}

func extractRecursive(data any, objects map[string]Object) error {
	switch v := data.(type) {
	case map[string]any:
		// Check if this map is a valid K8s object
		if isValidK8sObject(v) {
			obj := Object{
				APIVersion: v["apiVersion"].(string),
				Kind:       v["kind"].(string),
				Name:       v["metadata"].(map[string]any)["name"].(string),
				Data:       v,
			}
			key := obj.DisplayName()
			if _, exists := objects[key]; exists {
				return fmt.Errorf("duplicate object: %s", key)
			}
			objects[key] = obj
		}

		// Recursively check all values in the map
		for _, value := range v {
			if err := extractRecursive(value, objects); err != nil {
				return err
			}
		}

	case []any:
		// Recursively check all elements in the array
		for _, elem := range v {
			if err := extractRecursive(elem, objects); err != nil {
				return err
			}
		}
	}

	return nil
}
