package policy

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lvcas0x1/tfdoc/internal/config"
)

func sampleRules(t *testing.T) *Engine {
	t.Helper()
	e, err := Load(context.Background(), filepath.Join("..", "..", "templates", "tfdoc", "rules"))
	if err != nil {
		t.Fatal(err)
	}
	if e == nil {
		t.Fatal("no rules loaded")
	}
	return e
}

func slaFacts(commitment string) map[string]map[string]config.Fact {
	return map[string]map[string]config.Fact{"sla": {
		"commitment": {Value: commitment, Origin: "sla_catalog", Source: "https://aws.amazon.com/rds/aurora/sla/"},
	}}
}

// Scenario: Production requires the Multi-AZ SLA.
func TestSampleRuleSingleAZInProd(t *testing.T) {
	e := sampleRules(t)
	msgs, err := e.Evaluate(context.Background(), NewInput("prod", "aurora", slaFacts("Single-AZ"), nil))
	if err != nil {
		t.Fatal(err)
	}
	if len(msgs) != 1 || !strings.Contains(msgs[0], `"Single-AZ"`) {
		t.Fatalf("messages = %v", msgs)
	}
}

func TestSampleRuleAllowsMultiAZAndOtherEnvs(t *testing.T) {
	e := sampleRules(t)
	ctx := context.Background()
	for _, c := range []struct{ env, commitment string }{{"prod", "Multi-AZ"}, {"stg", "Single-AZ"}, {"prod", "Standard classes"}} {
		msgs, err := e.Evaluate(ctx, NewInput(c.env, "aurora", slaFacts(c.commitment), nil))
		if err != nil {
			t.Fatal(err)
		}
		if len(msgs) != 0 {
			t.Fatalf("%s/%s: unexpected messages %v", c.env, c.commitment, msgs)
		}
	}
}

func TestUnknownFactsAreNotKnown(t *testing.T) {
	facts := map[string]map[string]config.Fact{"sla": {"commitment": {Status: "unknown", Origin: "sla_catalog", Source: "x"}}}
	msgs, err := sampleRules(t).Evaluate(context.Background(), NewInput("prod", "aurora", facts, nil))
	if err != nil || len(msgs) != 0 {
		t.Fatalf("msgs=%v err=%v", msgs, err)
	}
}

func TestDeclaredAndChaptersInInput(t *testing.T) {
	dir := t.TempDir()
	rule := "package tfdoc.rules\n\ndeny contains msg if {\n\tinput.declared.rpo_minutes > 10\n\tinput.chapters.backup_restore == \"accepted\"\n\tmsg := \"rpo too long\"\n}\n"
	if err := os.WriteFile(filepath.Join(dir, "rpo.rego"), []byte(rule), 0o644); err != nil {
		t.Fatal(err)
	}
	e, err := Load(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	fm := &config.FrontMatter{Declared: map[string]any{"rpo_minutes": 15}, Chapters: map[string]string{"backup_restore": "accepted"}}
	msgs, err := e.Evaluate(context.Background(), NewInput("prod", "s3", nil, fm))
	if err != nil || len(msgs) != 1 || msgs[0] != "rpo too long" {
		t.Fatalf("msgs=%v err=%v", msgs, err)
	}
}

func TestNoRulesAndCompileErrors(t *testing.T) {
	if e, err := Load(context.Background(), filepath.Join(t.TempDir(), "missing")); e != nil || err != nil {
		t.Fatalf("missing dir: e=%v err=%v", e, err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "bad.rego"), []byte("package tfdoc.rules\ndeny contains if {"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(context.Background(), dir); err == nil {
		t.Fatal("expected a compile error")
	}
}
