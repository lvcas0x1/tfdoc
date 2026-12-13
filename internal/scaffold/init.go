package scaffold

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/lvcas0x1/tfdoc/agent"
	"github.com/lvcas0x1/tfdoc/internal/config"
	"github.com/lvcas0x1/tfdoc/internal/terraform"
)

// Env is an environment to write into config.yaml.
type Env struct {
	Name   string
	Root   string
	Tfvars []string
}

// InitOptions configure tfdoc init.
type InitOptions struct {
	Root      string
	Presets   []string
	Envs      []Env    // detected when empty
	Owners    []string // CODEOWNERS owners; the section is skipped when empty
	Version   string
	PresetFS  fs.FS
	Templates fs.FS
}

// Change is one file init created, updated, or left alone.
type Change struct {
	Path   string `json:"path"`
	Action string `json:"action"` // created, updated, unchanged, skipped
	Note   string `json:"note,omitempty"`
}

// InitResult reports what init did and what a human must do next.
type InitResult struct {
	Envs        []Env    `json:"envs"`
	Changes     []Change `json:"changes"`
	ManualSteps []string `json:"manual_steps"`
}

// DetectEnvs finds environments: tfvars files in envs/ or environments/
// (one root), directories under envs/ or environments/ that contain .tf files
// (one root each), or a single environment at the repository root.
func DetectEnvs(root string) []Env {
	for _, dir := range []string{"envs", "environments"} {
		files, _ := filepath.Glob(filepath.Join(root, dir, "*.tfvars"))
		if len(files) > 0 {
			sort.Strings(files)
			var out []Env
			for _, f := range files {
				name := strings.TrimSuffix(filepath.Base(f), ".tfvars")
				out = append(out, Env{Name: sanitizeEnv(name), Root: ".", Tfvars: []string{path.Join(dir, filepath.Base(f))}})
			}
			sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
			return out
		}
	}
	for _, dir := range []string{"envs", "environments"} {
		entries, _ := os.ReadDir(filepath.Join(root, dir))
		var out []Env
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			if tf, _ := filepath.Glob(filepath.Join(root, dir, e.Name(), "*.tf")); len(tf) > 0 {
				out = append(out, Env{Name: sanitizeEnv(e.Name()), Root: path.Join(dir, e.Name())})
			}
		}
		if len(out) > 0 {
			return out
		}
	}
	return []Env{{Name: "default", Root: "."}}
}

func sanitizeEnv(s string) string {
	s = strings.ToLower(s)
	var b strings.Builder
	for _, r := range s {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-' {
			b.WriteRune(r)
		} else {
			b.WriteRune('-')
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" || out[0] < 'a' || out[0] > 'z' {
		out = "env-" + out
	}
	return out
}

func configYAML(envs []Env, version string) string {
	var b strings.Builder
	b.WriteString("# yaml-language-server: $schema=https://raw.githubusercontent.com/lvcas0x1/tfdoc/main/schemas/config.schema.json\n")
	b.WriteString("# Human-owned: agents are not allowed to edit this file.\n")
	if version != "" {
		fmt.Fprintf(&b, "tfdoc_version: %s\n", version)
	}
	b.WriteString("environments:\n")
	for _, e := range envs {
		fmt.Fprintf(&b, "  - name: %s\n    root: %s\n", e.Name, e.Root)
		if len(e.Tfvars) > 0 {
			fmt.Fprintf(&b, "    tfvars: [%s]\n", strings.Join(e.Tfvars, ", "))
		}
	}
	return b.String()
}

