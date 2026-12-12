package lock

import (
	"path/filepath"
	"testing"

	"github.com/lvcas0x1/tfdoc/internal/config"
)

func facts(v any, source string) map[string]config.Fact {
	return map[string]config.Fact{"noncurrent_days": {Value: v, Origin: "static", Source: source, Note: "n"}}
}

func TestHashIgnoresSourceAndNote(t *testing.T) {
	a := Hash(Input{Facts: facts(int64(90), "envs/prod.tfvars#L8")})
	b := Hash(Input{Facts: map[string]config.Fact{"noncurrent_days": {Value: int64(90), Origin: "static", Source: "envs/prod.tfvars#L11"}}})
	if a != b {
		t.Fatal("source line or note changed the hash")
	}
	if a == Hash(Input{Facts: facts(int64(120), "envs/prod.tfvars#L8")}) {
		t.Fatal("a value change did not change the hash")
	}
	if a == Hash(Input{Facts: facts(int64(90), "x"), Declared: map[string]any{"rpo_minutes": 15}}) {
		t.Fatal("declared values are not part of the hash")
	}
	if a == Hash(Input{Facts: facts(int64(90), "x"), RequiredFacts: []string{"noncurrent_days"}}) {
		t.Fatal("required facts are not part of the hash")
	}
}

func TestHashStableAcrossJSONRoundTrip(t *testing.T) {
	if Hash(Input{Facts: facts(int64(90), "a")}) != Hash(Input{Facts: facts(float64(90), "a")}) {
		t.Fatal("int64 and float64 of the same number hash differently")
	}
}

func TestDiffAndRoundTrip(t *testing.T) {
	old := Snapshot(map[string]config.Fact{"a": {Value: int64(1)}, "gone": {Value: "x"}, "k": {Status: "unknown"}})
	path := filepath.Join(t.TempDir(), "lock.json")
	if _, err := Write(path, &File{Version: Version, Chapters: map[string]Entry{"prod/s3/x": {Hash: "h", Facts: old}}}); err != nil {
		t.Fatal(err)
	}
	f, err := Read(path)
	if err != nil {
		t.Fatal(err)
	}
	changes := Diff(f.Chapters["prod/s3/x"].Facts, map[string]config.Fact{"a": {Value: int64(2)}, "k": {Status: "unknown"}, "new": {Value: true}})
	if len(changes) != 3 || changes[0].Fact != "a" || changes[0].New != float64(2) || changes[1].Fact != "gone" || changes[1].New != nil || changes[2].Fact != "new" || changes[2].Old != nil {
		t.Fatalf("changes = %+v", changes)
	}
	if changed, _ := Write(path, f); changed {
		t.Fatal("rewriting identical content reported a change")
	}
}
