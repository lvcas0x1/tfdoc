package cli

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lvcas0x1/tfdoc/internal/config"
	"github.com/lvcas0x1/tfdoc/internal/scaffold"
	"github.com/lvcas0x1/tfdoc/presets"
)

// presetSamples holds one sample Terraform repository per preset. The S3
// preset uses testdata/repos/s3-basic instead (TestS3PresetMatchesFixture).
var presetSamples = filepath.Join("..", "..", "testdata", "presets")

// copyDir copies src into a new temporary directory.
func copyDir(t *testing.T, src string) string {
	t.Helper()
	dst := t.TempDir()
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		if d.IsDir() {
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

// Requirement "Writing examples per chapter": every preset's examples pass
// tfdoc check against the preset's sample Terraform. The sample repository
// is initialized with only that preset, scanned, given examples.md as its
// prod document, and locked; check must then report no errors.
func TestPresetExamplesPassCheck(t *testing.T) {
	ids, err := scaffold.PresetIDs(presets.FS)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range ids {
		if id == "s3" {
			continue
		}
		t.Run(id, func(t *testing.T) {
			sample := filepath.Join(presetSamples, id)
			if _, err := os.Stat(filepath.Join(sample, "envs", "prod.tfvars")); err != nil {
				t.Fatalf("preset %s has no sample Terraform with envs/prod.tfvars under testdata/presets/%s", id, id)
			}
			repo := copyDir(t, sample)
			if _, errOut, code := run(t, "init", "--repo", repo, "--preset", id, "--owner", "@example/platform"); code != 0 {
				t.Fatalf("init: %s", errOut)
			}
			if _, errOut, code := run(t, "scan", "--repo", repo); code != 0 {
				t.Fatalf("scan: %s", errOut)
			}
			examples, err := fs.ReadFile(presets.FS, id+"/examples.md")
			if err != nil {
				t.Fatal(err)
			}
			fm := presetFrontMatter(t, examples)
			if fm.Env != "prod" {
				t.Fatalf("examples.md env = %q, want prod", fm.Env)
			}
			doc := filepath.Join(repo, "docs", "services", "prod", fm.Service+".md")
			if err := os.WriteFile(doc, examples, 0o644); err != nil {
				t.Fatal(err)
			}
			lockOut, lockErr, _ := run(t, "lock", "--repo", repo)
			out, _, _ := run(t, "check", "--repo", repo, "--format", "json")
			var rep struct {
				Findings []struct{ Severity, Check, Chapter, File, Message string }
			}
			if err := json.Unmarshal([]byte(out), &rep); err != nil {
				t.Fatalf("%v\n%s", err, out)
			}
			for _, f := range rep.Findings {
				if f.Severity == "error" {
					t.Errorf("%s %s %s: %s", f.Check, f.File, f.Chapter, f.Message)
				}
			}
			if t.Failed() {
				t.Logf("lock: %s%s", lockOut, lockErr)
			}
		})
	}
}

func presetFrontMatter(t *testing.T, doc []byte) config.FrontMatter {
	t.Helper()
	s := string(doc)
	if !strings.HasPrefix(s, "---\n") {
		t.Fatal("examples.md has no front matter")
	}
	end := strings.Index(s[4:], "\n---\n")
	fm, err := config.Decode[config.FrontMatter](config.KindFrontMatter, "examples.md", []byte(s[4:4+end+1]))
	if err != nil {
		t.Fatal(err)
	}
	return *fm
}

// Requirement "Built-in service presets": the 24 services of the spec.
func TestAllSpecifiedPresetsExist(t *testing.T) {
	want := []string{"athena", "aurora", "backup", "cloudfront", "config", "controltower", "directoryservice", "ec2", "elasticache", "glue", "guardduty", "iam", "identitycenter", "notifications", "organizations", "rosa", "route53", "s3", "securitygroup", "securityhub", "transitgateway", "vpc", "waf", "workspaces"}
	ids, err := scaffold.PresetIDs(presets.FS)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(ids, ",") != strings.Join(want, ",") {
		t.Fatalf("presets = %v\nwant     %v", ids, want)
	}
	for _, id := range want {
		for _, f := range []string{"mapping.yaml", "sla.yaml", "examples.md"} {
			if _, err := fs.Stat(presets.FS, id+"/"+f); err != nil {
				t.Errorf("preset %s lacks %s", id, f)
			}
		}
	}
}
