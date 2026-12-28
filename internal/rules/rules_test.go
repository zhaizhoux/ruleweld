package rules

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseRenderAndImportMultiAgent(t *testing.T) {
	raw := `---
id: go-backend
description: "Go backend standards"
globs:
  - "**/*.go"
  - "go.mod"
always_apply: false
priority: 20
---

- Wrap errors with %w.
- Run go test -race.
`
	r := ParseMarkdown(raw, ".agents/rules/go-backend.md")
	if r.ID != "go-backend" || r.AlwaysApply || len(r.Globs) != 2 || r.Priority != 20 {
		t.Fatalf("unexpected parsed rule: %+v", r)
	}

	rendered := RenderCanonical(r)
	if !strings.Contains(rendered, `globs:`) || !strings.Contains(rendered, `"**/*.go"`) {
		t.Fatalf("unexpected rendered canonical markdown:\n%s", rendered)
	}

	// Import existing CLAUDE.md + Cursor .mdc file
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "CLAUDE.md"), []byte("# Core\n- Always run tests.\n"), 0o644)
	_ = os.MkdirAll(filepath.Join(dir, ".cursor", "rules"), 0o755)
	_ = os.WriteFile(filepath.Join(dir, ".cursor", "rules", "frontend.mdc"),
		[]byte("---\ndescription: React UI\nglobs: src/**/*.tsx\nalwaysApply: false\n---\n\n- Prefer functional components.\n"), 0o644)

	imported, err := ImportFromRepo(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(imported) != 2 {
		t.Fatalf("expected 2 imported rules, got %d: %+v", len(imported), imported)
	}
}
