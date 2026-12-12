package document

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func readDoc(t *testing.T) (string, []byte) {
	t.Helper()
	p := filepath.Join("..", "..", "testdata", "repos", "s3-basic", "docs", "services", "prod", "s3.md")
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return p, b
}

func TestParseFixtureDocument(t *testing.T) {
	p, src := readDoc(t)
	d := Parse(p, src)
	if d.FrontErr != nil {
		t.Fatal(d.FrontErr)
	}
	if d.FrontMatter.Env != "prod" || d.FrontMatter.Chapters["migration"] != "draft" {
		t.Fatalf("front matter = %+v", d.FrontMatter)
	}
	if d.Title != "S3 基本設計書（prod）" {
		t.Fatalf("title = %q", d.Title)
	}
	wantTitles := []string{"概要", "サービス選定", "SLA", "可用性", "性能", "拡張性", "バックアップ・リストア", "移行性", "セキュリティ"}
	if len(d.Chapters) != len(wantTitles) {
		t.Fatalf("got %d chapters", len(d.Chapters))
	}
	for i, c := range d.Chapters {
		if c.Title != wantTitles[i] {
			t.Errorf("chapter %d title = %q, want %q", i, c.Title, wantTitles[i])
		}
		if !strings.HasPrefix(string(src[c.Start:]), "## ") {
			t.Errorf("chapter %d start offset does not point at its heading", i)
		}
	}
	if d.Chapters[6].Heading != "7. バックアップ・リストア" || d.Chapters[6].Line != 50 {
		t.Fatalf("chapter 7 = %+v", d.Chapters[6])
	}
}

func TestParseADR(t *testing.T) {
	p, src := readDoc(t)
	backup := Parse(p, src).Chapters[6]
	if len(backup.ADRs) != 1 {
		t.Fatalf("ADRs = %+v", backup.ADRs)
	}
	a := backup.ADRs[0]
	if a.ID != "ADR-s3-001" || a.Title != "旧バージョンの保持期間" || a.Fields["status"] != "accepted" || a.Fields["date"] != "2026-12-13" {
		t.Fatalf("ADR = %+v", a)
	}
	if !strings.HasPrefix(a.Fields["decision"], "旧バージョンを90 日間") {
		t.Fatalf("decision = %q", a.Fields["decision"])
	}
}

func TestParseLinksWithChapters(t *testing.T) {
	p, src := readDoc(t)
	d := Parse(p, src)
	var sla, decl int
	for _, l := range d.Links {
		if strings.HasPrefix(l.Title, "tf:sla.") {
			sla++
			if d.Chapters[l.Chapter].Title != "SLA" {
				t.Errorf("%s is in chapter %q", l.Title, d.Chapters[l.Chapter].Title)
			}
		}
		if l.Title == "decl:rpo_minutes" {
			decl++
			if l.Line != 54 {
				t.Errorf("decl link line = %d, want 54", l.Line)
			}
		}
	}
	if sla != 5 || decl != 1 {
		t.Fatalf("sla links = %d, decl links = %d", sla, decl)
	}
}

func TestTextsExcludeLinksAndCode(t *testing.T) {
	src := []byte("---\nenv: prod\nservice: s3\nchapters: {}\n---\n\n## 1. 概要\n\n保持は[14 日](a.tf#L1 \"tf:x.y\")で `code 7` とする。\n\n```\n99\n```\n")
	d := Parse("t.md", src)
	var all []string
	for _, tx := range d.Texts {
		all = append(all, tx.Text)
	}
	joined := strings.Join(all, "|")
	if strings.Contains(joined, "14") || strings.Contains(joined, "7") && !strings.Contains(joined, "1. 概要") || strings.Contains(joined, "99") {
		t.Fatalf("texts include link, code, or code block content: %q", joined)
	}
	if !strings.Contains(joined, "保持は") {
		t.Fatalf("prose missing: %q", joined)
	}
}

func TestMissingAndInvalidFrontMatter(t *testing.T) {
	if d := Parse("a.md", []byte("## 1. 概要\n")); d.FrontErr == nil || len(d.Chapters) != 1 {
		t.Fatalf("missing front matter: err=%v chapters=%d", d.FrontErr, len(d.Chapters))
	}
	d := Parse("b.md", []byte("---\nenv: prod\nservice: s3\nchapters: {overview: approved}\n---\n## 1. 概要\n"))
	if d.FrontErr == nil || !strings.Contains(d.FrontErr.Error(), "b.md (front matter)") {
		t.Fatalf("invalid front matter err = %v", d.FrontErr)
	}
	if len(d.Chapters) != 1 || d.Chapters[0].Line != 6 {
		t.Fatalf("chapters after invalid front matter = %+v", d.Chapters)
	}
}
