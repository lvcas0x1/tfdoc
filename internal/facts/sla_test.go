package facts

import (
	"path/filepath"
	"testing"

	"github.com/lvcas0x1/tfdoc/internal/config"
)

const auroraSLA = "https://aws.amazon.com/rds/aurora/sla/"

var auroraMapping = &config.Mapping{
	Resources: []config.ResourceMapping{
		{Provider: "hashicorp/aws", Type: "aws_rds_cluster", Service: "aurora", Ignore: []string{"cluster_identifier"}},
		{
			Provider: "hashicorp/aws", Type: "aws_rds_cluster_instance", Service: "aurora",
			Attributes: []config.AttributeMapping{{Path: "availability_zone", Chapter: "availability", Fact: "instance_az"}},
			Ignore:     []string{"cluster_identifier"},
		},
	},
	Derived: []config.DerivedFact{
		{Service: "aurora", Chapter: "availability", Fact: "az_count", Op: "distinct_count", Of: "availability.instance_az"},
		{Service: "aurora", Chapter: "availability", Fact: "instance_count", Op: "count", Of: "availability.instance_az"},
	},
}

var auroraCatalog = &config.SLACatalog{Services: []config.ServiceSLA{{
	Service: "aurora",
	Commitments: []config.Commitment{
		{Name: "Multi-AZ", UptimePercent: 99.99, When: []config.Condition{{Fact: "availability.az_count", Op: "gte", Value: 2}}, Publisher: "AWS", SourceURL: auroraSLA, CheckedLastUpdated: "2025-03-12"},
		{Name: "Single-AZ", UptimePercent: 99.9, When: []config.Condition{{Fact: "availability.az_count", Op: "lt", Value: 2}}, Publisher: "AWS", SourceURL: auroraSLA, CheckedLastUpdated: "2025-03-12"},
	},
}}}

func aurora(t *testing.T, tfvars string) map[string]map[string]config.Fact {
	t.Helper()
	res := mustLoad(t, filepath.Join("testdata", "aurora"), tfvars)
	out := Classify("prod", res, auroraMapping, Options{})
	ApplyDerived(out.Services, auroraMapping)
	ApplySLA(out.Services, auroraCatalog)
	return out.Services["aurora"].Chapters
}

// Scenario: AZ count across instances.
func TestDerivedAZCount(t *testing.T) {
	ch := aurora(t, "two-azs.tfvars")
	if f := ch["availability"]["az_count"]; f.Value != int64(2) || f.Origin != "derived" {
		t.Fatalf("az_count = %+v, want derived 2", f)
	}
	if f := ch["availability"]["instance_count"]; f.Value != int64(3) {
		t.Fatalf("instance_count = %+v, want 3", f)
	}
}

// Scenario: AZ not set in Terraform.
func TestDerivedAZCountUnknownWhenUnset(t *testing.T) {
	ch := aurora(t, "unpinned.tfvars")
	if f := ch["availability"]["instance_az__unpinned_0"]; f.Status != "unknown" {
		t.Fatalf("unset availability_zone = %+v, want unknown", f)
	}
	if f := ch["availability"]["az_count"]; f.Status != "unknown" || f.Value != nil {
		t.Fatalf("az_count = %+v, want unknown", f)
	}
}

// Scenario: Multi-AZ commitment selected.
func TestSLAMultiAZSelected(t *testing.T) {
	sla := aurora(t, "two-azs.tfvars")["sla"]
	if f := sla["commitment"]; f.Value != "Multi-AZ" || f.Source != auroraSLA || f.Origin != "sla_catalog" {
		t.Fatalf("commitment = %+v", f)
	}
	if f := sla["uptime_percent"]; f.Value != 99.99 {
		t.Fatalf("uptime_percent = %+v", f)
	}
	if f := sla["published"]; f.Value != true {
		t.Fatalf("published = %+v", f)
	}
}

func TestSLASingleAZSelected(t *testing.T) {
	if f := aurora(t, "one-az.tfvars")["sla"]["commitment"]; f.Value != "Single-AZ" {
		t.Fatalf("commitment = %+v, want Single-AZ", f)
	}
}

