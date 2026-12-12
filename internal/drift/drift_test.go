package drift

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/lvcas0x1/tfdoc/internal/config"
)

var mapping = &config.Mapping{Resources: []config.ResourceMapping{
	{Provider: "hashicorp/aws", Type: "aws_s3_bucket_lifecycle_configuration", Service: "s3",
		Attributes: []config.AttributeMapping{{Path: "rule.noncurrent_version_expiration.noncurrent_days", Chapter: "backup_restore", Fact: "noncurrent_days"}}},
	{Provider: "hashicorp/aws", Type: "aws_s3_bucket_replication_configuration", Service: "s3",
		Attributes: []config.AttributeMapping{{Path: "role", Chapter: "security", Fact: "replication_role"}}},
}}

func parse(t *testing.T, name string) *Report {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	rep, err := Parse(b, "prod", mapping, time.Unix(0, 0))
	if err != nil {
		t.Fatal(err)
	}
	return rep
}

func entry(t *testing.T, rep *Report, address, attr string) Entry {
	t.Helper()
	for _, e := range rep.Entries {
		if e.Address == address && e.Attribute == attr {
			return e
		}
	}
	t.Fatalf("no entry %s %s in %+v", address, attr, rep.Entries)
	return Entry{}
}

func docLink(s string) string { return "../../services/prod/" + s + ".md" }

// Scenario: Changed attribute in AWS (a rule added in the console).
func TestChangedAttribute(t *testing.T) {
	rep := parse(t, "drift-prod.json")
	e := entry(t, rep, "aws_security_group.web", "ingress")
	if e.Service != "" {
		t.Fatalf("unmapped drift linked to %s", e.Service)
	}
	md := rep.Markdown(docLink)
	if !strings.Contains(md, "| `aws_security_group.web` | `ingress` |") || !strings.Contains(md, `"from_port":22`) {
		t.Fatalf("markdown lacks the security group drift:\n%s", md)
	}
	if !strings.Contains(md, "Checked at 2026-12-13T00:00:00Z") {
		t.Fatalf("markdown lacks the check time:\n%s", md)
	}
}

// Scenario: Mapped attribute drifted (linked to its chapter).
func TestMappedAttributeLinksToChapter(t *testing.T) {
	rep := parse(t, "drift-prod.json")
	e := entry(t, rep, `module.bucket["data"].aws_s3_bucket_lifecycle_configuration.this`, "rule[0].noncurrent_version_expiration[0].noncurrent_days")
	if e.Service != "s3" || e.Chapter != "backup_restore" || e.Fact != "noncurrent_days" || e.State != float64(90) || e.AWS != float64(30) {
		t.Fatalf("entry = %+v", e)
	}
	if md := rep.Markdown(docLink); !strings.Contains(md, "[s3 / backup_restore](../../services/prod/s3.md) (`backup_restore.noncurrent_days`)") {
		t.Fatalf("markdown lacks the chapter link:\n%s", md)
	}
}

// Scenario: Sensitive attribute drifted.
func TestSensitiveValuesAreMasked(t *testing.T) {
	rep := parse(t, "drift-prod.json")
	e := entry(t, rep, `module.bucket["data"].aws_s3_bucket_replication_configuration.this[0]`, "role")
	if !e.Sensitive || e.State != Mask || e.AWS != Mask {
		t.Fatalf("entry = %+v", e)
	}
	if md := rep.Markdown(docLink); strings.Contains(md, "secret") {
		t.Fatalf("sensitive value leaked:\n%s", md)
	}
}

func TestDataSourcesAreIgnored(t *testing.T) {
	for _, e := range parse(t, "drift-prod.json").Entries {
		if strings.HasPrefix(e.Address, "data.") {
			t.Fatalf("data source reported: %+v", e)
		}
	}
}

// Scenario: No drift.
func TestNoDrift(t *testing.T) {
	rep := parse(t, "nodrift-prod.json")
	md := rep.Markdown(docLink)
	if len(rep.Entries) != 0 || !strings.Contains(md, "No drift found") || !strings.Contains(md, "2026-12-13T00:00:00Z") {
		t.Fatalf("no-drift report:\n%s", md)
	}
}

// Task 8.2: identical input yields identical fingerprints.
func TestFingerprintsAreStable(t *testing.T) {
	a, b := parse(t, "drift-prod.json"), parse(t, "drift-prod.json")
	fa, fb := fingerprints(a), fingerprints(b)
	if !reflect.DeepEqual(fa, fb) || len(fa) != 3 {
		t.Fatalf("fingerprints differ or wrong count: %v vs %v", fa, fb)
	}
	if fa[0] != `prod|aws_security_group.web|ingress` {
		t.Fatalf("fingerprint format = %q", fa[0])
	}
}

func fingerprints(r *Report) []string {
	var out []string
	for _, e := range r.Entries {
		out = append(out, e.Fingerprint)
	}
	return out
}
