package app

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lvcas0x1/tfdoc/internal/check"
)

// copyRepo copies the S3 fixture repository to a temporary directory.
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

// edit replaces old with new exactly once in a repository file.
func edit(t *testing.T, repo, rel, old, new string) {
	t.Helper()
	p := filepath.Join(repo, filepath.FromSlash(rel))
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(b), old) != 1 {
		t.Fatalf("%s: %q occurs %d times", rel, old, strings.Count(string(b), old))
	}
	if err := os.WriteFile(p, []byte(strings.Replace(string(b), old, new, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
}

func write(t *testing.T, repo, rel, content string) {
	t.Helper()
	p := filepath.Join(repo, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func runCheck(t *testing.T, repo string) *check.Report {
	t.Helper()
	rep, err := Check(CheckOptions{RepoRoot: repo})
	if err != nil {
		t.Fatal(err)
	}
	return rep
}

// expect asserts a finding with the given check, severity, and assignee
// whose message contains msg.
func expect(t *testing.T, rep *check.Report, name string, sev check.Severity, who check.Assignee, msg string) check.Finding {
	t.Helper()
	for _, f := range rep.Findings {
		if f.Check == name && f.Severity == sev && f.Assignee == who && strings.Contains(f.Message, msg) {
			return f
		}
	}
	var got []string
	for _, f := range rep.Findings {
		got = append(got, string(f.Severity)+" "+f.Check+": "+f.Message)
	}
	t.Fatalf("no %s %s finding for %s containing %q; got:\n%s", sev, name, who, msg, strings.Join(got, "\n"))
	return check.Finding{}
}

const prodDoc = "docs/services/prod/s3.md"

// Scenario: Only warnings.
func TestCheckFixturePassesWithWarnings(t *testing.T) {
	rep := runCheck(t, copyRepo(t))
	if rep.HasErrors() {
		t.Fatalf("fixture has errors: %+v", rep.Findings)
	}
	expect(t, rep, check.CheckPending, check.Warning, check.Human, `"移行性" is draft`)
	expect(t, rep, check.CheckUnknownFact, check.Warning, check.Human, "security.kms_key__data")
}

// Scenario: Extra chapter.
func TestCheckExtraChapter(t *testing.T) {
	repo := copyRepo(t)
	edit(t, repo, prodDoc, "## 9. セキュリティ", "## 補足\n\n補足する。\n\n## 9. セキュリティ")
	f := expect(t, runCheck(t, repo), check.CheckStructure, check.Error, check.Agent, `"補足"`)
	if f.File != prodDoc || f.Line == 0 {
		t.Fatalf("finding location = %s:%d", f.File, f.Line)
	}
}

func TestCheckChapterOrderAndMissing(t *testing.T) {
	repo := copyRepo(t)
	edit(t, repo, prodDoc, "## 5. 性能\n\nS3 はリクエスト量に応じて自動で処理能力を拡張するため、性能の設定は持たない。\n\n", "")
	edit(t, repo, prodDoc, "## 1. 概要", "## 拡張性\n\n上限なし。\n\n## 1. 概要")
	edit(t, repo, prodDoc, "## 6. 拡張性\n\n保存容量に上限を設けず、利用量に応じて課金される。\n\n", "")
	rep := runCheck(t, repo)
	expect(t, rep, check.CheckStructure, check.Error, check.Agent, `"性能" (performance) is missing`)
	expect(t, rep, check.CheckStructure, check.Error, check.Agent, `"概要" is out of order`)
}

// Scenario: required facts (the SLA chapter must link every commitment).
func TestCheckRequiredFact(t *testing.T) {
	repo := copyRepo(t)
	edit(t, repo, prodDoc, `[Infrequent access classes](https://aws.amazon.com/s3/sla/ "tf:sla.commitment__infrequent_access_classes")`, "低頻度アクセス用の区分")
	expect(t, runCheck(t, repo), check.CheckRequired, check.Error, check.Agent, `"sla.commitment__infrequent_access_classes"`)
}

// Scenario: Value mismatch.
func TestCheckValueMismatch(t *testing.T) {
	repo := copyRepo(t)
	edit(t, repo, prodDoc, `旧バージョンは[90 日間]`, `旧バージョンは[7 日間]`)
	expect(t, runCheck(t, repo), check.CheckFactLink, check.Error, check.Agent, `"7 日間" does not match fact "backup_restore.noncurrent_days__data" = 90`)
}

// Scenario: Fact in the wrong chapter.
func TestCheckFactInWrongChapter(t *testing.T) {
	repo := copyRepo(t)
	edit(t, repo, prodDoc, "キーは[KMS キー]", "旧版は[90 日](../../../envs/prod.tfvars#L8 \"tf:backup_restore.noncurrent_days__data\")残し、キーは[KMS キー]")
	expect(t, runCheck(t, repo), check.CheckFactLink, check.Error, check.Agent, `belongs to chapter "backup_restore", not "security"`)
}

func TestCheckUnknownFactID(t *testing.T) {
	repo := copyRepo(t)
	edit(t, repo, prodDoc, `"tf:security.sse_algorithm__data"`, `"tf:security.sse_algo"`)
	expect(t, runCheck(t, repo), check.CheckFactLink, check.Error, check.Agent, `fact "security.sse_algo" does not exist`)
}

// Scenario: Unlinked number; Chapter number in heading is exempt.
func TestCheckBareValue(t *testing.T) {
	repo := copyRepo(t)
	edit(t, repo, prodDoc, "目標復旧時点は", "保持期間は 14 日とする。目標復旧時点は")
	rep := runCheck(t, repo)
	expect(t, rep, check.CheckBareValue, check.Error, check.Agent, `"14"`)
	for _, f := range rep.Findings {
		if f.Check == check.CheckBareValue && (strings.Contains(f.Message, `"7"`) || strings.Contains(f.Message, `"001"`)) {
			t.Fatalf("heading number or ADR ID reported: %s", f.Message)
		}
	}
}

func TestCheckBareKnownString(t *testing.T) {
	repo := copyRepo(t)
	edit(t, repo, prodDoc, "S3 はリクエスト量", "STANDARD_IA と S3 はリクエスト量")
	expect(t, runCheck(t, repo), check.CheckBareValue, check.Error, check.Agent, `"STANDARD_IA"`)
}

func TestCheckBareValueAllowPattern(t *testing.T) {
	repo := copyRepo(t)
	edit(t, repo, prodDoc, "目標復旧時点は", "2026年に見直す。目標復旧時点は")
	if !runCheck(t, repo).HasErrors() {
		t.Fatal("expected a bare-value error before the allow pattern")
	}
	edit(t, repo, ".tfdoc/config.yaml", "environments:", "bare_value_allow: ['20[0-9]{2}年']\nenvironments:")
	if rep := runCheck(t, repo); rep.HasErrors() {
		t.Fatalf("allow pattern not applied: %+v", rep.Findings)
	}
}

// Scenario: Unmapped attribute.
func TestCheckUnmappedAttribute(t *testing.T) {
	repo := copyRepo(t)
	edit(t, repo, "modules/s3-bucket/main.tf", "  bucket = var.name\n}", "  bucket        = var.name\n  force_destroy = true\n}")
	f := expect(t, runCheck(t, repo), check.CheckUnmapped, check.Error, check.Human, "force_destroy")
	if f.File != "modules/s3-bucket/main.tf" || f.Line == 0 {
		t.Fatalf("location = %s:%d", f.File, f.Line)
	}
}

func TestCheckStaleFactsFile(t *testing.T) {
	repo := copyRepo(t)
	edit(t, repo, "envs/prod.tfvars", "noncurrent_days      = 90", "noncurrent_days      = 120")
	rep := runCheck(t, repo)
	expect(t, rep, check.CheckFactsFile, check.Error, check.Agent, "run tfdoc scan")
	expect(t, rep, check.CheckFactLink, check.Error, check.Agent, "= 120")
}

// Scenario: Service removed from Terraform (orphaned document).
func TestCheckOrphanedDocument(t *testing.T) {
	repo := copyRepo(t)
	write(t, repo, "docs/services/prod/aurora.md", "---\nenv: prod\nservice: aurora\nchapters: {}\n---\n")
	expect(t, runCheck(t, repo), check.CheckOrphan, check.Error, check.Human, "decide whether to delete")
}

// Scenario: Proposed ADR is a warning only.
func TestCheckProposedADR(t *testing.T) {
	repo := copyRepo(t)
	edit(t, repo, prodDoc, "- status: accepted", "- status: proposed")
	rep := runCheck(t, repo)
	expect(t, rep, check.CheckPending, check.Warning, check.Human, "ADR-s3-001 is proposed")
	if rep.HasErrors() {
		t.Fatalf("a proposed ADR must not be an error: %+v", rep.Findings)
	}
}

func TestCheckInvalidADR(t *testing.T) {
	repo := copyRepo(t)
	edit(t, repo, prodDoc, "- status: accepted", "- status: approved")
	expect(t, runCheck(t, repo), check.CheckADR, check.Error, check.Agent, `status "approved"`)
}

func TestCheckDeclaredValue(t *testing.T) {
	repo := copyRepo(t)
	edit(t, repo, prodDoc, "[15 分](#declared", "[30 分](#declared")
	expect(t, runCheck(t, repo), check.CheckFactLink, check.Error, check.Agent, "declared rpo_minutes = 15")
}

func TestCheckNotApplicableChapter(t *testing.T) {
	repo := copyRepo(t)
	edit(t, repo, ".tfdoc/mapping.yaml", "resources:", "not_applicable:\n  - {service: s3, chapter: performance, reason: 性能の設定を持たない}\nresources:")
	expect(t, runCheck(t, repo), check.CheckNotApplicable, check.Error, check.Agent, "性能の設定を持たない")
	edit(t, repo, prodDoc, "性能の設定は持たない。", "性能の設定を持たない。")
	edit(t, repo, "docs/services/stg/s3.md", "性能の設定は持たない。", "性能の設定を持たない。")
	if rep := runCheck(t, repo); rep.HasErrors() {
		t.Fatalf("stating the reason must satisfy the check: %+v", rep.Findings)
	}
}

func TestCheckFrontMatterMismatch(t *testing.T) {
	repo := copyRepo(t)
	edit(t, repo, prodDoc, "env: prod", "env: stg")
	expect(t, runCheck(t, repo), check.CheckFrontMatter, check.Error, check.Agent, "front matter says stg/s3")
}

func TestCheckConfigErrorIsAFinding(t *testing.T) {
	repo := copyRepo(t)
	write(t, repo, ".tfdoc/config.yaml", "environments: []\n")
	expect(t, runCheck(t, repo), check.CheckConfig, check.Error, check.Human, "environments")
}

// Principle rules are evaluated per document and assigned to a human.
func TestCheckPrincipleRule(t *testing.T) {
	repo := copyRepo(t)
	write(t, repo, ".tfdoc/rules/retention.rego", `package tfdoc.rules

deny contains msg if {
	input.env == "prod"
	some name, f in input.facts.backup_restore
	startswith(name, "noncurrent_days")
	f.known
	f.value < 365
	msg := sprintf("%s keeps old versions %d days; production requires 365", [name, f.value])
}
`)
	f := expect(t, runCheck(t, repo), check.CheckPrinciple, check.Error, check.Human, "production requires 365")
	if f.File != prodDoc || f.Env != "prod" {
		t.Fatalf("finding = %+v", f)
	}
}

func TestCheckRuleCompileError(t *testing.T) {
	repo := copyRepo(t)
	write(t, repo, ".tfdoc/rules/bad.rego", "package tfdoc.rules\ndeny contains if {")
	expect(t, runCheck(t, repo), check.CheckPrinciple, check.Error, check.Human, "compile rules")
}

// Scenario: Outdated comment.
func TestCheckContradictingComment(t *testing.T) {
	repo := copyRepo(t)
	edit(t, repo, "modules/s3-bucket/main.tf", "# 監査要件", "# 監査要件で 7 日保持")
	rep := runCheck(t, repo)
	f := expect(t, rep, check.CheckComment, check.Warning, check.Human, `says 7, but fact backup_restore.noncurrent_days__data is 90`)
	if f.File != "docs/services/prod/s3.facts.yaml" {
		t.Fatalf("file = %s", f.File)
	}
	for _, x := range rep.Findings {
		if x.Check == check.CheckComment && x.Severity == check.Error {
			t.Fatal("a contradicting comment must only warn")
		}
	}
}

// Task 4.7: the examples in docs/document-format.md pass tfdoc check.
func TestDocumentFormatExamples(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "docs", "document-format.md"))
	if err != nil {
		t.Fatal(err)
	}
	docText := string(b)
	repo := copyRepo(t)
	fixture, err := os.ReadFile(filepath.Join(repo, prodDoc))
	if err != nil {
		t.Fatal(err)
	}
	// Every fact-link snippet and the ADR example in the document must
	// appear verbatim in the example document that check verifies.
	for _, snippet := range []string{
		`旧バージョンは[90 日間](../../../envs/prod.tfvars#L8 "tf:backup_restore.noncurrent_days__data")保持する。`,
		`[99.9%](https://aws.amazon.com/s3/sla/ "tf:sla.uptime_percent__standard_classes")を約束する。`,
		`目標復旧時点は[15 分](#declared "decl:rpo_minutes")とする。`,
		"#### ADR-s3-001: 旧バージョンの保持期間\n\n- status: accepted\n- date: 2026-12-13",
	} {
		if !strings.Contains(docText, snippet) {
			t.Fatalf("docs/document-format.md lost the snippet %q", snippet)
		}
		if !strings.Contains(string(fixture), snippet) {
			t.Fatalf("example document does not contain the documented snippet %q", snippet)
		}
	}
	if rep := runCheck(t, repo); rep.HasErrors() {
		t.Fatalf("example document fails check: %+v", rep.Findings)
	}
	// Every check name in the catalogue table exists.
	for _, name := range []string{check.CheckConfig, check.CheckFactsFile, check.CheckUnmapped, check.CheckDocument, check.CheckOrphan,
		check.CheckFrontMatter, check.CheckStructure, check.CheckNotApplicable, check.CheckRequired, check.CheckFactLink, check.CheckBareValue,
		check.CheckADR, check.CheckPrinciple, check.CheckStale, check.CheckUnknownFact, check.CheckPending, check.CheckComment} {
		if !strings.Contains(docText, "| `"+name+"` |") {
			t.Errorf("check catalogue lacks %s", name)
		}
	}
}

// Preset contents: a service-specific required fact is enforced.
func TestCheckServiceRequiredFact(t *testing.T) {
	repo := copyRepo(t)
	edit(t, repo, ".tfdoc/mapping.yaml", "required_facts:\n", "required_facts:\n  - {service: s3, chapter: security, facts: [block_public_policy]}\n")
	expect(t, runCheck(t, repo), check.CheckRequired, check.Error, check.Agent, `"security.block_public_policy__data"`)
}
