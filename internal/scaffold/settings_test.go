package scaffold

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func readJSON(t *testing.T, p string) map[string]any {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestWriteClaudeSettingsMergesAndIsIdempotent(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, ".claude", "settings.json")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	existing := `{"model":"opus","permissions":{"deny":["Read(./.env)"],"allow":["Bash(make test)"]},"hooks":{"PostToolUse":[{"matcher":"Bash","hooks":[{"type":"command","command":"echo hi"}]}]}}`
	if err := os.WriteFile(p, []byte(existing), 0o644); err != nil {
		t.Fatal(err)
	}
	if changed, err := WriteClaudeSettings(root); err != nil || !changed {
		t.Fatalf("changed=%v err=%v", changed, err)
	}
	s := readJSON(t, p)
	if s["model"] != "opus" {
		t.Fatal("existing setting lost")
	}
	perms := s["permissions"].(map[string]any)
	deny := perms["deny"].([]any)
	want := []string{"Read(./.env)", "Edit(/.tfdoc/schema/**)", "Edit(/.tfdoc/mapping.yaml)", "Edit(/.tfdoc/sla.yaml)", "Edit(/.tfdoc/rules/**)", "Edit(/.tfdoc/lock.json)"}
	if len(deny) != len(want) {
		t.Fatalf("deny = %v", deny)
	}
	for i, w := range want {
		if deny[i] != w {
			t.Fatalf("deny[%d] = %v, want %s", i, deny[i], w)
		}
	}
	if perms["allow"] == nil {
		t.Fatal("allow rules lost")
	}
	hooks := s["hooks"].(map[string]any)
	post := hooks["PostToolUse"].([]any)
	if len(post) != 2 || post[1].(map[string]any)["matcher"] != "Edit|Write" {
		t.Fatalf("PostToolUse = %v", post)
	}
	stop := hooks["Stop"].([]any)[0].(map[string]any)["hooks"].([]any)[0].(map[string]any)
	if stop["command"] != ClaudeStopCmd {
		t.Fatalf("Stop = %v", stop)
	}
	if changed, _ := WriteClaudeSettings(root); changed {
		t.Fatal("second run changed settings")
	}
}

func TestWriteCodexHooks(t *testing.T) {
	root := t.TempDir()
	if _, err := WriteCodexHooks(root); err != nil {
		t.Fatal(err)
	}
	s := readJSON(t, filepath.Join(root, ".codex", "hooks.json"))
	b, _ := json.Marshal(s)
	for _, w := range []string{CodexPostToolUseCmd, CodexStopCmd, `"matcher":"Edit|Write"`, `"timeout":120`} {
		if !strings.Contains(string(b), w) {
			t.Errorf("hooks.json lacks %s: %s", w, b)
		}
	}
}

func TestWriteCodeowners(t *testing.T) {
	root := t.TempDir()
	if _, err := WriteCodeowners(root, nil); err == nil {
		t.Fatal("owners are required")
	}
	if _, err := WriteCodeowners(root, []string{"platform-team"}); err == nil {
		t.Fatal("owners must be @user, @org/team, or an email")
	}
	p := filepath.Join(root, ".github", "CODEOWNERS")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("* @lead\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := WriteCodeowners(root, []string{"@example/platform"}); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(p)
	s := string(b)
	if !strings.HasPrefix(s, "* @lead\n\n# tfdoc:begin") || !strings.Contains(s, "/.tfdoc/rules/ @example/platform") || strings.Contains(s, "lock.json") {
		t.Fatalf("CODEOWNERS = %q", s)
	}
	if changed, _ := WriteCodeowners(root, []string{"@example/platform"}); changed {
		t.Fatal("second run changed CODEOWNERS")
	}
}
