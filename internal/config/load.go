package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"go.yaml.in/yaml/v4"
)

// Decode parses YAML data of the given kind, validates it against the kind's
// schema and semantic rules, and decodes it into T. name is used in errors.
func Decode[T any](k Kind, name string, data []byte) (*T, error) {
	var raw any
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("%s: parse YAML: %w", name, err)
	}
	if raw == nil {
		return nil, fmt.Errorf("%s: empty document", name)
	}
	// Round-trip through JSON so the value has the shape Validate expects
	// (map[string]any, []any, float64, string, bool).
	js, err := json.Marshal(raw)
	if err != nil {
		return nil, fmt.Errorf("%s: convert to JSON: %w", name, err)
	}
	var instance any
	if err := json.Unmarshal(js, &instance); err != nil {
		return nil, fmt.Errorf("%s: convert to JSON: %w", name, err)
	}
	r, err := resolvedSchema(k)
	if err != nil {
		return nil, err
	}
	if err := r.Validate(instance); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	var out T
	if err := json.Unmarshal(js, &out); err != nil {
		return nil, fmt.Errorf("%s: decode: %w", name, err)
	}
	if v, ok := any(&out).(interface{ validate() error }); ok {
		if err := v.validate(); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
	}
	return &out, nil
}

// LoadFile reads and decodes a file of the given kind.
func LoadFile[T any](k Kind, path string) (*T, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Decode[T](k, path, data)
}

func duplicate(field string, values []string) error {
	seen := map[string]bool{}
	var errs []error
	for _, v := range values {
		if seen[v] {
			errs = append(errs, fmt.Errorf("duplicate %s %q", field, v))
		}
		seen[v] = true
	}
	return errors.Join(errs...)
}

func (c *Config) validate() error {
	names := make([]string, len(c.Environments))
	for i, e := range c.Environments {
		names[i] = e.Name
	}
	errs := []error{duplicate("environment name", names)}
	if c.Publish != nil && c.Publish.Target == "s3" && c.Publish.Bucket == "" {
		errs = append(errs, errors.New("publish.bucket is required when publish.target is s3"))
	}
	return errors.Join(errs...)
}

func (s *Sections) validate() error {
	ids := make([]string, len(s.Chapters))
	for i, c := range s.Chapters {
		ids[i] = c.ID
	}
	return duplicate("chapter id", ids)
}

func (m *Mapping) validate() error {
	keys := make([]string, len(m.Resources))
	for i, r := range m.Resources {
		keys[i] = r.Provider + "/" + r.Type
	}
	return duplicate("resource type", keys)
}

func (c *SLACatalog) validate() error {
	ids := make([]string, len(c.Services))
	var errs []error
	for i, s := range c.Services {
		ids[i] = s.Service
		published := s.Published == nil || *s.Published
		switch {
		case published && len(s.Commitments) == 0:
			errs = append(errs, fmt.Errorf("service %q: commitments are required unless published is false", s.Service))
		case !published && len(s.Commitments) > 0:
			errs = append(errs, fmt.Errorf("service %q: commitments must be empty when published is false", s.Service))
		case !published && s.SourceURL == "":
			errs = append(errs, fmt.Errorf("service %q: source_url is required when published is false", s.Service))
		}
	}
	errs = append(errs, duplicate("SLA service", ids))
	return errors.Join(errs...)
}

func (f *FactsFile) validate() error {
	var errs []error
	for ch, facts := range f.Chapters {
		for name, fact := range facts {
			if fact.Status == "unknown" && fact.Value != nil {
				errs = append(errs, fmt.Errorf("fact %s.%s: value must be absent when status is unknown", ch, name))
			}
			if fact.Sensitive && fact.Value != nil {
				errs = append(errs, fmt.Errorf("fact %s.%s: value must not be stored when sensitive", ch, name))
			}
		}
	}
	return errors.Join(errs...)
}
