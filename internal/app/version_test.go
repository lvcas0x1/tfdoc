package app

import (
	"strings"
	"testing"
)

// Scenario: Older binary on a newer repository.
func TestVersionWarning(t *testing.T) {
	repo := copyRepo(t)
	edit(t, repo, "docs/services/prod/s3.facts.yaml", "tfdoc_version: dev", "tfdoc_version: v2.0.1")
	if w := VersionWarning(repo, "v1.4.0"); !strings.Contains(w, "v2.0.1") || !strings.Contains(w, "v1.4.0") {
		t.Fatalf("warning = %q", w)
	}
	for _, current := range []string{"v2.3.0", "v3.0.0", "dev", "v0.0.0-20261213-abcdef+dirty"} {
		if w := VersionWarning(repo, current); w != "" {
			t.Fatalf("%s: unexpected warning %q", current, w)
		}
	}
	edit(t, repo, ".tfdoc/config.yaml", "environments:", "tfdoc_version: v5.0.0\nenvironments:")
	if w := VersionWarning(repo, "v4.9.9"); !strings.Contains(w, "v5.0.0") {
		t.Fatalf("config version ignored: %q", w)
	}
}
