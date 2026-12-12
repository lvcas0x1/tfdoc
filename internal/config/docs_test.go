package config

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// TestConfigurationDocExamples validates every YAML example in
// docs/configuration.md that is preceded by a <!-- kind: ... --> marker.
func TestConfigurationDocExamples(t *testing.T) {
	path := filepath.Join("..", "..", "docs", "configuration.md")
	doc, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	re := regexp.MustCompile("(?s)<!-- kind: ([a-z-]+) -->\\s*```yaml\\n(.*?)```")
	matches := re.FindAllSubmatch(doc, -1)
	seen := map[Kind]bool{}
	for _, m := range matches {
		k := Kind(m[1])
		seen[k] = true
		if err := decodeKind(k, path+" ("+string(k)+" example)", m[2]); err != nil {
			t.Errorf("%v", err)
		}
	}
	for _, k := range Kinds {
		if !seen[k] {
			t.Errorf("docs/configuration.md has no example for %s", k)
		}
	}
}
