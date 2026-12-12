package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lvcas0x1/tfdoc/internal/check"
	"github.com/lvcas0x1/tfdoc/internal/importer"
)

const legacy = "legacy/s3-design.md"

func collect(t *testing.T, repo string) *importer.Bundle {
	t.Helper()
	res, err := ImportCollect(repo, []string{legacy})
	if err != nil {
		t.Fatal(err)
	}
	return res.Bundle
}

func stmt(t *testing.T, b *importer.Bundle, text string) importer.Statement {
	t.Helper()
	for _, s := range b.Statements {
		if strings.Contains(s.Text, text) {
			return s
		}
	}
	t.Fatalf("no statement containing %q", text)
	return importer.Statement{}
}

// Scenario: Existing design document.
func TestImportCollectMarkdown(t *testing.T) {
	b := collect(t, copyRepo(t))
	for text, want := range map[string]struct {
		kind string
		line int
	}{
		"S3 設計書（旧版）":    {importer.KindHeading, 1},
		"運用負荷が低いため":     {importer.KindParagraph, 5},
		"旧バージョンは 7 日保持": {importer.KindListItem, 9},
		"バージョニング | 有効":  {importer.KindTableRow, 14},
	} {
		s := stmt(t, b, text)
		if s.Kind != want.kind || s.Line != want.line || s.File != legacy || s.ID == "" {
			t.Errorf("%q = %+v, want kind %s line %d", text, s, want.kind, want.line)
		}
	}
	// IDs are stable across runs.
	again := collect(t, copyRepo(t))
	if stmt(t, again, "運用負荷").ID != stmt(t, b, "運用負荷").ID {
		t.Fatal("statement IDs changed between runs")
	}
}

// Scenario: Comment above an attribute.
func TestImportCollectTerraformComments(t *testing.T) {
	repo := copyRepo(t)
	edit(t, repo, "modules/s3-bucket/main.tf", "  block_public_acls       = true", "  # 公開アクセスは禁止する\n  block_public_acls       = true")
	b := collect(t, repo)
	s := stmt(t, b, "公開アクセスは禁止する")
	if s.Kind != importer.KindComment || !strings.HasSuffix(s.Address, "aws_s3_bucket_public_access_block.this") || s.Attribute != "block_public_acls" {
		t.Fatalf("comment statement = %+v", s)
	}
	trailing := stmt(t, b, "監査要件")
	if trailing.Attribute != "rule.noncurrent_version_expiration.noncurrent_days" {
		t.Fatalf("trailing comment = %+v", trailing)
	}
	block := stmt(t, b, "Audit requirement")
	if block.Address != "" || block.Line == 0 {
		t.Fatalf("comment above a block = %+v", block)
	}
}

func writeClaims(t *testing.T, repo string, b *importer.Bundle, overrides map[string]string, skip string) {
	t.Helper()
	var sb strings.Builder
	sb.WriteString("claims:\n")
	for _, s := range b.Statements {
		if skip != "" && strings.Contains(s.Text, skip) {
			continue
		}
		claim := "    disposition: discard\n    reason: covered by Terraform comments"
		for text, c := range overrides {
			if strings.Contains(s.Text, text) {
				claim = c
			}
		}
		sb.WriteString("  - id: " + s.ID + "\n" + claim + "\n")
	}
	write(t, repo, importer.ClaimsPath, sb.String())
}

var legacyClaims = map[string]string{
	"旧バージョンは 7 日保持": "    disposition: chapter\n    env: prod\n    service: s3\n    chapter: backup_restore\n    fact: backup_restore.noncurrent_days__data\n    claimed: \"7 日\"",
	"RPO":           "    disposition: declared\n    declared: rpo_minutes\n    claimed: \"5 分\"",
	"運用負荷が低いため":     "    disposition: chapter\n    env: prod\n    service: s3\n    chapter: service_selection",
	"バージョニング | 有効":  "    disposition: chapter\n    env: prod\n    service: s3\n    chapter: backup_restore\n    fact: backup_restore.versioning_status__data\n    claimed: 有効",
}

