package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Field struct {
	Name     string   `json:"name"`
	Type     string   `json:"type"`
	Min      *int     `json:"min,omitempty"`
	Max      *int     `json:"max,omitempty"`
	Values   []string `json:"values,omitempty"`
	ItemType string   `json:"item_type,omitempty"`
	Value    string   `json:"value,omitempty"`
}

type Schema struct {
	Name   string  `json:"name"`
	Fields []Field `json:"fields"`
}

func LoadSchema(path string) (Schema, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Schema{}, err
	}
	var s Schema
	if err := json.Unmarshal(data, &s); err != nil {
		return Schema{}, fmt.Errorf("parse schema: %w", err)
	}
	if err := s.Validate(); err != nil {
		return Schema{}, err
	}
	return s, nil
}

func (s Schema) Validate() error {
	if s.Name == "" {
		return fmt.Errorf("schema name is required")
	}
	if len(s.Fields) == 0 {
		return fmt.Errorf("schema needs at least one field")
	}
	seen := make(map[string]bool, len(s.Fields))
	for i, f := range s.Fields {
		if f.Name == "" {
			return fmt.Errorf("field %d: name is required", i)
		}
		if seen[f.Name] {
			return fmt.Errorf("field %q: duplicate name", f.Name)
		}
		seen[f.Name] = true
		switch f.Type {
		case "string", "bool", "hex", "uuid":
		case "int":
			if err := checkBounds(f); err != nil {
				return err
			}
		case "choice":
			if len(f.Values) == 0 {
				return fmt.Errorf("field %q: choice needs values", f.Name)
			}
		case "literal":
			if f.Value == "" {
				return fmt.Errorf("field %q: literal needs value", f.Name)
			}
		case "array":
			if f.ItemType == "" {
				return fmt.Errorf("field %q: array needs item_type", f.Name)
			}
			if !isScalar(f.ItemType) {
				return fmt.Errorf("field %q: unsupported item_type %q", f.Name, f.ItemType)
			}
			if err := checkBounds(f); err != nil {
				return err
			}
		default:
			return fmt.Errorf("field %q: unsupported type %q", f.Name, f.Type)
		}
	}
	return nil
}

func checkBounds(f Field) error {
	if f.Min != nil && *f.Min < 0 {
		return fmt.Errorf("field %q: min cannot be negative", f.Name)
	}
	if f.Max != nil && *f.Max < 0 {
		return fmt.Errorf("field %q: max cannot be negative", f.Name)
	}
	if f.Min != nil && f.Max != nil && *f.Min > *f.Max {
		return fmt.Errorf("field %q: min is greater than max", f.Name)
	}
	return nil
}

func isScalar(t string) bool {
	switch t {
	case "string", "int", "bool", "hex", "uuid":
		return true
	default:
		return false
	}
}
