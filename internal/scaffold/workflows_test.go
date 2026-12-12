package scaffold

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lvcas0x1/tfdoc/templates"
)

var envs = []Env{
	{Name: "prod", Root: ".", Tfvars: []string{"envs/prod.tfvars"}},
	{Name: "stg", Root: ".", Tfvars: []string{"envs/stg.tfvars", "envs/common.tfvars"}},
}

func render(t *testing.T, publish string) string {
	t.Helper()
	dir := t.TempDir()
	data := WorkflowData{Version: "v1.2.3", Envs: envs, DefaultBranch: "main", Publish: publish, Bucket: "example-site", Prefix: "docs/", Cron: DefaultCron}
	written, _, err := WriteWorkflows(dir, templates.FS, data)
	if err != nil {
		t.Fatal(err)
	}
	if len(written) != 3 {
		t.Fatalf("written = %v", written)
	}
	return dir
}

// Tasks 11.2 to 11.4: the generated workflows pass actionlint.
func TestWorkflowsPassActionlint(t *testing.T) {
	if _, err := exec.LookPath("actionlint"); err != nil {
		t.Skip("actionlint not installed")
	}
	for _, publish := range []string{"github_pages", "s3"} {
		dir := render(t, publish)
		files, _ := filepath.Glob(filepath.Join(dir, ".github", "workflows", "*.yml"))
		cmd := exec.Command("actionlint", append([]string{"-no-color"}, files...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: actionlint: %v\n%s", publish, err, out)
		}
	}
}

func TestWorkflowContents(t *testing.T) {
	dir := render(t, "github_pages")
	read := func(name string) string {
		b, err := os.ReadFile(filepath.Join(dir, ".github", "workflows", name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	pr := read("tfdoc-pr.yml")
	for _, want := range []string{"go install github.com/lvcas0x1/tfdoc/cmd/tfdoc@v1.2.3", "tfdoc scan", "git diff --exit-code", "tfdoc check", "id-token: write", "contents: read", "aws-actions/configure-aws-credentials@v6", "<!-- tfdoc:pr-comment -->", "updateComment", "-lock=false", `-var-file="$GITHUB_WORKSPACE/envs/stg.tfvars" -var-file="$GITHUB_WORKSPACE/envs/common.tfvars"`} {
		if !strings.Contains(pr, want) {
			t.Errorf("tfdoc-pr.yml lacks %q", want)
		}
	}
	pub := read("tfdoc-publish.yml")
	for _, want := range []string{"branches:\n      - main", "tfdoc history", "git push origin status", "tfdoc build --out site", "actions/deploy-pages@v5", "pages: write"} {
		if !strings.Contains(pub, want) {
			t.Errorf("tfdoc-publish.yml lacks %q", want)
		}
	}
	drift := read("tfdoc-drift.yml")
	for _, want := range []string{`cron: "0 0 * * *"`, "plan -refresh-only -lock=false", `rm -f "$RUNNER_TEMP/plan.bin"`, `rm -f "$RUNNER_TEMP/plan.json"`, "max-parallel: 1", "<!-- tfdoc:drift ${e.fingerprint} -->", "labels: 'tfdoc-drift'", "- env: stg"} {
		if !strings.Contains(drift, want) {
			t.Errorf("tfdoc-drift.yml lacks %q", want)
		}
	}
	s3 := render(t, "s3")
	b, _ := os.ReadFile(filepath.Join(s3, ".github", "workflows", "tfdoc-publish.yml"))
	if !strings.Contains(string(b), `aws s3 sync site "s3://example-site/docs/" --delete`) || strings.Contains(string(b), "deploy-pages") {
		t.Fatalf("s3 publish workflow:\n%s", b)
	}
}

func TestInstallVersion(t *testing.T) {
	for in, want := range map[string]string{"v1.2.3": "v1.2.3", "dev": "latest", "v0.0.0-20261213-abcdef+dirty": "latest"} {
		if got := InstallVersion(in); got != want {
			t.Errorf("InstallVersion(%q) = %q, want %q", in, got, want)
		}
	}
}
