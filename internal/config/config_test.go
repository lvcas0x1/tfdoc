package config

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite the published schemas under schemas/")

func decodeKind(k Kind, name string, data []byte) error {
	var err error
	switch k {
	case KindConfig:
		_, err = Decode[Config](k, name, data)
	case KindSections:
		_, err = Decode[Sections](k, name, data)
	case KindMapping:
		_, err = Decode[Mapping](k, name, data)
	case KindSLA:
		_, err = Decode[SLACatalog](k, name, data)
	case KindFacts:
		_, err = Decode[FactsFile](k, name, data)
	case KindFrontMatter:
		_, err = Decode[FrontMatter](k, name, data)
	}
	return err
}

func TestValidFixtures(t *testing.T) {
	for _, k := range Kinds {
		t.Run(string(k), func(t *testing.T) {
			path := filepath.Join("testdata", "valid", string(k)+".yaml")
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if err := decodeKind(k, path, data); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestInvalidFixtures(t *testing.T) {
	// Each fixture has exactly one problem; the error must name the file and
	// the offending field or rule.
	cases := []struct {
		file string
		kind Kind
		want string
	}{
		{"config-no-env.yaml", KindConfig, "/properties/environments"},
		{"config-null-env.yaml", KindConfig, "/properties/environments"},
		{"config-bad-target.yaml", KindConfig, "/properties/publish/properties/target"},
		{"config-dup-env.yaml", KindConfig, `duplicate environment name "prod"`},
		{"config-unknown-key.yaml", KindConfig, "region"},
		{"sections-bad-id.yaml", KindSections, "/properties/chapters/items/properties/id"},
		{"mapping-bad-op.yaml", KindMapping, "/properties/derived/items/properties/op"},
		{"sla-percent.yaml", KindSLA, "/properties/uptime_percent"},
		{"sla-unpublished-commitments.yaml", KindSLA, "commitments must be empty when published is false"},
		{"facts-bad-origin.yaml", KindFacts, "/properties/origin"},
		{"facts-unknown-with-value.yaml", KindFacts, "value must be absent when status is unknown"},
		{"front-matter-bad-status.yaml", KindFrontMatter, "/properties/chapters"},
	}
	for _, c := range cases {
		t.Run(c.file, func(t *testing.T) {
			path := filepath.Join("testdata", "invalid", c.file)
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			err = decodeKind(c.kind, path, data)
			if err == nil {
				t.Fatal("expected an error, got nil")
			}
			if !strings.Contains(err.Error(), path) || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("error %q does not contain file %q and %q", err, path, c.want)
			}
		})
	}
}

func TestEmptyDocument(t *testing.T) {
	if _, err := Decode[Config](KindConfig, "empty.yaml", nil); err == nil || !strings.Contains(err.Error(), "empty document") {
		t.Fatalf("err = %v, want empty document error", err)
	}
}

// TestPublishedSchemas keeps schemas/ in sync with the structs.
// Run `go test ./internal/config -run TestPublishedSchemas -update` after
// changing a struct.
func TestPublishedSchemas(t *testing.T) {
	dir := filepath.Join("..", "..", "schemas")
	for _, k := range Kinds {
		s, err := Schema(k)
		if err != nil {
			t.Fatal(err)
		}
		got, err := json.MarshalIndent(s, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, '\n')
		path := filepath.Join(dir, k.FileName())
		if *update {
			if err := os.WriteFile(path, got, 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		want, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("%v (run with -update to create)", err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s is out of date; run go test ./internal/config -run TestPublishedSchemas -update", path)
		}
	}
}
