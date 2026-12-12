package document

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func read(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestLinksFindsFactAndDeclaredLinksOnly(t *testing.T) {
	links := Links(read(t, "links-before.md"))
	want := []struct{ title, text, dest string }{
		{"tf:backup_restore.noncurrent_days", "90 日間", "../../../envs/prod.tfvars#L8"},
		{"tf:security.kms_key", "KMS キー", "../../../modules/s3-bucket/main.tf#L23"},
		{"tf:sla.uptime_percent", "99.9%", "https://aws.amazon.com/s3/sla/"},
		{"decl:rpo_minutes", "5 分", "#declared"},
	}
	if len(links) != len(want) {
		t.Fatalf("got %d links: %+v", len(links), links)
	}
	for i, w := range want {
		l := links[i]
		if l.Title != w.title || l.Text != w.text || l.Dest != w.dest {
			t.Errorf("link %d = {%q %q %q}, want {%q %q %q}", i, l.Title, l.Text, l.Dest, w.title, w.text, w.dest)
		}
	}
}

// Golden: only the #L anchors change when sources move.
func TestRewriteDestinationsChangesOnlyAnchors(t *testing.T) {
	before, after := read(t, "links-before.md"), read(t, "links-after.md")
	moved := map[string]string{
		"backup_restore.noncurrent_days": "../../../envs/prod.tfvars#L10",
		"security.kms_key":               "../../../modules/s3-bucket/main.tf#L26",
		"sla.uptime_percent":             "https://aws.amazon.com/s3/sla/",
	}
	got, changed := RewriteDestinations(before, func(id string) (string, bool) {
		d, ok := moved[id]
		return d, ok
	})
	if !changed {
		t.Fatal("expected a change")
	}
	if !bytes.Equal(got, after) {
		t.Fatalf("rewritten document differs from golden:\n%s", got)
	}
	again, changed := RewriteDestinations(got, func(id string) (string, bool) {
		d, ok := moved[id]
		return d, ok
	})
	if changed || !bytes.Equal(again, got) {
		t.Fatal("second rewrite must be a no-op")
	}
}

func TestRewriteKeepsUnknownIDs(t *testing.T) {
	before := read(t, "links-before.md")
	got, changed := RewriteDestinations(before, func(string) (string, bool) { return "", false })
	if changed || !bytes.Equal(got, before) {
		t.Fatal("links with unknown fact IDs must be left alone")
	}
}
