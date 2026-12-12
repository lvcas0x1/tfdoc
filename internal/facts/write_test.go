package facts

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"testing"

	"github.com/lvcas0x1/tfdoc/internal/config"
)

var update = flag.Bool("update", false, "rewrite golden files")

var s3TestMapping = &config.Mapping{Resources: []config.ResourceMapping{
	{
		Provider: "hashicorp/aws", Type: "aws_s3_bucket_lifecycle_configuration", Service: "s3",
		Attributes: []config.AttributeMapping{
			{Path: "rule.noncurrent_version_expiration.noncurrent_days", Chapter: "backup_restore", Fact: "noncurrent_days"},
			{Path: "rule.transition.storage_class", Chapter: "availability", Fact: "transition_storage_class"},
		},
		Ignore: []string{"bucket", "rule.id", "rule.status", "rule.filter", "rule.transition.days"},
	},
	{
		Provider: "hashicorp/aws", Type: "aws_s3_bucket_public_access_block", Service: "s3",
		Attributes: []config.AttributeMapping{{Path: "block_public_acls", Chapter: "security", Fact: "block_public_acls"}},
		Ignore:     []string{"bucket", "block_public_policy", "ignore_public_acls", "restrict_public_buckets"},
	},
	{
		Provider: "hashicorp/aws", Type: "aws_s3_bucket_server_side_encryption_configuration", Service: "s3",
		Attributes: []config.AttributeMapping{{Path: "rule.apply_server_side_encryption_by_default.kms_master_key_id", Chapter: "security", Fact: "kms_key"}},
		Ignore:     []string{"bucket", "rule.apply_server_side_encryption_by_default.sse_algorithm", "rule.bucket_key_enabled"},
	},
}}

func classifyS3(t *testing.T, env string) *Result {
	t.Helper()
	res := mustLoad(t, filepath.Join("..", "..", "testdata", "repos", "s3-basic"), "envs/"+env+".tfvars")
	return Classify(env, res, s3TestMapping, Options{})
}

func TestMarshalGolden(t *testing.T) {
	out := classifyS3(t, "prod")
	got, err := Marshal(out.Services["s3"].FactsFile("test"))
	if err != nil {
		t.Fatal(err)
	}
	golden := filepath.Join("testdata", "golden", "prod-s3.facts.yaml")
	if *update {
		if err := os.MkdirAll(filepath.Dir(golden), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(golden, got, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("%v (run with -update to create)", err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("output differs from %s:\n%s", golden, got)
	}
	// The written file must be valid against the published facts schema.
	if _, err := config.Decode[config.FactsFile](config.KindFacts, golden, got); err != nil {
		t.Fatal(err)
	}
}

func TestMarshalIsDeterministic(t *testing.T) {
	a, _ := Marshal(classifyS3(t, "prod").Services["s3"].FactsFile("test"))
	for i := 0; i < 20; i++ {
		b, _ := Marshal(classifyS3(t, "prod").Services["s3"].FactsFile("test"))
		if !bytes.Equal(a, b) {
			t.Fatal("Marshal output differs between runs")
		}
	}
}

func TestFalseAndZeroAreKept(t *testing.T) {
	f := config.FactsFile{Env: "prod", Service: "s3", Chapters: map[string]map[string]config.Fact{
		"security": {"enabled": {Value: false, Origin: "static", Source: "a.tf#L1"}, "count": {Value: int64(0), Origin: "static", Source: "a.tf#L2"}},
	}}
	data, err := Marshal(f)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(data, []byte("value: false")) || !bytes.Contains(data, []byte("value: 0")) {
		t.Fatalf("false or 0 was dropped:\n%s", data)
	}
}

// Two consecutive scans produce no diff.
func TestWriteTwiceProducesNoChange(t *testing.T) {
	dir := t.TempDir()
	out := classifyS3(t, "prod")
	changed, err := Write(dir, "test", out.Services)
	if err != nil {
		t.Fatal(err)
	}
	if len(changed) != 1 || changed[0] != "docs/services/prod/s3.facts.yaml" {
		t.Fatalf("first write changed = %v", changed)
	}
	first, _ := os.ReadFile(filepath.Join(dir, changed[0]))
	changed, err = Write(dir, "test", classifyS3(t, "prod").Services)
	if err != nil {
		t.Fatal(err)
	}
	if len(changed) != 0 {
		t.Fatalf("second write changed = %v, want none", changed)
	}
	second, _ := os.ReadFile(filepath.Join(dir, "docs/services/prod/s3.facts.yaml"))
	if !bytes.Equal(first, second) {
		t.Fatal("file content changed on the second write")
	}
}

func TestVersionChangeAloneDoesNotRewrite(t *testing.T) {
	dir := t.TempDir()
	if _, err := Write(dir, "v1.0.0", classifyS3(t, "prod").Services); err != nil {
		t.Fatal(err)
	}
	changed, err := Write(dir, "v1.0.1-0.20261213-abcdef", classifyS3(t, "prod").Services)
	if err != nil {
		t.Fatal(err)
	}
	if len(changed) != 0 {
		t.Fatalf("a new tfdoc version alone rewrote %v", changed)
	}
}
