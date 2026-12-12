// Package mcpserver exposes tfdoc commands as MCP tools over stdio (design
// D11). Every tool calls the same internal/app function as the CLI and
// returns the same JSON as the command's --format json output.
package mcpserver

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/lvcas0x1/tfdoc/internal/app"
	"github.com/lvcas0x1/tfdoc/internal/check"
)

// ScanInput are the arguments of the scan tool.
type ScanInput struct {
	Env      string `json:"env,omitempty" jsonschema:"scan only this environment"`
	PlanJSON string `json:"plan_json,omitempty" jsonschema:"plan JSON (terraform show -json) for env, used to fill unknown facts"`
}

// NoInput is the argument type of tools without arguments.
type NoInput struct{}

// New builds the MCP server for the repository at root.
func New(root, version string) *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: "tfdoc", Version: version}, nil)
	opts := app.CheckOptions{RepoRoot: root}

	mcp.AddTool(s, &mcp.Tool{
		Name:        "scan",
		Description: "Extract facts from Terraform, write docs/services/<env>/<service>.facts.yaml, and update fact-link destinations. Same as `tfdoc scan --format json`.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in ScanInput) (*mcp.CallToolResult, app.ScanResult, error) {
		res, err := app.Scan(app.ScanOptions{RepoRoot: root, Version: version, Env: in.Env, PlanJSON: in.PlanJSON})
		if err != nil {
			return nil, app.ScanResult{}, err
		}
		return nil, *res, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "check",
		Description: "Verify the design documents against Terraform facts, the fixed structure, and the design principles. Same as `tfdoc check --format json`.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ NoInput) (*mcp.CallToolResult, check.Report, error) {
		rep, err := app.Check(opts)
		if err != nil {
			return nil, check.Report{}, err
		}
		return nil, *rep, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "todo",
		Description: "List the chapters to write or rewrite, with old and new values of changed facts. Same as `tfdoc todo --format json`.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ NoInput) (*mcp.CallToolResult, app.TodoResult, error) {
		res, err := app.Todo(opts)
		if err != nil {
			return nil, app.TodoResult{}, err
		}
		return nil, *res, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "lock",
		Description: "Record the facts each chapter was validated against, for chapters without agent errors. Same as `tfdoc lock --format json`.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ NoInput) (*mcp.CallToolResult, app.LockResult, error) {
		res, err := app.Lock(opts)
		if err != nil {
			return nil, app.LockResult{}, err
		}
		return nil, *res, nil
	})
	mcp.AddTool(s, &mcp.Tool{
		Name:        "drift",
		Description: "Convert a refresh-only plan (terraform show -json) to docs/status/<env>/drift.md and return the drifted attributes with fingerprints. Same as `tfdoc drift --format json`.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in DriftInput) (*mcp.CallToolResult, app.DriftResult, error) {
		res, err := app.Drift(app.DriftOptions{RepoRoot: root, Env: in.Env, PlanJSON: in.PlanJSON})
		if err != nil {
			return nil, app.DriftResult{}, err
		}
		return nil, *res, nil
	})
	mcp.AddTool(s, &mcp.Tool{
		Name:        "history",
		Description: "Fetch merged pull requests from GitHub (token from GITHUB_TOKEN or GH_TOKEN) and write docs/status/history.md. Same as `tfdoc history --format json`.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in HistoryInput) (*mcp.CallToolResult, app.HistoryResult, error) {
		res, err := app.History(ctx, app.HistoryOptions{RepoRoot: root, GitHubRepo: in.GitHubRepo, Full: in.Full})
		if err != nil {
			return nil, app.HistoryResult{}, err
		}
		return nil, *res, nil
	})
	mcp.AddTool(s, &mcp.Tool{
		Name:        "import_collect",
		Description: "Split existing Markdown design documents and every Terraform comment into statements in .tfdoc/import/bundle.json. Same as `tfdoc import collect --format json`.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in ImportCollectInput) (*mcp.CallToolResult, app.ImportCollectResult, error) {
		res, err := app.ImportCollect(root, in.From)
		if err != nil {
			return nil, app.ImportCollectResult{}, err
		}
		return nil, *res, nil
	})
	mcp.AddTool(s, &mcp.Tool{
		Name:        "import_verify",
		Description: "Compare .tfdoc/import/claims.yaml with the facts and write .tfdoc/import/report.md. Same as `tfdoc import verify --format json`.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ NoInput) (*mcp.CallToolResult, app.ImportVerifyResult, error) {
		res, err := app.ImportVerify(root)
		if err != nil {
			return nil, app.ImportVerifyResult{}, err
		}
		return nil, *res, nil
	})
	return s
}

// ImportCollectInput are the arguments of the import_collect tool.
type ImportCollectInput struct {
	From []string `json:"from,omitempty" jsonschema:"Markdown files to import, relative to the repository root"`
}

// HistoryInput are the arguments of the history tool.
type HistoryInput struct {
	GitHubRepo string `json:"github_repo,omitempty" jsonschema:"GitHub repository as owner/name"`
	Full       bool   `json:"full,omitempty" jsonschema:"rebuild from all merged pull requests"`
}

// DriftInput are the arguments of the drift tool.
type DriftInput struct {
	Env      string `json:"env" jsonschema:"environment the plan belongs to"`
	PlanJSON string `json:"plan_json" jsonschema:"refresh-only plan in JSON form, relative to the repository root"`
}

// Serve runs the server on standard input and output until the client
// disconnects.
func Serve(ctx context.Context, root, version string) error {
	return New(root, version).Run(ctx, &mcp.StdioTransport{})
}
