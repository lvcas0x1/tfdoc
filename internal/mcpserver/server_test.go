package mcpserver_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/lvcas0x1/tfdoc/internal/cli"
	"github.com/lvcas0x1/tfdoc/internal/mcpserver"
)

func copyRepo(t *testing.T) string {
	t.Helper()
	src := filepath.Join("..", "..", "testdata", "repos", "s3-basic")
	dst := t.TempDir()
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(dst, rel), 0o755)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dst, rel), b, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	return dst
}

func connect(t *testing.T, repo string) *mcp.ClientSession {
	t.Helper()
	ctx := context.Background()
	serverT, clientT := mcp.NewInMemoryTransports()
	if _, err := mcpserver.New(repo, "test").Connect(ctx, serverT, nil); err != nil {
		t.Fatal(err)
	}
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil).Connect(ctx, clientT, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cs.Close() })
	return cs
}

func callJSON(t *testing.T, cs *mcp.ClientSession, name string, args any) any {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatal(err)
	}
	if res.IsError {
		t.Fatalf("%s returned a tool error: %+v", name, res.Content)
	}
	text, ok := res.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatalf("%s content = %T", name, res.Content[0])
	}
	var v any
	if err := json.Unmarshal([]byte(text.Text), &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func cliJSON(t *testing.T, args ...string) any {
	t.Helper()
	var out, errOut bytes.Buffer
	cli.Execute(args, &out, &errOut)
	var v any
	if err := json.Unmarshal(out.Bytes(), &v); err != nil {
		t.Fatalf("CLI output %q: %v (%s)", out.String(), err, errOut.String())
	}
	return v
}

// Scenario: Agent calls todo through MCP.
func TestTodoThroughMCPMatchesCLI(t *testing.T) {
	repo := copyRepo(t)
	tfvars := filepath.Join(repo, "envs", "prod.tfvars")
	b, _ := os.ReadFile(tfvars)
	if err := os.WriteFile(tfvars, []byte(strings.Replace(string(b), "= 90", "= 120", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	cs := connect(t, repo)
	callJSON(t, cs, "scan", map[string]any{})
	got := callJSON(t, cs, "todo", map[string]any{})
	want := cliJSON(t, "todo", "--repo", repo, "--format", "json")
	if !reflect.DeepEqual(got, want) {
		gj, _ := json.Marshal(got)
		wj, _ := json.Marshal(want)
		t.Fatalf("MCP todo differs from CLI:\nmcp: %s\ncli: %s", gj, wj)
	}
	if items := got.(map[string]any)["items"].([]any); len(items) == 0 {
		t.Fatal("todo should list the stale chapter")
	}
}

func TestCheckAndLockThroughMCP(t *testing.T) {
	repo := copyRepo(t)
	cs := connect(t, repo)
	got := callJSON(t, cs, "check", map[string]any{})
	want := cliJSON(t, "check", "--repo", repo, "--format", "json")
	if !reflect.DeepEqual(got, want) {
		t.Fatal("MCP check differs from CLI")
	}
	lock := callJSON(t, cs, "lock", map[string]any{}).(map[string]any)
	if len(lock["unlocked"].([]any)) != 0 {
		t.Fatalf("lock = %v", lock)
	}
}

func TestToolsAreListed(t *testing.T) {
	cs := connect(t, copyRepo(t))
	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tool := range res.Tools {
		names = append(names, tool.Name)
	}
	if strings.Join(names, ",") != "check,drift,history,import_collect,import_verify,lock,scan,todo" {
		t.Fatalf("tools = %v", names)
	}
}
