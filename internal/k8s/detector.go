// Package k8s contains Kubernetes object detection helpers.
package k8s

import (
	"fmt"
	"sort"
)

// Extract walks the provided data and returns all valid Kubernetes objects.
func Extract(input any) ([]Object, error) {
	var objects []Object
	seen := map[string]struct{}{}

	var walk func(any) error
	walk = func(value any) error {
		switch typed := value.(type) {
		case map[string]any:
			if obj, ok := asObject(typed); ok {
				key := obj.DisplayName()
				if _, exists := seen[key]; exists {
					return fmt.Errorf("duplicate object: %s", key)
				}
				seen[key] = struct{}{}
				objects = append(objects, obj)
			}
			for _, child := range typed {
				if err := walk(child); err != nil {
					return err
				}
			}
		case []any:
			for _, child := range typed {
				if err := walk(child); err != nil {
					return err
				}
			}
		default:
			return nil
		}
		return nil
	}

	if err := walk(input); err != nil {
		return nil, err
	}

	sort.Slice(objects, func(i, j int) bool {
		if objects[i].Kind == objects[j].Kind {
			return objects[i].Name < objects[j].Name
		}
		return objects[i].Kind < objects[j].Kind
	})

	return objects, nil
}

func asObject(data map[string]any) (Object, bool) {
	apiVersion, ok := data["apiVersion"].(string)
	if !ok || apiVersion == "" {
		return Object{}, false
	}
	kind, ok := data["kind"].(string)
	if !ok || kind == "" {
		return Object{}, false
	}
	metadata, ok := data["metadata"].(map[string]any)
	if !ok {
		return Object{}, false
	}
	name, ok := metadata["name"].(string)
	if !ok || name == "" {
		return Object{}, false
	}

	return Object{
		APIVersion: apiVersion,
		Kind:       kind,
		Name:       name,
		Data:       data,
	}, true
}