// Init writes the tfdoc files into a Terraform repository without
// overwriting existing files; shared files get a marked tfdoc section.
func Init(opts InitOptions) (*InitResult, error) {
	res := &InitResult{}
	known, err := PresetIDs(opts.PresetFS)
	if err != nil {
		return nil, err
	}
	for _, p := range opts.Presets {
		if !contains(known, p) {
			return nil, fmt.Errorf("unknown preset %q (available: %s)", p, strings.Join(known, ", "))
		}
	}
	envs := opts.Envs
	if len(envs) == 0 {
		envs = DetectEnvs(opts.Root)
	}
	res.Envs = envs
	cfg := configYAML(envs, opts.Version)
	if _, err := config.Decode[config.Config](config.KindConfig, ".tfdoc/config.yaml", []byte(cfg)); err != nil {
		return nil, err
	}
	mapping, err := MappingYAML(opts.PresetFS, opts.Presets)
	if err != nil {
		return nil, err
	}
	sla, err := SLAYAML(opts.PresetFS, opts.Presets)
	if err != nil {
		return nil, err
	}
	sections, err := fs.ReadFile(opts.Templates, "tfdoc/sections.yaml")
	if err != nil {
		return nil, err
	}
	rule, err := fs.ReadFile(opts.Templates, "tfdoc/rules/multi_az.rego")
	if err != nil {
		return nil, err
	}
	files := []struct{ rel, content string }{
		{".tfdoc/config.yaml", cfg},
		{".tfdoc/schema/sections.yaml", string(sections)},
		{".tfdoc/mapping.yaml", mapping},
		{".tfdoc/rules/multi_az.rego", string(rule)},
		{".tfdoc/style.md", agent.Style},
		{"docs/services/.gitkeep", ""},
	}
	if sla != "" {
		files = append(files, struct{ rel, content string }{".tfdoc/sla.yaml", sla})
	}
	for _, f := range files {
		wrote, err := writeFile(opts.Root, f.rel, []byte(f.content), false)
		if err != nil {
			return nil, err
		}
		res.add(f.rel, wrote, "already exists; left unchanged")
	}
	skills, err := WriteSkills(opts.Root, false)
	if err != nil {
		return nil, err
	}
	for _, rel := range append(append([]string{}, agent.SkillPaths...), agent.ImportSkillPaths...) {
		res.add(rel, containsPath(skills, rel), "already exists; left unchanged")
	}
	for _, step := range []struct {
		rel string
		fn  func() (bool, error)
	}{
		{"AGENTS.md", func() (bool, error) { return WriteAgentsMD(opts.Root) }},
		{".gitignore", func() (bool, error) {
			return mergeBlock(opts.Root, ".gitignore", codeownersBegin, codeownersEnd, codeownersBegin+"\n.tfdoc/.state/\n"+codeownersEnd+"\n")
		}},
		{".claude/settings.json", func() (bool, error) { return WriteClaudeSettings(opts.Root) }},
		{".codex/hooks.json", func() (bool, error) { return WriteCodexHooks(opts.Root) }},
	} {
		changed, err := step.fn()
		if err != nil {
			return nil, err
		}
		res.addUpdate(step.rel, changed)
	}
	if hook, skipped, err := InstallPreCommit(opts.Root); err != nil {
		return nil, err
	} else if hook != "" {
		res.Changes = append(res.Changes, Change{Path: hook, Action: "created"})
	} else if skipped != "" {
		res.Changes = append(res.Changes, Change{Path: ".git/hooks/pre-commit", Action: "skipped", Note: skipped})
		res.ManualSteps = append(res.ManualSteps, "Run `tfdoc check` in your pre-commit hook: "+skipped+".")
	}
	wf := WorkflowData{Version: InstallVersion(opts.Version), Envs: envs, DefaultBranch: DefaultBranch(opts.Root), Publish: "github_pages", Cron: DefaultCron}
	if cur, err := config.LoadFile[config.Config](config.KindConfig, filepath.Join(opts.Root, ".tfdoc", "config.yaml")); err == nil {
		wf.Envs = nil
		for _, e := range cur.Environments {
			wf.Envs = append(wf.Envs, Env{Name: e.Name, Root: e.Root, Tfvars: e.Tfvars})
		}
		if cur.Publish != nil {
			wf.Publish, wf.Bucket, wf.Prefix = cur.Publish.Target, cur.Publish.Bucket, cur.Publish.Prefix
		}
	}
	written, kept, err := WriteWorkflows(opts.Root, opts.Templates, wf)
	if err != nil {
		return nil, err
	}
	for _, w := range written {
		res.add(w, true, "")
	}
	for _, k := range kept {
		res.add(k, false, "already exists; left unchanged")
	}

	iamIn := IAMInput{DefaultBranch: wf.DefaultBranch, Owner: "<GITHUB_OWNER>", Repo: "<GITHUB_REPO>"}
	if o, r, ok := originRepo(opts.Root); ok {
		iamIn.Owner, iamIn.Repo = o, r
	}
	for _, e := range wf.Envs {
		if b, ok := terraform.FindS3Backend(opts.Root, e.Root); ok {
			iamIn.StateBucket, iamIn.StateKMSKeyID = b.Bucket, b.KMSKeyID
			if b.Key != "" && !contains(iamIn.StateKeys, b.Key) {
				iamIn.StateKeys = append(iamIn.StateKeys, b.Key)
			}
		}
	}
	if iamIn.ProviderActions, err = PresetActions(opts.PresetFS, opts.Presets); err != nil {
		return nil, err
	}
	iamFiles, err := IAMFiles(iamIn)
	if err != nil {
		return nil, err
	}
	iamPaths := make([]string, 0, len(iamFiles))
	for p := range iamFiles {
		iamPaths = append(iamPaths, p)
	}
	sort.Strings(iamPaths)
	for _, p := range iamPaths {
		wrote, err := writeFile(opts.Root, p, iamFiles[p], false)
		if err != nil {
			return nil, err
		}
		res.add(p, wrote, "already exists; left unchanged")
	}

	if len(opts.Owners) > 0 {
		changed, err := WriteCodeowners(opts.Root, opts.Owners)
		if err != nil {
			return nil, err
		}
		res.addUpdate(".github/CODEOWNERS", changed)
	} else {
		res.Changes = append(res.Changes, Change{Path: ".github/CODEOWNERS", Action: "skipped", Note: "no --owner given"})
		res.ManualSteps = append(res.ManualSteps, "Run `tfdoc init --owner @org/team` (or edit .github/CODEOWNERS) so humans review .tfdoc/schema, mapping.yaml, sla.yaml, and rules.")
	}
	res.ManualSteps = append(res.ManualSteps,
		"Review .tfdoc/config.yaml: environments were detected as "+envNames(envs)+".",
		"Run `tfdoc scan`, then ask your agent to write the documents (the tfdoc skill reads `tfdoc todo`).",
		"In Codex, review and trust the project hooks with /hooks.",
		"On GitHub, make the tfdoc check a required status check and enable \"Require review from Code Owners\" for the default branch.",
		"In AWS IAM, create the OIDC identity provider for https://token.actions.githubusercontent.com with audience sts.amazonaws.com.",
		"Create the drift role with the trust policy .tfdoc/iam/drift-role-trust.json and the plan role with .tfdoc/iam/plan-role-trust.json. Attach .tfdoc/iam/state-read.json to both, plus "+providerReadStep(len(iamIn.ProviderActions) > 0)+" Do not use AWS managed ReadOnlyAccess: it also allows reading data such as S3 objects.",
		"In the trust policies, replace "+placeholderAccount+". Keep the sub value that matches your repository: repositories created after July 15, 2026 (or opted in) use repo:OWNER@ID/REPO@ID, so fill in "+placeholderOwnerID+" and "+placeholderRepoID+"; otherwise delete that value.",
		"Set the repository variables TFDOC_DRIFT_ROLE_ARN, TFDOC_PLAN_ROLE_ARN (optional, enables plan summaries), and AWS_REGION.",
	)
	if iamIn.StateBucket == "" {
		res.ManualSteps = append(res.ManualSteps, "No backend \"s3\" block was found: replace <STATE_BUCKET> and <STATE_KEY> in .tfdoc/iam/state-read.json.")
	}
	return res, nil
}

