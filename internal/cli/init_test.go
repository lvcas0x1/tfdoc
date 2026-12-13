package cli

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/lvcas0x1/tfdoc/internal/config"
	"github.com/lvcas0x1/tfdoc/internal/scaffold"
	"github.com/lvcas0x1/tfdoc/presets"
	"github.com/lvcas0x1/tfdoc/templates"
)

// terraformOnly copies only the Terraform files of the S3 fixture.
func terraformOnly(t *testing.T) string {
	t.Helper()
	src := filepath.Join("..", "..", "testdata", "repos", "s3-basic")
	dst := t.TempDir()
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		if d.IsDir() {
			if rel == ".tfdoc" || rel == "docs" || rel == "legacy" {
				return filepath.SkipDir
			}
			return os.MkdirAll(filepath.Join(dst, rel), 0o755)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dst, rel), b, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	return dst
}

// Scenario: Initialize with detected environments.
func TestInitDetectsEnvironmentsAndWritesFiles(t *testing.T) {
	repo := terraformOnly(t)
	out, errOut, code := run(t, "init", "--repo", repo, "--preset", "s3", "--owner", "@example/platform")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	cfg, err := config.LoadFile[config.Config](config.KindConfig, filepath.Join(repo, ".tfdoc/config.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Environments) != 2 || cfg.Environments[0].Name != "prod" || cfg.Environments[0].Tfvars[0] != "envs/prod.tfvars" || cfg.Environments[1].Name != "stg" {
		t.Fatalf("environments = %+v", cfg.Environments)
	}
	// Scenario: Files generated.
	for _, f := range []string{
		".tfdoc/schema/sections.yaml", ".tfdoc/mapping.yaml", ".tfdoc/sla.yaml", ".tfdoc/rules/multi_az.rego", ".tfdoc/style.md",
		".claude/skills/tfdoc/SKILL.md", ".agents/skills/tfdoc/SKILL.md", ".claude/skills/tfdoc-import/SKILL.md",
		"AGENTS.md", ".claude/settings.json", ".codex/hooks.json", ".github/CODEOWNERS", ".gitignore",
	} {
		if _, err := os.Stat(filepath.Join(repo, f)); err != nil {
			t.Errorf("missing %s", f)
		}
	}
	// No CI workflows: checks run locally through the agent (project-scaffolding spec).
	if _, err := os.Stat(filepath.Join(repo, ".github", "workflows")); !os.IsNotExist(err) {
		t.Error("init generated .github/workflows")
	}
	if gi, _ := os.ReadFile(filepath.Join(repo, ".gitignore")); !strings.Contains(string(gi), "docs/status/") {
		t.Error(".gitignore does not ignore docs/status/")
	}
	if !strings.Contains(out, "Next steps:") {
		t.Fatalf("output lacks next steps:\n%s", out)
	}
	// Scenario: Use the preset; tfdoc check runs without configuration errors.
	if _, errOut, code := run(t, "scan", "--repo", repo); code != 0 {
		t.Fatalf("scan: %s", errOut)
	}
	checkOut, _, _ := run(t, "check", "--repo", repo, "--format", "json")
	var rep struct {
		Findings []struct{ Check, Message string }
	}
	if err := json.Unmarshal([]byte(checkOut), &rep); err != nil {
		t.Fatal(err)
	}
	for _, f := range rep.Findings {
		if f.Check == "config" || f.Check == "unmapped" {
			t.Fatalf("finding after init: %s %s", f.Check, f.Message)
		}
	}
	// A second init changes nothing.
	out, _, _ = run(t, "init", "--repo", repo, "--preset", "s3", "--owner", "@example/platform")
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, "created ") || strings.HasPrefix(line, "updated ") {
			t.Fatalf("second init changed files:\n%s", out)
		}
	}
}