// Scenario: Condition depends on an unknown fact.
func TestSLAUnknownCondition(t *testing.T) {
	sla := aurora(t, "unpinned.tfvars")["sla"]
	for _, name := range []string{"commitment", "uptime_percent"} {
		if f := sla[name]; f.Status != "unknown" || f.Value != nil {
			t.Fatalf("%s = %+v, want unknown", name, f)
		}
	}
}

// Scenario: No published SLA.
func TestSLANotPublished(t *testing.T) {
	no := false
	services := map[string]*Service{"organizations": {Service: "organizations", Chapters: map[string]map[string]config.Fact{}}}
	ApplySLA(services, &config.SLACatalog{Services: []config.ServiceSLA{{Service: "organizations", Published: &no, SourceURL: "https://aws.amazon.com/legal/service-level-agreements/"}}})
	f := services["organizations"].Chapters["sla"]["published"]
	if f.Value != false || f.Source != "https://aws.amazon.com/legal/service-level-agreements/" {
		t.Fatalf("published = %+v", f)
	}
	if len(services["organizations"].Chapters["sla"]) != 1 {
		t.Fatalf("unexpected SLA facts: %+v", services["organizations"].Chapters["sla"])
	}
}

// select: all with several matching commitments (S3 storage classes) and a
// commitment conditioned on existence (VPC NAT gateway).
func TestSLASelectAll(t *testing.T) {
	services := map[string]*Service{
		"s3": {Service: "s3", Chapters: map[string]map[string]config.Fact{
			"availability": {
				"transition_storage_class__data": {Value: "STANDARD_IA", Origin: "static", Source: "a.tf#L1"},
				"transition_storage_class__logs": {Value: "GLACIER", Origin: "static", Source: "a.tf#L1"},
			},
		}},
		"vpc": {Service: "vpc", Chapters: map[string]map[string]config.Fact{
			"availability": {"nat_gateway_subnet": {Value: "subnet-1", Origin: "static", Source: "b.tf#L1"}},
		}},
	}
	s3url, vpcurl := "https://aws.amazon.com/s3/sla/", "https://aws.amazon.com/vpc/sla/"
	ApplySLA(services, &config.SLACatalog{Services: []config.ServiceSLA{
		{Service: "s3", Select: "all", Commitments: []config.Commitment{
			{Name: "S3 Standard", UptimePercent: 99.9, Publisher: "AWS", SourceURL: s3url, CheckedLastUpdated: "2025-01-01"},
			{Name: "S3 Standard-IA", UptimePercent: 99.0, When: []config.Condition{{Fact: "availability.transition_storage_class", Op: "in", Value: []any{"STANDARD_IA", "ONEZONE_IA"}}}, Publisher: "AWS", SourceURL: s3url, CheckedLastUpdated: "2025-01-01"},
			{Name: "S3 Express One Zone", UptimePercent: 99.95, When: []config.Condition{{Fact: "availability.transition_storage_class", Op: "eq", Value: "EXPRESS_ONEZONE"}}, Publisher: "AWS", SourceURL: s3url, CheckedLastUpdated: "2025-01-01"},
		}},
		{Service: "vpc", Select: "all", Commitments: []config.Commitment{
			{Name: "NAT Gateway", UptimePercent: 99.9, When: []config.Condition{{Fact: "availability.nat_gateway_subnet", Op: "exists"}}, Publisher: "AWS", SourceURL: vpcurl, CheckedLastUpdated: "2025-01-01"},
		}},
	}})
	s3 := services["s3"].Chapters["sla"]
	if s3["commitment__s3_standard"].Value != "S3 Standard" || s3["commitment__s3_standard_ia"].Value != "S3 Standard-IA" {
		t.Fatalf("s3 SLA facts = %+v", s3)
	}
	if _, ok := s3["commitment__s3_express_one_zone"]; ok {
		t.Fatal("Express One Zone must not apply")
	}
	if v := services["vpc"].Chapters["sla"]["uptime_percent__nat_gateway"].Value; v != 99.9 {
		t.Fatalf("vpc NAT gateway uptime = %v", v)
	}
}
