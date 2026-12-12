package facts

import (
	"bytes"
	"path/filepath"
	"testing"

	"github.com/lvcas0x1/tfdoc/internal/terraform"
)

func classifyWithPlan(t *testing.T) *Result {
	t.Helper()
	plan, err := terraform.LoadPlan(filepath.Join("testdata", "plan-prod.json"))
	if err != nil {
		t.Fatal(err)
	}
	res := mustLoad(t, filepath.Join("..", "..", "testdata", "repos", "s3-basic"), "envs/prod.tfvars")
	return Classify("prod", res, s3TestMapping, Options{Plan: plan})
}

// Scenario: Plan fills an unknown value.
func TestPlanFillsUnknown(t *testing.T) {
	f := classifyWithPlan(t).Services["s3"].Chapters["security"]["kms_key__data"]
	if f.Status != "" || f.Origin != "plan" || f.Value != "arn:aws:kms:ap-northeast-1:111122223333:key/1234abcd-12ab-34cd-56ef-1234567890ab" {
		t.Fatalf("kms_key__data = %+v, want value from plan", f)
	}
	if f.Source != "modules/s3-bucket/main.tf#L23" {
		t.Fatalf("source = %s, want the configuration line", f.Source)
	}
}

// Planned values never override statically resolved values.
func TestPlanDoesNotOverrideStatic(t *testing.T) {
	out := classifyWithPlan(t).Services["s3"].Chapters
	if f := out["backup_restore"]["noncurrent_days__data"]; f.Value != int64(90) || f.Origin != "static" {
		t.Fatalf("noncurrent_days__data = %+v, want static 90", f)
	}
	if f := out["availability"]["transition_storage_class__data"]; f.Value != "STANDARD_IA" || f.Origin != "static" {
		t.Fatalf("transition_storage_class__data = %+v, want static STANDARD_IA", f)
	}
}

// Scenario: Plan value marked sensitive.
func TestPlanSensitiveIsNotStored(t *testing.T) {
	out := classifyWithPlan(t)
	f := out.Services["s3"].Chapters["security"]["kms_key__logs"]
	if !f.Sensitive || f.Value != nil || f.Status != "" {
		t.Fatalf("kms_key__logs = %+v, want sensitive without value", f)
	}
	data, err := Marshal(out.Services["s3"].FactsFile("test"))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(data, []byte("key/secret")) {
		t.Fatalf("sensitive value leaked into the facts file:\n%s", data)
	}
}

func TestPathSteps(t *testing.T) {
	plan, err := terraform.LoadPlan(filepath.Join("testdata", "plan-prod.json"))
	if err != nil {
		t.Fatal(err)
	}
	v, found, sens := plan.Lookup(`module.bucket["data"].aws_s3_bucket_lifecycle_configuration.this`, "rule[0].noncurrent_version_expiration[0].noncurrent_days")
	if !found || sens || v != float64(365) {
		t.Fatalf("lookup = %v %v %v", v, found, sens)
	}
	if _, found, _ := plan.Lookup("aws_s3_bucket.missing", "bucket"); found {
		t.Fatal("missing resource found")
	}
}
