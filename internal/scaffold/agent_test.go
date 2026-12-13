package scaffold

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"

	"github.com/lvcas0x1/tfdoc/agent"
)

func frontMatter(t *testing.T, b []byte) map[string]any {
	t.Helper()
	s := string(b)
	if !strings.HasPrefix(s, "---\n") {
		t.Fatal("no front matter")
	}
	end := strings.Index(s[4:], "\n---\n")
	if end < 0 {
		t.Fatal("front matter not closed")
	}
	var fm map[string]any
	if err := yaml.Unmarshal([]byte(s[4:4+end]), &fm); err != nil {
		t.Fatal(err)
	}
	return fm
}

// Task 6.1: both Skill files are generated and their frontmatter parses
// with the name and description Codex requires.
func TestWriteSkills(t *testing.T) {
	root := t.TempDir()
	written, err := WriteSkills(root, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(written) != 4 {
		t.Fatalf("written = %v", written)
	}
	for _, rel := range append(append([]string{}, agent.SkillPaths...), agent.ImportSkillPaths...) {
		b, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			t.Fatal(err)
		}
		fm := frontMatter(t, b)
		if want := filepath.Base(filepath.Dir(rel)); fm["name"] != want {
			t.Errorf("%s: name = %v", rel, fm["name"])
		}
		if d, _ := fm["description"].(string); len(d) < 50 {
			t.Errorf("%s: description too short: %q", rel, d)
		}
	}
}

func TestWriteSkillsKeepsExistingFiles(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, agent.SkillPaths[0])
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("custom"), 0o644); err != nil {
		t.Fatal(err)
	}
	written, err := WriteSkills(root, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(written) != 3 {
		t.Fatalf("written = %v, want every skill except the existing one", written)
	}
	if b, _ := os.ReadFile(p); !bytes.Equal(b, []byte("custom")) {
		t.Fatal("existing skill was overwritten")
	}
}

func TestSkillMentionsEveryCommandItUses(t *testing.T) {
	for _, s := range []string{"tfdoc scan", "tfdoc todo", "tfdoc check", "tfdoc lock", "### 決定事項", "status: proposed", ".tfdoc/style.md", "gh pr create", "terraform plan -refresh-only -lock=false", "tfdoc drift --env", "Delete `plan.bin`"} {
		if !strings.Contains(agent.Skill, s) {
			t.Errorf("skill does not mention %q", s)
		}
	}
}