// Scenario: Existing AGENTS.md (and existing files are not overwritten).
func TestInitKeepsExistingFiles(t *testing.T) {
	repo := terraformOnly(t)
	if err := os.WriteFile(filepath.Join(repo, "AGENTS.md"), []byte("# Rules\n\nBe brief.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repo, ".tfdoc"), 0o755); err != nil {
		t.Fatal(err)
	}
	custom := "environments:\n  - name: production\n    root: .\n    tfvars: [envs/prod.tfvars]\n"
	if err := os.WriteFile(filepath.Join(repo, ".tfdoc/config.yaml"), []byte(custom), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, errOut, code := run(t, "init", "--repo", repo); code != 0 {
		t.Fatal(errOut)
	}
	b, _ := os.ReadFile(filepath.Join(repo, "AGENTS.md"))
	if !strings.HasPrefix(string(b), "# Rules\n\nBe brief.\n\n<!-- tfdoc:begin -->") {
		t.Fatalf("AGENTS.md = %q", b)
	}
	if c, _ := os.ReadFile(filepath.Join(repo, ".tfdoc/config.yaml")); string(c) != custom {
		t.Fatal("existing config.yaml was overwritten")
	}
}

func TestInitUnknownPreset(t *testing.T) {
	if _, errOut, code := run(t, "init", "--repo", terraformOnly(t), "--preset", "nope"); code == 0 || !strings.Contains(errOut, `unknown preset "nope"`) {
		t.Fatalf("exit %d: %s", code, errOut)
	}
}

// Scenario: Override a chapter in the copied mapping; scan uses it.
func TestInitPresetOverride(t *testing.T) {
	repo := terraformOnly(t)
	if _, errOut, code := run(t, "init", "--repo", repo, "--preset", "s3"); code != 0 {
		t.Fatal(errOut)
	}
	p := filepath.Join(repo, ".tfdoc/mapping.yaml")
	b, _ := os.ReadFile(p)
	s := strings.Replace(string(b), "{path: bucket, chapter: overview, fact: bucket_name}", "{path: bucket, chapter: security, fact: bucket_name}", 1)
	if s == string(b) {
		t.Fatal("override target not found in the copied mapping")
	}
	if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, errOut, code := run(t, "scan", "--repo", repo, "--env", "stg"); code != 0 {
		t.Fatal(errOut)
	}
	facts, _ := os.ReadFile(filepath.Join(repo, "docs/services/stg/s3.facts.yaml"))
	if !strings.Contains(string(facts), "  security:\n") || strings.Contains(string(facts), "  overview:\n") {
		t.Fatalf("override not applied:\n%s", facts)
	}
}

// Scenario: tfdoc upgrade. The copy does not follow later preset changes.
func TestPresetsAreCopiedNotReferenced(t *testing.T) {
	repo := terraformOnly(t)
	changed := fstest.MapFS{
		"s3/mapping.yaml": {Data: []byte("resources:\n  - provider: hashicorp/aws\n    type: aws_s3_bucket\n    service: s3\n")},
		"s3/sla.yaml":     {Data: []byte("services: []\n")},
		"s3/examples.md":  {Data: []byte("# changed\n")},
	}
	if _, err := scaffold.Init(scaffold.InitOptions{Root: repo, Presets: []string{"s3"}, PresetFS: presets.FS, Templates: templates.FS}); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(filepath.Join(repo, ".tfdoc/mapping.yaml"))
	if _, err := scaffold.Init(scaffold.InitOptions{Root: repo, Presets: []string{"s3"}, PresetFS: changed, Templates: templates.FS}); err != nil {
		t.Fatal(err)
	}
	after, _ := os.ReadFile(filepath.Join(repo, ".tfdoc/mapping.yaml"))
	if string(before) != string(after) {
		t.Fatal("a newer preset changed the repository's mapping")
	}
}

// Scenario: Security groups with VPC (one preset per resource type), and
// every built-in preset is valid.
func TestBuiltInPresetsAreValidAndDisjoint(t *testing.T) {
	if err := scaffold.CheckPresets(presets.FS); err != nil {
		t.Fatal(err)
	}
	overlapping := fstest.MapFS{
		"vpc/mapping.yaml": {Data: []byte("resources:\n  - {provider: hashicorp/aws, type: aws_security_group, service: vpc}\n")},
		"sg/mapping.yaml":  {Data: []byte("resources:\n  - {provider: hashicorp/aws, type: aws_security_group, service: security_group}\n")},
	}
	if err := scaffold.CheckPresets(overlapping); err == nil || !strings.Contains(err.Error(), "aws_security_group") {
		t.Fatalf("overlap not detected: %v", err)
	}
}

// Combining presets keeps every section, including not-applicable chapters.
func TestMappingYAMLCombinesPresets(t *testing.T) {
	fsys := fstest.MapFS{
		"a/mapping.yaml": {Data: []byte("# header\nnot_applicable:\n  - {service: a, chapter: scalability, reason: なし}\n\nresources:\n  - {provider: hashicorp/aws, type: aws_a, service: a}\n")},
		"b/mapping.yaml": {Data: []byte("resources:\n  - {provider: hashicorp/aws, type: aws_b, service: b}\n")},
	}
	out, err := scaffold.MappingYAML(fsys, []string{"a", "b"})
	if err != nil {
		t.Fatal(err)
	}
	m, err := config.Decode[config.Mapping](config.KindMapping, "combined", []byte(out))
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if len(m.Resources) != 2 || len(m.NotApplicable) != 1 || m.NotApplicable[0].Reason != "なし" {
		t.Fatalf("combined = %+v\n%s", m, out)
	}
}

// Task 7.2: the S3 preset is the fixture's mapping and catalog, and its
// examples are the fixture document that passes check.
func TestS3PresetMatchesFixture(t *testing.T) {
	fixture := filepath.Join("..", "..", "testdata", "repos", "s3-basic")
	for _, pair := range [][2]string{{"mapping.yaml", ".tfdoc/mapping.yaml"}, {"sla.yaml", ".tfdoc/sla.yaml"}, {"examples.md", "docs/services/prod/s3.md"}} {
		want, _ := fs.ReadFile(presets.FS, "s3/"+pair[0])
		got, _ := os.ReadFile(filepath.Join(fixture, pair[1]))
		if string(want) != string(got) {
			t.Errorf("presets/s3/%s differs from the fixture's %s", pair[0], pair[1])
		}
	}
	combined, err := scaffold.MappingYAML(presets.FS, []string{"s3"})
	if err != nil {
		t.Fatal(err)
	}
	a, _ := config.Decode[config.Mapping](config.KindMapping, "combined", []byte(combined))
	raw, _ := fs.ReadFile(presets.FS, "s3/mapping.yaml")
	b, _ := config.Decode[config.Mapping](config.KindMapping, "preset", raw)
	if !reflect.DeepEqual(a, b) {
		t.Fatal("init's copy of the S3 preset differs from the preset")
	}
}

// Task 12.3: the README quick start runs as written on the fixture.
func TestReadmeQuickStart(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	readme := string(b)
	start := strings.Index(readme, "## Quick start")
	block := readme[start:]
	block = block[strings.Index(block, "```sh\n")+6:]
	block = block[:strings.Index(block, "```")]
	repo := terraformOnly(t)
	for _, line := range strings.Split(strings.TrimSpace(block), "\n") {
		args := strings.Fields(line)
		if args[0] != "tfdoc" {
			t.Fatalf("quick start line %q is not a tfdoc command", line)
		}
		if _, errOut, code := run(t, append(args[1:], "--repo", repo)...); code != 0 {
			t.Fatalf("%s: exit %d %s", line, code, errOut)
		}
	}
	for _, cmd := range []string{"tfdoc check", "tfdoc lock"} {
		if !strings.Contains(readme, cmd) {
			t.Fatalf("README lacks %s", cmd)
		}
	}
}
