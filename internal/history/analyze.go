package history

import (
	"os/exec"
	"path"
	"regexp"
	"sort"
	"strings"

	"github.com/lvcas0x1/tfdoc/internal/config"
	"github.com/lvcas0x1/tfdoc/internal/document"
)

// Entry is one pull request with what it changed.
type Entry struct {
	PR        PR          `json:"pr"`
	Terraform []string    `json:"terraform"`
	Documents []DocChange `json:"documents"`
	ADRs      []ADRChange `json:"adrs"`
	Warnings  []string    `json:"warnings,omitempty"`
}

// DocChange lists the chapters a pull request changed in one document.
type DocChange struct {
	Env      string   `json:"env"`
	Service  string   `json:"service"`
	File     string   `json:"file"`
	Chapters []string `json:"chapters"`
}

// ADRChange is a decision record added or whose status changed.
type ADRChange struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	File    string `json:"file"`
	Chapter string `json:"chapter"`
	From    string `json:"from"` // empty when the record was added
	To      string `json:"to"`
}

// GitShow returns a file at a revision, or ok=false when it does not exist.
type GitShow func(rev, file string) (content []byte, ok bool)

// RepoGit reads files from the git repository at root.
func RepoGit(root string) GitShow {
	return func(rev, file string) ([]byte, bool) {
		cmd := exec.Command("git", "show", rev+":"+file)
		cmd.Dir = root
		out, err := cmd.Output()
		return out, err == nil
	}
}

var docPath = regexp.MustCompile(`^docs/services/([^/]+)/([^/]+)\.md$`)

// Analyze compares each changed document at the merge commit with its first
// parent to find changed chapters and decision records.
func Analyze(pr PR, sections *config.Sections, git GitShow) Entry {
	e := Entry{PR: pr, Terraform: []string{}, Documents: []DocChange{}, ADRs: []ADRChange{}}
	titles := map[string]string{}
	for _, ch := range sections.Chapters {
		titles[ch.Title] = ch.ID
	}
	for _, f := range pr.Files {
		if strings.HasSuffix(f, ".tf") || strings.HasSuffix(f, ".tfvars") {
			e.Terraform = append(e.Terraform, f)
		}
		m := docPath.FindStringSubmatch(f)
		if m == nil {
			continue
		}
		if pr.MergeCommit == "" {
			e.Warnings = append(e.Warnings, f+": no merge commit; chapters not analyzed")
			continue
		}
		after, okAfter := git(pr.MergeCommit, f)
		before, _ := git(pr.MergeCommit+"^1", f)
		if !okAfter && len(before) == 0 {
			e.Warnings = append(e.Warnings, f+": not found in git history; fetch the full history (fetch-depth: 0)")
			continue
		}
		dc := DocChange{Env: m[1], Service: m[2], File: f, Chapters: changedChapters(f, before, after, titles)}
		if len(dc.Chapters) > 0 {
			e.Documents = append(e.Documents, dc)
		}
		e.ADRs = append(e.ADRs, adrChanges(f, before, after, titles)...)
	}
	return e
}

func chapterTexts(file string, src []byte, titles map[string]string) map[string]string {
	out := map[string]string{}
	if len(src) == 0 {
		return out
	}
	d := document.Parse(file, src)
	for _, c := range d.Chapters {
		if id, ok := titles[c.Title]; ok {
			out[id] = string(src[c.Start:c.End])
		}
	}
	return out
}

func changedChapters(file string, before, after []byte, titles map[string]string) []string {
	b, a := chapterTexts(file, before, titles), chapterTexts(file, after, titles)
	set := map[string]bool{}
	for id, text := range a {
		if b[id] != text {
			set[id] = true
		}
	}
	for id := range b {
		if _, ok := a[id]; !ok {
			set[id] = true
		}
	}
	out := make([]string, 0, len(set))
	for id := range set {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

type adrState struct {
	status, title, chapter string
}

func adrs(file string, src []byte, titles map[string]string) map[string]adrState {
	out := map[string]adrState{}
	if len(src) == 0 {
		return out
	}
	for _, c := range document.Parse(file, src).Chapters {
		for _, a := range c.ADRs {
			out[a.ID] = adrState{status: a.Fields["status"], title: a.Title, chapter: titles[c.Title]}
		}
	}
	return out
}

func adrChanges(file string, before, after []byte, titles map[string]string) []ADRChange {
	b, a := adrs(file, before, titles), adrs(file, after, titles)
	ids := make([]string, 0, len(a))
	for id := range a {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	var out []ADRChange
	for _, id := range ids {
		now := a[id]
		old, existed := b[id]
		if existed && old.status == now.status {
			continue
		}
		out = append(out, ADRChange{ID: id, Title: now.title, File: file, Chapter: now.chapter, From: old.status, To: now.status})
	}
	return out
}

// docAnchor is the relative link from docs/status/history.md to a document.
func docAnchor(file string) string {
	return path.Join("..", strings.TrimPrefix(file, "docs/"))
}
