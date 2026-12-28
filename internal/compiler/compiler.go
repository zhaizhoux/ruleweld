package compiler

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/zhaizhoux/ruleweld/internal/config"
	"github.com/zhaizhoux/ruleweld/internal/rules"
)

// Artifact represents one compiled agent-specific instruction file.
type Artifact struct {
	Target  string `json:"target"`
	RelPath string `json:"path"`
	Content string `json:"content"`
	SHA256  string `json:"sha256"`
	Tokens  int    `json:"tokens"`
}

// Compile generates deterministic target files for all enabled ecosystems in cfg.
func Compile(cfg *config.Config, ruleList []rules.Rule) []Artifact {
	cfg.Defaults()
	var artifacts []Artifact

	for _, target := range cfg.Targets {
		filtered := filterForTarget(ruleList, target)
		if len(filtered) == 0 {
			continue
		}
		switch target {
		case "claude":
			artifacts = append(artifacts, compileClaude(cfg.RulesDir, filtered)...)
		case "cursor":
			artifacts = append(artifacts, compileCursor(cfg.RulesDir, filtered)...)
		case "codex":
			artifacts = append(artifacts, compileCodex(cfg.RulesDir, filtered)...)
		case "copilot":
			artifacts = append(artifacts, compileCopilot(cfg.RulesDir, filtered)...)
		case "windsurf":
			artifacts = append(artifacts, compileWindsurf(cfg.RulesDir, filtered)...)
		}
	}

	sort.Slice(artifacts, func(i, j int) bool {
		return artifacts[i].RelPath < artifacts[j].RelPath
	})
	return artifacts
}

// WriteAll writes every compiled artifact under rootDir, creating parent directories as needed.
func WriteAll(rootDir string, artifacts []Artifact) error {
	for _, a := range artifacts {
		dest := filepath.Join(rootDir, filepath.FromSlash(a.RelPath))
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return fmt.Errorf("mkdir %s: %w", filepath.Dir(dest), err)
		}
		if err := os.WriteFile(dest, []byte(a.Content), 0o644); err != nil {
			return fmt.Errorf("write %s: %w", dest, err)
		}
	}
	return nil
}

func compileClaude(rulesDir string, list []rules.Rule) []Artifact {
	var out []Artifact
	var globalRules []rules.Rule
	for _, r := range list {
		if r.AlwaysApply || len(r.Globs) == 0 {
			globalRules = append(globalRules, r)
		} else {
			var b strings.Builder
			b.WriteString("---\npaths:\n")
			for _, g := range r.Globs {
				fmt.Fprintf(&b, "  - %q\n", g)
			}
			b.WriteString("---\n\n")
			b.WriteString(managedBanner(rulesDir, r.SourceFile))
			fmt.Fprintf(&b, "# %s\n\n%s\n", r.Description, strings.TrimSpace(r.Body))
			out = append(out, makeArtifact("claude", fmt.Sprintf(".claude/rules/%s.md", r.ID), b.String()))
		}
	}
	if len(globalRules) > 0 {
		var b strings.Builder
		b.WriteString(managedBanner(rulesDir, rulesDir))
		b.WriteString("# Project Instructions (Claude Code)\n")
		for _, r := range globalRules {
			fmt.Fprintf(&b, "\n## %s\n\n%s\n", r.Description, strings.TrimSpace(r.Body))
		}
		out = append(out, makeArtifact("claude", "CLAUDE.md", b.String()))
	}
	return out
}

func compileCursor(rulesDir string, list []rules.Rule) []Artifact {
	out := make([]Artifact, 0, len(list))
	for _, r := range list {
		var b strings.Builder
		b.WriteString("---\n")
		fmt.Fprintf(&b, "description: %q\n", r.Description)
		if len(r.Globs) > 0 {
			fmt.Fprintf(&b, "globs: %s\n", strings.Join(r.Globs, ", "))
		}
		fmt.Fprintf(&b, "alwaysApply: %t\n", r.AlwaysApply)
		b.WriteString("---\n\n")
		b.WriteString(managedBanner(rulesDir, r.SourceFile))
		b.WriteString(strings.TrimSpace(r.Body))
		b.WriteString("\n")
		out = append(out, makeArtifact("cursor", fmt.Sprintf(".cursor/rules/%s.mdc", r.ID), b.String()))
	}
	return out
}

