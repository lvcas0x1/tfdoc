package config

import (
	"path/filepath"
	"testing"
)

func TestDefaultSections(t *testing.T) {
	path := filepath.Join("..", "..", "templates", "tfdoc", "sections.yaml")
	s, err := LoadFile[Sections](KindSections, path)
	if err != nil {
		t.Fatal(err)
	}
	wantOrder := []string{"overview", "service_selection", "sla", "availability", "performance", "scalability", "backup_restore", "migration", "security"}
	if len(s.Chapters) != len(wantOrder) {
		t.Fatalf("got %d chapters, want %d", len(s.Chapters), len(wantOrder))
	}
	for i, c := range s.Chapters {
		if c.ID != wantOrder[i] {
			t.Errorf("chapter %d = %q, want %q", i, c.ID, wantOrder[i])
		}
		wantDerivable := c.ID != "service_selection" && c.ID != "migration"
		if c.Derivable != wantDerivable {
			t.Errorf("chapter %q derivable = %v, want %v", c.ID, c.Derivable, wantDerivable)
		}
		if c.Title == "" {
			t.Errorf("chapter %q has no title", c.ID)
		}
	}
	if got := s.Chapters[2].RequiredFacts; len(got) == 0 {
		t.Error("sla chapter must require the SLA commitment facts")
	}
}
