package scaffold

import (
	"bytes"
	"io/fs"
	"os/exec"
	"path"
	"regexp"
	"strings"
	"text/template"
)

// WorkflowData fills the workflow templates.
type WorkflowData struct {
	Version       string // tfdoc version to install; "latest" for development builds
	Envs          []Env
	DefaultBranch string
	Publish       string // github_pages or s3
	Bucket        string
	Prefix        string
	Cron          string
}

// DefaultCron runs drift detection daily at 00:00 UTC.
const DefaultCron = "0 0 * * *"

var releaseVersion = regexp.MustCompile(`^v\d+\.\d+\.\d+$`)

// InstallVersion returns the version workflows install: the running
// release, or latest for development builds.
func InstallVersion(v string) string {
	if releaseVersion.MatchString(v) {
		return v
	}
	return "latest"
}

// DefaultBranch reads origin's default branch from git, or returns main.
func DefaultBranch(root string) string {
	cmd := exec.Command("git", "symbolic-ref", "--short", "refs/remotes/origin/HEAD")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return "main"
	}
	return strings.TrimPrefix(strings.TrimSpace(string(out)), "origin/")
}

// Workflows are the generated workflow files, keyed by template name.
var Workflows = []string{"tfdoc-pr.yml", "tfdoc-publish.yml", "tfdoc-drift.yml"}

// RenderWorkflow renders one workflow template.
func RenderWorkflow(templates fs.FS, name string, data WorkflowData) (string, error) {
	src, err := fs.ReadFile(templates, "github/workflows/"+name+".tmpl")
	if err != nil {
		return "", err
	}
	t, err := template.New(name).Delims("[[", "]]").Option("missingkey=error").Parse(string(src))
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// WriteWorkflows writes the workflows under .github/workflows without
// overwriting existing files. It returns the paths it wrote.
func WriteWorkflows(root string, templates fs.FS, data WorkflowData) ([]string, []string, error) {
	var written, kept []string
	for _, name := range Workflows {
		content, err := RenderWorkflow(templates, name, data)
		if err != nil {
			return nil, nil, err
		}
		rel := path.Join(".github", "workflows", name)
		ok, err := writeFile(root, rel, []byte(content), false)
		if err != nil {
			return nil, nil, err
		}
		if ok {
			written = append(written, rel)
		} else {
			kept = append(kept, rel)
		}
	}
	return written, kept, nil
}
