package cli

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const testMapping = `resources:
  - provider: hashicorp/aws
    type: aws_s3_bucket_server_side_encryption_configuration
    service: s3
    attributes:
      - path: rule.apply_server_side_encryption_by_default.kms_master_key_id
        chapter: security
        fact: kms_key
    ignore: [bucket, rule.apply_server_side_encryption_by_default.sse_algorithm]
  - provider: hashicorp/aws
    type: aws_s3_bucket_lifecycle_configuration
    service: s3
    attributes:
      - path: rule.noncurrent_version_expiration.noncurrent_days
        chapter: backup_restore
        fact: noncurrent_days
`

const testConfig = `environments:
  - name: prod
    root: .
    tfvars: [envs/prod.tfvars]
  - name: stg
    root: .
    tfvars: [envs/stg.tfvars]
`

// copyFixture copies the S3 fixture into a temporary repository with a
// minimal .tfdoc configuration.
func copyFixture(t *testing.T) string {
	t.Helper()
	src := filepath.Join("..", "..", "testdata", "repos", "s3-basic")
	dst := t.TempDir()
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(dst, rel), 0o755)
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dst, rel), data, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dst, ".tfdoc"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{"config.yaml": testConfig, "mapping.yaml": testMapping} {
		if err := os.WriteFile(filepath.Join(dst, ".tfdoc", name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dst
}

func run(t *testing.T, args ...string) (string, string, int) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := Execute(args, &out, &errOut)
	return out.String(), errOut.String(), code
}

func TestScanWritesFactsForAllEnvironments(t *testing.T) {
	repo := copyFixture(t)
	out, errOut, code := run(t, "scan", "--repo", repo)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	for _, f := range []string{"docs/services/prod/s3.facts.yaml", "docs/services/stg/s3.facts.yaml"} {
		if !strings.Contains(out, "updated "+f) {
			t.Fatalf("output %q does not report %s", out, f)
		}
	}
	// Second scan: no changes.
	out, _, _ = run(t, "scan", "--repo", repo)
	if !strings.Contains(out, "facts are up to date") {
		t.Fatalf("second scan output = %q", out)
	}
}

func TestScanWithPlanJSON(t *testing.T) {
	repo := copyFixture(t)
	plan := filepath.Join("..", "facts", "testdata", "plan-prod.json")
	abs, _ := filepath.Abs(plan)
	_, errOut, code := run(t, "scan", "--repo", repo, "--env", "prod", "--plan-json", abs)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	data, err := os.ReadFile(filepath.Join(repo, "docs/services/prod/s3.facts.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(data)
	if !strings.Contains(s, "origin: plan") || !strings.Contains(s, "key/1234abcd") {
		t.Fatalf("plan value not used:\n%s", s)
	}
	if strings.Contains(s, "key/secret") || !strings.Contains(s, "sensitive: true") {
		t.Fatalf("sensitive value not masked:\n%s", s)
	}
	if _, err := os.Stat(filepath.Join(repo, "docs/services/stg/s3.facts.yaml")); err == nil {
		t.Fatal("--env prod must not scan stg")
	}
}

func TestScanPlanJSONRequiresEnv(t *testing.T) {
	repo := copyFixture(t)
	_, errOut, code := run(t, "scan", "--repo", repo, "--plan-json", "plan.json")
	if code == 0 || !strings.Contains(errOut, "--plan-json requires --env") {
		t.Fatalf("exit %d, stderr %q", code, errOut)
	}
}

func TestScanReportsUnmappedAsJSON(t *testing.T) {
	repo := copyFixture(t)
	out, errOut, code := run(t, "scan", "--repo", repo, "--env", "stg", "--format", "json")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	var res struct {
		Unmapped []struct{ Env, Address, Path string }
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("invalid JSON %q: %v", out, err)
	}
	found := false
	for _, u := range res.Unmapped {
		if u.Path == "rule[0].bucket_key_enabled" {
			found = true
		}
	}
	if !found {
		t.Fatalf("unmapped = %+v, want rule[0].bucket_key_enabled", res.Unmapped)
	}
}
