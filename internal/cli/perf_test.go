package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// scanBudget is the time limit for tfdoc scan to be usable from agent hooks
// (task 3.8).
const scanBudget = 2 * time.Second

// writeSynthetic creates a repository with 10 local modules of 20 resources
// each (200 resource instances) plus a mapping that covers them.
func writeSynthetic(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	var root strings.Builder
	root.WriteString("variable \"days\" {\n  type    = number\n  default = 30\n}\n\n")
	for m := 0; m < 10; m++ {
		mod := filepath.Join(dir, "modules", fmt.Sprintf("m%d", m))
		if err := os.MkdirAll(mod, 0o755); err != nil {
			t.Fatal(err)
		}
		var b strings.Builder
		b.WriteString("variable \"days\" {\n  type = number\n}\n\n")
		for r := 0; r < 20; r++ {
			fmt.Fprintf(&b, "resource \"aws_s3_bucket_lifecycle_configuration\" \"r%d\" {\n  bucket = \"b-%d-%d\"\n  rule {\n    id     = \"r\"\n    status = \"Enabled\"\n    noncurrent_version_expiration {\n      noncurrent_days = var.days # note\n    }\n  }\n}\n\n", r, m, r)
		}
		if err := os.WriteFile(filepath.Join(mod, "main.tf"), []byte(b.String()), 0o644); err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&root, "module \"m%d\" {\n  source = \"./modules/m%d\"\n  days   = var.days\n}\n\n", m, m)
	}
	files := map[string]string{
		"main.tf":            root.String(),
		".tfdoc/config.yaml": "environments:\n  - name: prod\n    root: .\n",
		".tfdoc/mapping.yaml": `resources:
  - provider: hashicorp/aws
    type: aws_s3_bucket_lifecycle_configuration
    service: s3
    attributes:
      - {path: rule.noncurrent_version_expiration.noncurrent_days, chapter: backup_restore, fact: noncurrent_days}
    ignore: [bucket, rule.id, rule.status]
`,
	}
	for name, content := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func timeScan(t *testing.T, repo string) time.Duration {
	t.Helper()
	start := time.Now()
	if _, errOut, code := run(t, "scan", "--repo", repo); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	return time.Since(start)
}

func TestScanTimeOnFixture(t *testing.T) {
	d := timeScan(t, copyFixture(t))
	t.Logf("fixture scan: %v", d)
	if d > scanBudget {
		t.Fatalf("scan took %v, budget %v", d, scanBudget)
	}
}

func TestScanTimeOn200Resources(t *testing.T) {
	repo := writeSynthetic(t)
	d := timeScan(t, repo)
	t.Logf("200-resource scan: %v", d)
	if d > scanBudget {
		t.Fatalf("scan took %v, budget %v", d, scanBudget)
	}
	data, err := os.ReadFile(filepath.Join(repo, "docs/services/prod/s3.facts.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(data), "noncurrent_days__"); n != 200 {
		t.Fatalf("got %d facts, want 200", n)
	}
}
