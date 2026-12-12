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

// copyRepo copies the S3 fixture, including its .tfdoc configuration, into
// a temporary directory.
func copyRepo(t *testing.T) string {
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
	return dst
}

// copyFixture copies the S3 fixture and replaces its configuration with a
// minimal one, so tests control the mapping.
func copyFixture(t *testing.T) string {
	t.Helper()
	dst := copyRepo(t)
	if err := os.Remove(filepath.Join(dst, ".tfdoc", "sla.yaml")); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(dst, "docs")); err != nil {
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

// Scenario: Lines inserted above a value. Link targets follow; text does not change.
func TestScanFollowsMovedSources(t *testing.T) {
	repo := copyFixture(t)
	doc := filepath.Join(repo, "docs", "services", "prod", "s3.md")
	if err := os.MkdirAll(filepath.Dir(doc), 0o755); err != nil {
		t.Fatal(err)
	}
	const before = "旧バージョンは[90 日間](../../../envs/prod.tfvars#L8 \"tf:backup_restore.noncurrent_days__data\")保持する。\n"
	if err := os.WriteFile(doc, []byte(before), 0o644); err != nil {
		t.Fatal(err)
	}
	tfvars := filepath.Join(repo, "envs", "prod.tfvars")
	orig, _ := os.ReadFile(tfvars)
	if err := os.WriteFile(tfvars, append([]byte("# a\n# b\n# c\n"), orig...), 0o644); err != nil {
		t.Fatal(err)
	}
	out, errOut, code := run(t, "scan", "--repo", repo, "--env", "prod")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	if !strings.Contains(out, "updated docs/services/prod/s3.md") {
		t.Fatalf("output %q does not report the document", out)
	}
	got, _ := os.ReadFile(doc)
	want := strings.Replace(before, "prod.tfvars#L8", "prod.tfvars#L11", 1)
	if string(got) != want {
		t.Fatalf("document = %q, want %q", got, want)
	}
}

func TestScanAppliesSLACatalog(t *testing.T) {
	repo := copyFixture(t)
	catalog := `services:
  - service: s3
    select: all
    commitments:
      - name: S3 Standard
        uptime_percent: 99.9
        publisher: AWS
        source_url: https://aws.amazon.com/s3/sla/
        checked_last_updated: "2025-01-01"
`
	if err := os.WriteFile(filepath.Join(repo, ".tfdoc", "sla.yaml"), []byte(catalog), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, errOut, code := run(t, "scan", "--repo", repo, "--env", "stg"); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	data, _ := os.ReadFile(filepath.Join(repo, "docs/services/stg/s3.facts.yaml"))
	if !strings.Contains(string(data), "commitment__s3_standard:") || !strings.Contains(string(data), "origin: sla_catalog") {
		t.Fatalf("SLA facts missing:\n%s", data)
	}
}

// Task 3.9: the MVP S3 mapping covers every attribute of the fixture and
// yields facts for every chapter that has S3 attributes.
func TestScanMVPS3Mapping(t *testing.T) {
	repo := copyRepo(t)
	out, errOut, code := run(t, "scan", "--repo", repo, "--format", "json")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	var res struct {
		Unmapped []struct{ Env, Address, Path string }
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatal(err)
	}
	if len(res.Unmapped) != 0 {
		t.Fatalf("unmapped attributes: %+v", res.Unmapped)
	}
	data, err := os.ReadFile(filepath.Join(repo, "docs/services/prod/s3.facts.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(data)
	for _, want := range []string{
		"  overview:\n", "  backup_restore:\n", "  availability:\n", "  security:\n", "  sla:\n",
		"bucket_name__data:", "versioning_status__data:", "noncurrent_days__data:", "replica_bucket__data:",
		"block_public_acls__logs:", "commitment__standard_classes:", "commitment__infrequent_access_classes:",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("prod facts missing %q", want)
		}
	}
	stg, _ := os.ReadFile(filepath.Join(repo, "docs/services/stg/s3.facts.yaml"))
	if strings.Contains(string(stg), "replica_bucket") {
		t.Error("stg has no replication (count = 0) but has replication facts")
	}
}

// Scenarios: Only warnings (exit 0) and JSON output.
func TestCheckCommandJSONAndExitCode(t *testing.T) {
	repo := copyRepo(t)
	out, errOut, code := run(t, "check", "--repo", repo, "--format", "json")
	if code != 0 {
		t.Fatalf("exit %d (warnings only must exit 0): %s %s", code, out, errOut)
	}
	var rep struct {
		Findings []struct {
			Severity, Assignee, Check, Env, Service, Chapter, File, Message string
			Line                                                            int
		}
		Errors, Warnings int
	}
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, out)
	}
	if rep.Errors != 0 || rep.Warnings == 0 {
		t.Fatalf("errors=%d warnings=%d", rep.Errors, rep.Warnings)
	}
	f := rep.Findings[0]
	if f.Severity == "" || f.Assignee == "" || f.Check == "" || f.Env == "" || f.Service == "" || f.File == "" || f.Line == 0 || f.Message == "" {
		t.Fatalf("finding lacks fields: %+v", f)
	}
	doc := filepath.Join(repo, "docs/services/prod/s3.md")
	b, _ := os.ReadFile(doc)
	if err := os.WriteFile(doc, []byte(strings.Replace(string(b), "[90 日間]", "[7 日間]", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	out, _, code = run(t, "check", "--repo", repo)
	if code == 0 || !strings.Contains(out, "error (fact-link, agent)") {
		t.Fatalf("exit %d, output:\n%s", code, out)
	}
}

func TestDriftCommand(t *testing.T) {
	repo := copyRepo(t)
	plan, _ := filepath.Abs(filepath.Join("..", "drift", "testdata", "drift-prod.json"))
	out, errOut, code := run(t, "drift", "--repo", repo, "--env", "prod", "--plan-json", plan, "--format", "json")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	var res struct {
		File   string
		Report struct {
			Entries []struct{ Fingerprint string }
		}
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatal(err)
	}
	if res.File != "docs/status/prod/drift.md" || len(res.Report.Entries) != 3 || res.Report.Entries[0].Fingerprint == "" {
		t.Fatalf("result = %+v", res)
	}
	md, err := os.ReadFile(filepath.Join(repo, res.File))
	if err != nil || !strings.Contains(string(md), "# Drift: prod") {
		t.Fatalf("drift.md: %v\n%s", err, md)
	}
	if _, errOut, code := run(t, "drift", "--repo", repo, "--env", "dev", "--plan-json", plan); code == 0 || !strings.Contains(errOut, `"dev" is not in`) {
		t.Fatalf("unknown env: exit %d %s", code, errOut)
	}
}

// Task 13.6: the commands in docs/import.md run as written on the fixture.
func TestImportDocCommands(t *testing.T) {
	doc, err := os.ReadFile(filepath.Join("..", "..", "docs", "import.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"tfdoc scan\n", "tfdoc import collect --from legacy/s3-design.md\n", "tfdoc import verify\n"} {
		if !strings.Contains(string(doc), want) {
			t.Fatalf("docs/import.md lacks %q", want)
		}
	}
	repo := copyRepo(t)
	for _, args := range [][]string{{"scan"}, {"import", "collect", "--from", "legacy/s3-design.md"}} {
		if _, errOut, code := run(t, append(args, "--repo", repo)...); code != 0 {
			t.Fatalf("tfdoc %v: exit %d %s", args, code, errOut)
		}
	}
	// Classify everything as discarded so verify passes, then run it as written.
	b, _ := os.ReadFile(filepath.Join(repo, ".tfdoc/import/bundle.json"))
	var bundle struct{ Statements []struct{ ID string } }
	if err := json.Unmarshal(b, &bundle); err != nil {
		t.Fatal(err)
	}
	var sb strings.Builder
	sb.WriteString("claims:\n")
	for _, s := range bundle.Statements {
		sb.WriteString("  - id: " + s.ID + "\n    disposition: discard\n    reason: test\n")
	}
	if err := os.WriteFile(filepath.Join(repo, ".tfdoc/import/claims.yaml"), []byte(sb.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	out, errOut, code := run(t, "import", "verify", "--repo", repo)
	if code != 0 || !strings.Contains(out, ".tfdoc/import/report.md") {
		t.Fatalf("tfdoc import verify: exit %d\n%s%s", code, out, errOut)
	}
}
