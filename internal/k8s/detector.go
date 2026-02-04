package k8s

import (
	"fmt"
	"sort"
)

// IsValidK8sObject checks if a map represents a valid Kubernetes object.
// A valid object must have apiVersion (string), kind (string), and metadata.name (string).
func IsValidK8sObject(data map[string]any) bool {
	apiVersion, ok := data["apiVersion"].(string)
	if !ok || apiVersion == "" {
		return false
	}

	kind, ok := data["kind"].(string)
	if !ok || kind == "" {
		return false
	}

	metadata, ok := data["metadata"].(map[string]any)
	if !ok {
		return false
	}

	name, ok := metadata["name"].(string)
	if !ok || name == "" {
		return false
	}

	return true
}

// Extract recursively walks the data structure and extracts all valid K8s objects.
// Returns objects sorted by Kind/Name. Returns an error if duplicate Kind/Name found.
func Extract(data any) ([]*Object, error) {
	var objects []*Object
	extract(data, &objects)

	sort.Slice(objects, func(i, j int) bool {
		if objects[i].Kind != objects[j].Kind {
			return objects[i].Kind < objects[j].Kind
		}
		return objects[i].Name < objects[j].Name
	})

	seen := make(map[string]bool)
	for _, obj := range objects {
		key := obj.Filename()
		if seen[key] {
			return nil, fmt.Errorf("duplicate object: %s", obj.DisplayName())
		}
		seen[key] = true
	}

	return objects, nil
}

func extract(data any, objects *[]*Object) {
	switch v := data.(type) {
	case map[string]any:
		if IsValidK8sObject(v) {
			*objects = append(*objects, &Object{
				APIVersion: v["apiVersion"].(string),
				Kind:       v["kind"].(string),
				Name:       v["metadata"].(map[string]any)["name"].(string),
				Data:       v,
			})
			return
		}
		for _, val := range v {
			extract(val, objects)
		}
	case []any:
		for _, item := range v {
			extract(item, objects)
		}
	}
}
