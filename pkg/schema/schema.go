package schema

import (
	"os"

	"gopkg.in/yaml.v3"
)

// Field represents a single field in the schema.
type Field struct {
	Name string `yaml:"name"`
	Type string `yaml:"type"`
}

// Schema represents the overall structure of the YAML schema file.
type Schema struct {
	Name   string  `yaml:"name"`
	Fields []Field `yaml:"fields"`
}

// Load reads a YAML schema file from the given path and returns a Schema object.
func Load(path string) (*Schema, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var s Schema
	if err := yaml.Unmarshal(data, &s); err != nil {
		return nil, err
	}

	return &s, nil
}
