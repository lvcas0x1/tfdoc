package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVersionCommand(t *testing.T) {
	var out, errOut bytes.Buffer
	code := Execute([]string{"version"}, &out, &errOut)
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, errOut.String())
	}
	if !strings.HasPrefix(out.String(), "tfdoc ") {
		t.Fatalf("output = %q, want prefix %q", out.String(), "tfdoc ")
	}
}

func TestVersionFromLinker(t *testing.T) {
	old := version
	t.Cleanup(func() { version = old })
	version = "v1.2.3"
	if got := Version(); got != "v1.2.3" {
		t.Fatalf("Version() = %q, want %q", got, "v1.2.3")
	}
}

func TestUnknownCommandFails(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := Execute([]string{"no-such-command"}, &out, &errOut); code == 0 {
		t.Fatal("exit code = 0, want non-zero")
	}
}

func TestNewerMajorWarningOnCommands(t *testing.T) {
	repo := copyRepo(t)
	p := filepath.Join(repo, "docs/services/prod/s3.facts.yaml")
	b, _ := os.ReadFile(p)
	if err := os.WriteFile(p, []byte(strings.Replace(string(b), "tfdoc_version: dev", "tfdoc_version: v9.0.0", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	old := version
	t.Cleanup(func() { version = old })
	version = "v1.0.0"
	_, errOut, _ := run(t, "check", "--repo", repo)
	if !strings.Contains(errOut, "warning: this repository was last written by tfdoc v9.0.0") {
		t.Fatalf("stderr = %q", errOut)
	}
}
