package facts

import (
	"path/filepath"
	"sort"
	"testing"

	"github.com/lvcas0x1/tfdoc/internal/config"
	"github.com/lvcas0x1/tfdoc/internal/terraform"
)

func mustLoad(t *testing.T, repo string, tfvars ...string) *terraform.Result {
	t.Helper()
	res, err := terraform.Load(terraform.Env{RepoRoot: repo, Root: ".", Tfvars: tfvars})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func keys(m map[string]config.Fact) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

var rdsMapping = &config.Mapping{Resources: []config.ResourceMapping{{
	Provider: "hashicorp/aws",
	Type:     "aws_rds_cluster",
	Service:  "aurora",
	Attributes: []config.AttributeMapping{
		{Path: "backup_retention_period", Chapter: "backup_restore", Fact: "retention", Unit: "日"},
	},
	Ignore: []string{"tags"},
}}}

// Scenario: Two clusters in one service.
func TestRepeatedResourcesGetDistinctFactIDs(t *testing.T) {
	res := mustLoad(t, filepath.Join("..", "terraform", "testdata", "eachvalue"), "prod.tfvars")
	out := Classify("prod", res, rdsMapping, Options{})
	got := out.Services["aurora"].Chapters["backup_restore"]
	if k := keys(got); len(k) != 2 || k[0] != "retention__main" || k[1] != "retention__reporting" {
		t.Fatalf("fact names = %v, want [retention__main retention__reporting]", k)
	}
	f := got["retention__main"]
	if f.Value != int64(14) || f.Origin != "static" || f.Source != "prod.tfvars#L3" || f.Address != `module.c["main"].aws_rds_cluster.this` {
		t.Fatalf("retention__main = %+v", f)
	}
}

// Scenario: New attribute appears (unmapped) and ignored attributes stay quiet.
func TestUnmappedAttributesAreReported(t *testing.T) {
	res := mustLoad(t, filepath.Join("..", "terraform", "testdata", "eachvalue"), "prod.tfvars")
	out := Classify("prod", res, rdsMapping, Options{})
	if len(out.Unmapped) != 2 {
		t.Fatalf("unmapped = %+v, want cluster_identifier for both clusters", out.Unmapped)
	}
	u := out.Unmapped[0]
	if u.Address != `module.c["main"].aws_rds_cluster.this` || u.Path != "cluster_identifier" || u.Source == "" {
		t.Fatalf("unmapped[0] = %+v", u)
	}
}

func TestSingleCandidateKeepsPlainName(t *testing.T) {
	res := mustLoad(t, filepath.Join("..", "..", "testdata", "repos", "s3-basic"), "envs/stg.tfvars")
	m := &config.Mapping{Resources: []config.ResourceMapping{{
		Provider: "hashicorp/aws", Type: "aws_s3_bucket_lifecycle_configuration", Service: "s3",
		Attributes: []config.AttributeMapping{{Path: "rule.noncurrent_version_expiration.noncurrent_days", Chapter: "backup_restore", Fact: "noncurrent_days"}},
		Ignore:     []string{"bucket", "rule.id", "rule.status", "rule.filter", "rule.transition"},
	}}}
	out := Classify("stg", res, m, Options{})
	f, ok := out.Services["s3"].Chapters["backup_restore"]["noncurrent_days"]
	if !ok || f.Value != int64(7) || f.Source != "envs/stg.tfvars#L7" {
		t.Fatalf("noncurrent_days = %+v (ok=%v), facts = %+v", f, ok, out.Services["s3"].Chapters)
	}
	if len(out.Unmapped) != 0 {
		t.Fatalf("unexpected unmapped: %+v", out.Unmapped)
	}
}

func TestServiceFilterAndUnknown(t *testing.T) {
	res := mustLoad(t, filepath.Join("..", "..", "testdata", "repos", "s3-basic"), "envs/prod.tfvars")
	m := &config.Mapping{Resources: []config.ResourceMapping{{
		Provider: "hashicorp/aws", Type: "aws_s3_bucket_server_side_encryption_configuration", Service: "s3",
		Attributes: []config.AttributeMapping{{Path: "rule.apply_server_side_encryption_by_default.kms_master_key_id", Chapter: "security", Fact: "kms_key"}},
	}}}
	out := Classify("prod", res, m, Options{})
	sec := out.Services["s3"].Chapters["security"]
	if k := keys(sec); len(k) != 2 || k[0] != "kms_key__data" || k[1] != "kms_key__logs" {
		t.Fatalf("security facts = %v", k)
	}
	if f := sec["kms_key__data"]; f.Status != "unknown" || f.Value != nil {
		t.Fatalf("kms_key__data = %+v, want unknown without value", f)
	}
	if out := Classify("prod", res, m, Options{Services: []string{"aurora"}}); len(out.Services) != 0 {
		t.Fatalf("service filter kept %v", out.Services)
	}
}

func TestRepeatedNestedBlocks(t *testing.T) {
	a := terraform.Attribute{IndexedPath: "rule[1].noncurrent_version_expiration[0].noncurrent_days"}
	b := terraform.Attribute{IndexedPath: "rule[0].noncurrent_version_expiration[0].noncurrent_days"}
	inst := &terraform.Instance{Address: "aws_s3_bucket_lifecycle_configuration.this", Type: "aws_s3_bucket_lifecycle_configuration", Name: "this"}
	names := factNames([]candidate{{fact: "noncurrent_days", inst: inst, attr: a}, {fact: "noncurrent_days", inst: inst, attr: b}})
	if names[0] != "noncurrent_days__rule1" || names[1] != "noncurrent_days__rule0" {
		t.Fatalf("names = %v", names)
	}
}
