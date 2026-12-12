package terraform

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/zclconf/go-cty/cty"
)

func load(t *testing.T, repo string, tfvars ...string) *Result {
	t.Helper()
	res, err := Load(Env{RepoRoot: repo, Root: ".", Tfvars: tfvars})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func find(t *testing.T, res *Result, address, path string) Attribute {
	t.Helper()
	for _, inst := range res.Instances {
		if inst.Address != address {
			continue
		}
		for _, a := range inst.Attrs {
			if a.Path == path {
				return a
			}
		}
		t.Fatalf("%s has no attribute %s", address, path)
	}
	var addrs []string
	for _, inst := range res.Instances {
		addrs = append(addrs, inst.Address)
	}
	t.Fatalf("no instance %s; have %s", address, strings.Join(addrs, ", "))
	return Attribute{}
}

func addresses(res *Result, typ string) []string {
	var out []string
	for _, inst := range res.Instances {
		if inst.Type == typ {
			out = append(out, inst.Address)
		}
	}
	return out
}

var s3Repo = filepath.Join("..", "..", "testdata", "repos", "s3-basic")

const lifecycle = `.aws_s3_bucket_lifecycle_configuration.this`

// Task 3.1: tfvars-driven values per environment.
func TestTfvarsPerEnvironment(t *testing.T) {
	cases := []struct {
		env  string
		want int64
	}{{"prod", 90}, {"stg", 7}}
	for _, c := range cases {
		t.Run(c.env, func(t *testing.T) {
			res := load(t, s3Repo, "envs/"+c.env+".tfvars")
			a := find(t, res, `module.bucket["logs"]`+lifecycle, "rule.noncurrent_version_expiration.noncurrent_days")
			if !a.Known {
				t.Fatal("noncurrent_days is unknown")
			}
			if got, _ := a.Value.AsBigFloat().Int64(); got != c.want {
				t.Fatalf("noncurrent_days = %d, want %d", got, c.want)
			}
		})
	}
}

func TestForEachAndCountExpansion(t *testing.T) {
	prod := load(t, s3Repo, "envs/prod.tfvars")
	if got := addresses(prod, "aws_s3_bucket"); strings.Join(got, ",") != `module.bucket["data"].aws_s3_bucket.this,module.bucket["logs"].aws_s3_bucket.this` {
		t.Fatalf("prod buckets = %v", got)
	}
	if got := addresses(prod, "aws_s3_bucket_replication_configuration"); len(got) != 2 || !strings.HasSuffix(got[0], "[0]") {
		t.Fatalf("prod replication = %v, want one [0] instance per bucket", got)
	}
	stg := load(t, s3Repo, "envs/stg.tfvars")
	if got := addresses(stg, "aws_s3_bucket"); len(got) != 1 {
		t.Fatalf("stg buckets = %v", got)
	}
	if got := addresses(stg, "aws_s3_bucket_replication_configuration"); len(got) != 0 {
		t.Fatalf("stg replication = %v, want none (count = 0)", got)
	}
}

func TestConditionalAndLocals(t *testing.T) {
	stg := load(t, s3Repo, "envs/stg.tfvars")
	a := find(t, stg, `module.bucket["logs"].aws_s3_bucket_versioning.this`, "versioning_configuration.status")
	if !a.Known || a.Value.AsString() != "Suspended" {
		t.Fatalf("stg versioning status = %#v, want Suspended", a.Value)
	}
	b := find(t, stg, `module.bucket["logs"].aws_s3_bucket.this`, "bucket")
	if !b.Known || b.Value.AsString() != "example-stg-logs" {
		t.Fatalf("bucket name = %#v, want example-stg-logs", b.Value)
	}
}

func TestProviderSource(t *testing.T) {
	res := load(t, s3Repo, "envs/prod.tfvars")
	for _, inst := range res.Instances {
		if inst.Provider != "hashicorp/aws" {
			t.Fatalf("%s provider = %q, want hashicorp/aws", inst.Address, inst.Provider)
		}
	}
}

// Task 3.2: effective source locations.
func TestSourceFromTfvars(t *testing.T) {
	res := load(t, s3Repo, "envs/prod.tfvars")
	a := find(t, res, `module.bucket["data"]`+lifecycle, "rule.noncurrent_version_expiration.noncurrent_days")
	if got := SourceRef(a.Source); got != "envs/prod.tfvars#L8" {
		t.Fatalf("source = %s, want envs/prod.tfvars#L8", got)
	}
}

func TestSourceFromDefaultThroughModuleInput(t *testing.T) {
	res := load(t, s3Repo, "envs/prod.tfvars")
	a := find(t, res, `module.bucket["data"]`+lifecycle, "rule.transition.days")
	if got := SourceRef(a.Source); got != "variables.tf#L25" {
		t.Fatalf("source = %s, want variables.tf#L25 (variable default)", got)
	}
}

func TestDataSourceIsUnknown(t *testing.T) {
	res := load(t, s3Repo, "envs/prod.tfvars")
	a := find(t, res, `module.bucket["data"].aws_s3_bucket_server_side_encryption_configuration.this`,
		"rule.apply_server_side_encryption_by_default.kms_master_key_id")
	if a.Known {
		t.Fatalf("kms_master_key_id should be unknown, got %#v", a.Value)
	}
	if got := SourceRef(a.Source); got != "modules/s3-bucket/main.tf#L23" {
		t.Fatalf("source = %s, want modules/s3-bucket/main.tf#L23", got)
	}
}

func TestSourceThroughEachValueIntoObject(t *testing.T) {
	repo := filepath.Join("testdata", "eachvalue")
	res := load(t, repo, "prod.tfvars")
	main := find(t, res, `module.c["main"].aws_rds_cluster.this`, "backup_retention_period")
	if v, _ := main.Value.AsBigFloat().Int64(); !main.Known || v != 14 {
		t.Fatalf("main retention = %#v, want 14", main.Value)
	}
	if got := SourceRef(main.Source); got != "prod.tfvars#L3" {
		t.Fatalf("main source = %s, want prod.tfvars#L3", got)
	}
	rep := find(t, res, `module.c["reporting"].aws_rds_cluster.this`, "backup_retention_period")
	if got := SourceRef(rep.Source); got != "prod.tfvars#L6" {
		t.Fatalf("reporting source = %s, want prod.tfvars#L6", got)
	}
}

func TestLocalsInAnyOrderAndCycles(t *testing.T) {
	res := load(t, filepath.Join("testdata", "eachvalue"), "prod.tfvars")
	id := find(t, res, `module.c["main"].aws_rds_cluster.this`, "cluster_identifier")
	if !id.Known || id.Value.AsString() != "demo-x" {
		t.Fatalf("cluster_identifier = %#v, want demo-x", id.Value)
	}
	cyc := find(t, res, "aws_s3_bucket.nested", "bucket")
	if cyc.Known {
		t.Fatalf("cyclic local should be unknown, got %#v", cyc.Value)
	}
}

func TestSupportedAndUnsupportedFunctions(t *testing.T) {
	res := load(t, filepath.Join("testdata", "eachvalue"), "prod.tfvars")
	b := find(t, res, "aws_s3_bucket.fn", "bucket")
	if !b.Known || !b.Value.RawEquals(cty.StringVal("ABC")) {
		t.Fatalf("upper() = %#v, want ABC", b.Value)
	}
	tags := find(t, res, "aws_s3_bucket.fn", "tags")
	if tags.Known {
		t.Fatalf("timestamp() is not supported and must be unknown, got %#v", tags.Value)
	}
}
