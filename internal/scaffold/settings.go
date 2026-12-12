package scaffold

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ProtectedPaths are human-owned files that agents must not edit (design D9).
var ProtectedPaths = []string{".tfdoc/schema/**", ".tfdoc/mapping.yaml", ".tfdoc/sla.yaml", ".tfdoc/rules/**", ".tfdoc/lock.json"}

// Hook commands installed for each agent.
const (
	ClaudePostToolUseCmd = "tfdoc hook claude-post-tool-use"
	ClaudeStopCmd        = "tfdoc hook claude-stop"
	CodexPostToolUseCmd  = "tfdoc hook codex-post-tool-use"
	CodexStopCmd         = "tfdoc hook codex-stop"
)

// denyRules are Claude Code permission rules. Edit rules cover every
// built-in file-edit tool, including Write; a leading "/" anchors the
// pattern at the project root (https://code.claude.com/docs/en/permissions).
func denyRules() []string {
	out := make([]string, len(ProtectedPaths))
	for i, p := range ProtectedPaths {
		out[i] = "Edit(/" + p + ")"
	}
	return out
}

// WriteClaudeSettings merges tfdoc's permission rules and hooks into
// .claude/settings.json, keeping every existing setting.
func WriteClaudeSettings(root string) (bool, error) {
	return mergeJSON(root, ".claude/settings.json", func(s map[string]any) {
		perms := object(s, "permissions")
		perms["deny"] = appendMissing(stringsOf(perms["deny"]), denyRules()...)
		hooks := object(s, "hooks")
		addHook(hooks, "PostToolUse", "Edit|Write", ClaudePostToolUseCmd, 0)
		addHook(hooks, "Stop", "", ClaudeStopCmd, 0)
	})
}

// WriteCodexHooks merges tfdoc's hooks into .codex/hooks.json. Codex runs
// project hooks only in trusted projects, after the user reviews them.
func WriteCodexHooks(root string) (bool, error) {
	return mergeJSON(root, ".codex/hooks.json", func(s map[string]any) {
		hooks := object(s, "hooks")
		addHook(hooks, "PostToolUse", "Edit|Write", CodexPostToolUseCmd, 0)
		addHook(hooks, "Stop", "", CodexStopCmd, 120)
	})
}

func mergeJSON(root, rel string, update func(map[string]any)) (bool, error) {
	p := filepath.Join(root, filepath.FromSlash(rel))
	s := map[string]any{}
	old, err := os.ReadFile(p)
	switch {
	case err == nil:
		if err := json.Unmarshal(old, &s); err != nil {
			return false, fmt.Errorf("%s: %w", rel, err)
		}
	case !os.IsNotExist(err):
		return false, err
	}
	update(s)
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	if err := enc.Encode(s); err != nil {
		return false, err
	}
	if bytes.Equal(old, buf.Bytes()) {
		return false, nil
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return false, err
	}
	return true, os.WriteFile(p, buf.Bytes(), 0o644)
}

func object(m map[string]any, key string) map[string]any {
	if o, ok := m[key].(map[string]any); ok {
		return o
	}
	o := map[string]any{}
	m[key] = o
	return o
}

func stringsOf(v any) []any {
	l, _ := v.([]any)
	return l
}

func appendMissing(list []any, values ...string) []any {
	have := map[string]bool{}
	for _, v := range list {
		if s, ok := v.(string); ok {
			have[s] = true
		}
	}
	for _, v := range values {
		if !have[v] {
			list = append(list, v)
		}
	}
	return list
}

// addHook adds a matcher group running command unless some group of the
// event already runs it.
func addHook(hooks map[string]any, event, matcher, command string, timeout int) {
	groups, _ := hooks[event].([]any)
	for _, g := range groups {
		gm, _ := g.(map[string]any)
		hs, _ := gm["hooks"].([]any)
		for _, h := range hs {
			if hm, _ := h.(map[string]any); hm["command"] == command {
				return
			}
		}
	}
	handler := map[string]any{"type": "command", "command": command}
	if timeout > 0 {
		handler["timeout"] = timeout
	}
	group := map[string]any{"hooks": []any{handler}}
	if matcher != "" {
		group["matcher"] = matcher
	}
	hooks[event] = append(groups, group)
}

// CODEOWNERS markers (CODEOWNERS uses # comments).
const (
	codeownersBegin = "# tfdoc:begin"
	codeownersEnd   = "# tfdoc:end"
)

// WriteCodeowners adds the tfdoc section to .github/CODEOWNERS, requiring
// review from owners for the human-owned files. lock.json is excluded:
// tfdoc lock updates it in every documentation change.
func WriteCodeowners(root string, owners []string) (bool, error) {
	if len(owners) == 0 {
		return false, errors.New("no code owners given")
	}
	for _, o := range owners {
		if !strings.HasPrefix(o, "@") && !strings.Contains(o, "@") {
			return false, fmt.Errorf("code owner %q must be @user, @org/team, or an email", o)
		}
	}
	who := strings.Join(owners, " ")
	var b strings.Builder
	b.WriteString(codeownersBegin + "\n# Human-owned tfdoc files: agents must not change them without review.\n")
	for _, p := range []string{"/.tfdoc/schema/", "/.tfdoc/mapping.yaml", "/.tfdoc/sla.yaml", "/.tfdoc/rules/"} {
		fmt.Fprintf(&b, "%s %s\n", p, who)
	}
	b.WriteString(codeownersEnd + "\n")
	return mergeBlock(root, ".github/CODEOWNERS", codeownersBegin, codeownersEnd, b.String())
}

// mergeBlock replaces the block between begin and end (inclusive) or appends it.
func mergeBlock(root, rel, begin, end, block string) (bool, error) {
	p := filepath.Join(root, filepath.FromSlash(rel))
	old, err := os.ReadFile(p)
	if err != nil && !os.IsNotExist(err) {
		return false, err
	}
	s := string(old)
	var out string
	if i := strings.Index(s, begin); i >= 0 {
		j := strings.Index(s[i:], end)
		if j < 0 {
			return false, fmt.Errorf("%s: %s without %s", rel, begin, end)
		}
		stop := i + j + len(end)
		if stop < len(s) && s[stop] == '\n' {
			stop++
		}
		out = s[:i] + block + s[stop:]
	} else if s == "" {
		out = block
	} else {
		out = strings.TrimRight(s, "\n") + "\n\n" + block
	}
	if out == s {
		return false, nil
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return false, err
	}
	return true, os.WriteFile(p, []byte(out), 0o644)
}