func (r *InitResult) add(rel string, wrote bool, note string) {
	if wrote {
		r.Changes = append(r.Changes, Change{Path: rel, Action: "created"})
	} else {
		r.Changes = append(r.Changes, Change{Path: rel, Action: "unchanged", Note: note})
	}
}

func (r *InitResult) addUpdate(rel string, changed bool) {
	action := "unchanged"
	if changed {
		action = "updated"
	}
	r.Changes = append(r.Changes, Change{Path: rel, Action: action})
}

func containsPath(list []string, p string) bool { return contains(list, p) }

var originRe = regexp.MustCompile(`github\.com[:/]([^/]+)/([^/]+?)(?:\.git)?/?$`)

// originRepo reads owner and name from the origin remote.
func originRepo(root string) (string, string, bool) {
	cmd := exec.Command("git", "remote", "get-url", "origin")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return "", "", false
	}
	m := originRe.FindStringSubmatch(strings.TrimSpace(string(out)))
	if m == nil {
		return "", "", false
	}
	return m[1], m[2], true
}

func envNames(envs []Env) string {
	names := make([]string, len(envs))
	for i, e := range envs {
		names[i] = e.Name
	}
	return strings.Join(names, ", ")
}

func providerReadStep(generated bool) string {
	if generated {
		return ".tfdoc/iam/provider-read.json (the presets' refresh actions) and read-only (Describe/Get/List) actions for any service without a preset."
	}
	return "read-only (Describe/Get/List) actions for the services you document (no selected preset lists them)."
}