// Scenarios: Legacy document states an outdated value; Value not in Terraform.
func TestImportVerify(t *testing.T) {
	repo := copyRepo(t)
	b := collect(t, repo)
	writeClaims(t, repo, b, legacyClaims, "")
	res, err := ImportVerify(repo)
	if err != nil {
		t.Fatal(err)
	}
	if res.Result.Failed() {
		t.Fatalf("verify failed: %+v", res.Result)
	}
	status := map[string]importer.Item{}
	for _, it := range res.Result.Items {
		status[it.Text] = it
	}
	mm := status["旧バージョンは 7 日保持する。"]
	if mm.Status != importer.Mismatch || mm.Actual != int64(90) || mm.File != legacy || mm.Line != 9 {
		t.Fatalf("outdated value = %+v", mm)
	}
	if st := status["目標復旧時点（RPO）は 5 分とする。"].Status; st != importer.NoFact {
		t.Fatalf("RPO status = %s, want no-fact", st)
	}
	if st := status["バージョニング | 有効"].Status; st != importer.Match {
		t.Fatalf("labelled value status = %s, want match", st)
	}
	report, _ := os.ReadFile(filepath.Join(repo, importer.ReportPath))
	if !strings.Contains(string(report), "## Mismatches") || !strings.Contains(string(report), "`legacy/s3-design.md:9`") || !strings.Contains(string(report), "**undecided**") {
		t.Fatalf("report:\n%s", report)
	}
}

// Scenario: Unclassified statement.
func TestImportVerifyUnclassified(t *testing.T) {
	repo := copyRepo(t)
	b := collect(t, repo)
	writeClaims(t, repo, b, legacyClaims, "運用負荷")
	res, err := ImportVerify(repo)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Result.Failed() || len(res.Result.Unclassified) != 1 || res.Result.Unclassified[0] != stmt(t, b, "運用負荷").ID {
		t.Fatalf("unclassified = %v", res.Result.Unclassified)
	}
}

// Scenario: Unresolved mismatch (check, human) and resolution.
func TestCheckReportsUnresolvedImportMismatch(t *testing.T) {
	repo := copyRepo(t)
	b := collect(t, repo)
	writeClaims(t, repo, b, legacyClaims, "")
	expect(t, runCheck(t, repo), check.CheckImport, check.Error, check.Human, "says 7 日 but prod/s3 backup_restore.noncurrent_days__data is 90")
	resolved := map[string]string{}
	for k, v := range legacyClaims {
		resolved[k] = v
	}
	resolved["旧バージョンは 7 日保持"] += "\n    resolution: doc_wrong"
	writeClaims(t, repo, b, resolved, "")
	for _, f := range runCheck(t, repo).Findings {
		if f.Check == check.CheckImport && f.Severity == check.Error {
			t.Fatalf("resolved mismatch still reported: %s", f.Message)
		}
	}
}

func TestCheckWarnsOnAcceptedImportedChapter(t *testing.T) {
	repo := copyRepo(t)
	b := collect(t, repo)
	writeClaims(t, repo, b, legacyClaims, "")
	expect(t, runCheck(t, repo), check.CheckImport, check.Warning, check.Human, "imported chapters start proposed or draft")
}

// Facts never come from imported text.
func TestImportDoesNotChangeFacts(t *testing.T) {
	repo := copyRepo(t)
	before, _ := os.ReadFile(filepath.Join(repo, "docs/services/prod/s3.facts.yaml"))
	b := collect(t, repo)
	writeClaims(t, repo, b, legacyClaims, "")
	if _, err := ImportVerify(repo); err != nil {
		t.Fatal(err)
	}
	scan(t, repo)
	after, _ := os.ReadFile(filepath.Join(repo, "docs/services/prod/s3.facts.yaml"))
	if string(before) != string(after) {
		t.Fatal("import changed the facts file")
	}
}

func TestImportVerifyInvalidClaims(t *testing.T) {
	repo := copyRepo(t)
	b := collect(t, repo)
	bad := map[string]string{}
	for k, v := range legacyClaims {
		bad[k] = v
	}
	bad["運用負荷が低いため"] = "    disposition: keep"
	writeClaims(t, repo, b, bad, "")
	res, err := ImportVerify(repo)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Result.Failed() || !strings.Contains(strings.Join(res.Result.Invalid, " "), `unknown disposition "keep"`) {
		t.Fatalf("invalid = %v", res.Result.Invalid)
	}
}