func compileCodex(rulesDir string, list []rules.Rule) []Artifact {
	var b strings.Builder
	b.WriteString(managedBanner(rulesDir, rulesDir))
	b.WriteString("# Repository Agent Instructions (AGENTS.md)\n")
	for _, r := range list {
		fmt.Fprintf(&b, "\n## %s\n", r.Description)
		if len(r.Globs) > 0 && !r.AlwaysApply {
			fmt.Fprintf(&b, "_Applies to: `%s`_\n", strings.Join(r.Globs, "`, `"))
		}
		fmt.Fprintf(&b, "\n%s\n", strings.TrimSpace(r.Body))
	}
	return []Artifact{makeArtifact("codex", "AGENTS.md", b.String())}
}

func compileCopilot(rulesDir string, list []rules.Rule) []Artifact {
	var out []Artifact
	var globalRules []rules.Rule
	for _, r := range list {
		if r.AlwaysApply || len(r.Globs) == 0 {
			globalRules = append(globalRules, r)
		} else {
			var b strings.Builder
			b.WriteString("---\n")
			fmt.Fprintf(&b, "applyTo: %q\n", strings.Join(r.Globs, ","))
			b.WriteString("---\n\n")
			b.WriteString(managedBanner(rulesDir, r.SourceFile))
			fmt.Fprintf(&b, "# %s\n\n%s\n", r.Description, strings.TrimSpace(r.Body))
			out = append(out, makeArtifact("copilot", fmt.Sprintf(".github/instructions/%s.instructions.md", r.ID), b.String()))
		}
	}
	if len(globalRules) > 0 {
		var b strings.Builder
		b.WriteString(managedBanner(rulesDir, rulesDir))
		b.WriteString("# GitHub Copilot Repository Instructions\n")
		for _, r := range globalRules {
			fmt.Fprintf(&b, "\n## %s\n\n%s\n", r.Description, strings.TrimSpace(r.Body))
		}
		out = append(out, makeArtifact("copilot", ".github/copilot-instructions.md", b.String()))
	}
	return out
}

func compileWindsurf(rulesDir string, list []rules.Rule) []Artifact {
	var b strings.Builder
	b.WriteString(managedBanner(rulesDir, rulesDir))
	b.WriteString("# Windsurf Workspace Rules\n")
	for _, r := range list {
		fmt.Fprintf(&b, "\n## %s\n", r.Description)
		if len(r.Globs) > 0 && !r.AlwaysApply {
			fmt.Fprintf(&b, "Scope: %s\n", strings.Join(r.Globs, ", "))
		}
		fmt.Fprintf(&b, "\n%s\n", strings.TrimSpace(r.Body))
	}
	return []Artifact{makeArtifact("windsurf", ".windsurfrules", b.String())}
}

func filterForTarget(list []rules.Rule, target string) []rules.Rule {
	var out []rules.Rule
	for _, r := range list {
		if r.AppliesToTarget(target) {
			out = append(out, r)
		}
	}
	return out
}

func managedBanner(rulesDir, source string) string {
	return fmt.Sprintf("<!-- ruleweld:managed source=%s rules_dir=%s — edit canonical rules and run `ruleweld compile` -->\n\n", source, rulesDir)
}

func makeArtifact(target, relPath, content string) Artifact {
	sum := sha256.Sum256([]byte(content))
	return Artifact{
		Target:  target,
		RelPath: relPath,
		Content: content,
		SHA256:  hex.EncodeToString(sum[:8]),
		Tokens:  rules.EstimateTokens(content),
	}
}
