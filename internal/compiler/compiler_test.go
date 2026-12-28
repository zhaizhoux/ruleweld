package compiler

import (
	"strings"
	"testing"

	"github.com/zhaizhoux/ruleweld/internal/config"
	"github.com/zhaizhoux/ruleweld/internal/rules"
)

func TestCompileAllFiveAgentTargets(t *testing.T) {
	cfg := &config.Config{}
	cfg.Defaults()

	list := []rules.Rule{
		{
			ID:          "core",
			Description: "Core Engineering Rules",
			AlwaysApply: true,
			Priority:    10,
			Body:        "- Keep PRs focused and run tests before committing.",
			SourceFile:  ".agents/rules/00-core.md",
		},
		{
			ID:          "go-backend",
			Description: "Go Backend Rules",
			Globs:       []string{"**/*.go", "go.mod"},
			AlwaysApply: false,
			Priority:    20,
			Body:        "- Wrap errors with %w and run go test -race.",
			SourceFile:  ".agents/rules/10-go.md",
		},
	}

	arts := Compile(cfg, list)
	wantPaths := map[string]string{
		"CLAUDE.md":                                       "Core Engineering Rules",
		".claude/rules/go-backend.md":                     `paths:`,
		".cursor/rules/core.mdc":                          "alwaysApply: true",
		".cursor/rules/go-backend.mdc":                    "globs: **/*.go, go.mod",
		"AGENTS.md":                                       "Applies to: `**/*.go`, `go.mod`",
		".github/copilot-instructions.md":                 "GitHub Copilot Repository Instructions",
		".github/instructions/go-backend.instructions.md": `applyTo: "**/*.go,go.mod"`,
		".windsurfrules":                                  "Windsurf Workspace Rules",
	}

	got := make(map[string]Artifact, len(arts))
	for _, a := range arts {
		got[a.RelPath] = a
	}
	if len(got) != len(wantPaths) {
		t.Fatalf("expected %d artifacts, got %d (%v)", len(wantPaths), len(got), got)
	}
	for path, sub := range wantPaths {
		a, ok := got[path]
		if !ok {
			t.Fatalf("missing expected artifact %s", path)
		}
		if !strings.Contains(a.Content, sub) {
			t.Fatalf("artifact %s missing %q:\n%s", path, sub, a.Content)
		}
	}
}
