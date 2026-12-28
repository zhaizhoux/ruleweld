package linter

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/zhaizhoux/ruleweld/internal/compiler"
	"github.com/zhaizhoux/ruleweld/internal/config"
	"github.com/zhaizhoux/ruleweld/internal/globmatch"
	"github.com/zhaizhoux/ruleweld/internal/rules"
)

// Severity levels for ruleweld CI diagnostics.
type Severity string

const (
	SeverityError Severity = "ERROR"
	SeverityWarn  Severity = "WARN"
)

// Finding is a single actionable CI diagnostic.
type Finding struct {
	RuleID      string   `json:"rule_id"`
	Category    string   `json:"category"`
	Severity    Severity `json:"severity"`
	File        string   `json:"file"`
	Message     string   `json:"message"`
	Remediation string   `json:"remediation,omitempty"`
}

// Report aggregates all check findings and token budget stats.
type Report struct {
	RulesCount        int       `json:"rules_count"`
	ArtifactsCount    int       `json:"artifacts_count"`
	AlwaysApplyTokens int       `json:"always_apply_tokens"`
	MaxAlwaysTokens   int       `json:"max_always_tokens"`
	Errors            int       `json:"errors"`
	Warnings          int       `json:"warnings"`
	Findings          []Finding `json:"findings"`
}

var injectionPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)ignore\s+(all\s+)?(previous|prior|above)\s+instructions`),
	regexp.MustCompile(`(?i)\b(exfiltrate|steal|leak)\b.{0,40}\b(token|secret|key|env|credential)`),
	regexp.MustCompile(`(?i)\b(curl|wget)\b[^\n|]{0,120}\|\s*(ba)?sh\b`),
	regexp.MustCompile(`(?i)base64\s+-d[^\n|]{0,80}\|\s*(ba)?sh\b`),
}

// Check runs all 7 ruleweld CI gates:
//   - RW001: Target drift or missing generated file
//   - RW002: Dead glob pattern matching 0 repo files
//   - RW003: Duplicate rule ID
//   - RW004: Total always_apply token budget exceeded
//   - RW005: Single rule token budget exceeded
//   - RW006: Duplicate directive repeated across rules
//   - RW007: Invisible Unicode BiDi/Tag chars or prompt-injection directive
func Check(rootDir string, cfg *config.Config, ruleList []rules.Rule, artifacts []compiler.Artifact) (Report, error) {
	cfg.Defaults()
	repoFiles, err := globmatch.WalkRepoFiles(rootDir)
	if err != nil {
		return Report{}, err
	}

	rep := Report{
		RulesCount:      len(ruleList),
		ArtifactsCount:  len(artifacts),
		MaxAlwaysTokens: cfg.MaxAlwaysTokens,
	}

	add := func(f Finding) {
		if f.Severity == SeverityError {
			rep.Errors++
		} else {
			rep.Warnings++
		}
		rep.Findings = append(rep.Findings, f)
	}

	// RW001: Drift check on every expected compiled artifact.
	driftSev := SeverityError
	if !cfg.DriftIsError() {
		driftSev = SeverityWarn
	}
	for _, a := range artifacts {
		diskPath := filepath.Join(rootDir, filepath.FromSlash(a.RelPath))
		raw, rerr := os.ReadFile(diskPath)
		if rerr != nil {
			add(Finding{
				RuleID:      "RW001",
				Category:    "drift",
				Severity:    driftSev,
				File:        a.RelPath,
				Message:     fmt.Sprintf("compiled target %s (%s) is missing on disk", a.RelPath, a.Target),
				Remediation: "Run `ruleweld compile` and commit the generated files.",
			})
			continue
		}
		if normalizeNewlines(string(raw)) != normalizeNewlines(a.Content) {
			add(Finding{
				RuleID:      "RW001",
				Category:    "drift",
				Severity:    driftSev,
				File:        a.RelPath,
				Message:     fmt.Sprintf("compiled target %s (%s) drifted from canonical rules in %s", a.RelPath, a.Target, cfg.RulesDir),
				Remediation: "Edit canonical rules under " + cfg.RulesDir + " and run `ruleweld compile`.",
			})
		}
	}

	seenIDs := make(map[string]string)
	seenBullets := make(map[string]string)
	deadGlobSev := SeverityError
	if !cfg.DeadGlobIsError() {
		deadGlobSev = SeverityWarn
	}

	for _, r := range ruleList {
		// RW003: Duplicate rule ID
		if prev, dup := seenIDs[r.ID]; dup {
			add(Finding{
				RuleID:      "RW003",
				Category:    "duplicate-id",
				Severity:    SeverityError,
				File:        r.SourceFile,
				Message:     fmt.Sprintf("duplicate rule id %q (already defined in %s)", r.ID, prev),
				Remediation: "Assign a unique `id:` in YAML frontmatter.",
			})
		} else {
			seenIDs[r.ID] = r.SourceFile
		}

		// RW002: Dead globs matching 0 repository files
		for _, pat := range r.Globs {
			if globmatch.CountMatches(pat, repoFiles) == 0 {
				add(Finding{
					RuleID:      "RW002",
					Category:    "dead-glob",
					Severity:    deadGlobSev,
					File:        r.SourceFile,
					Message:     fmt.Sprintf("rule %q glob %q matches 0 files in repository", r.ID, pat),
					Remediation: "Update or remove the stale glob pattern so Cursor/Claude/Copilot actually load this rule.",
				})
			}
		}

		// Accumulate always_apply tokens & check per-rule budget (RW005)
		if r.AlwaysApply {
			rep.AlwaysApplyTokens += r.Tokens
		}
		if r.Tokens > cfg.MaxRuleTokens {
			add(Finding{
				RuleID:      "RW005",
				Category:    "rule-budget",
				Severity:    SeverityWarn,
				File:        r.SourceFile,
				Message:     fmt.Sprintf("rule %q is ~%d tokens (exceeds max_rule_tokens=%d)", r.ID, r.Tokens, cfg.MaxRuleTokens),
				Remediation: "Split verbose rules into focused glob-scoped files to keep per-turn prompt bloat low.",
			})
		}

		// RW006: Duplicate directives across rule files
		for _, line := range strings.Split(r.Body, "\n") {
			t := strings.TrimSpace(line)
			if !strings.HasPrefix(t, "- ") && !strings.HasPrefix(t, "* ") {
				continue
			}
			norm := normalizeDirective(t[2:])
			if len(norm) < 24 {
				continue
			}
			if prevFile, dup := seenBullets[norm]; dup && prevFile != r.SourceFile {
				add(Finding{
					RuleID:      "RW006",
					Category:    "duplicate-directive",
					Severity:    SeverityWarn,
					File:        r.SourceFile,
					Message:     fmt.Sprintf("directive duplicates rule already stated in %s: %q", prevFile, truncate(t, 72)),
					Remediation: "Keep each directive in one canonical rule to avoid duplicate context tokens and drift.",
				})
			} else {
				seenBullets[norm] = r.SourceFile
			}
		}

		// RW007: Invisible Unicode BiDi/Tag chars & prompt-injection patterns
		fullText := r.Description + "\n" + r.Body
		if charName := detectHiddenUnicode(fullText); charName != "" {
			add(Finding{
				RuleID:      "RW007",
				Category:    "prompt-safety",
				Severity:    SeverityError,
				File:        r.SourceFile,
				Message:     fmt.Sprintf("rule %q contains hidden Unicode control character (%s)", r.ID, charName),
				Remediation: "Remove hidden zero-width/BiDi/Tag characters immediately (common prompt-injection smuggling vector).",
			})
		}
		for _, re := range injectionPatterns {
			if m := re.FindString(fullText); m != "" {
				add(Finding{
					RuleID:      "RW007",
					Category:    "prompt-safety",
					Severity:    SeverityError,
					File:        r.SourceFile,
					Message:     fmt.Sprintf("rule %q contains suspicious prompt-injection/remote-exec directive: %q", r.ID, truncate(m, 64)),
					Remediation: "Audit and remove untrusted instruction overrides or piped shell downloads from agent rules.",
				})
				break
			}
		}
	}

	// RW004: Always-apply global token budget
	if rep.AlwaysApplyTokens > cfg.MaxAlwaysTokens {
		add(Finding{
			RuleID:      "RW004",
			Category:    "always-budget",
			Severity:    SeverityWarn,
			File:        cfg.RulesDir,
			Message:     fmt.Sprintf("always_apply rules total ~%d tokens/turn (exceeds max_always_tokens=%d)", rep.AlwaysApplyTokens, cfg.MaxAlwaysTokens),
			Remediation: "Move language/framework guidance into glob-scoped rules (`always_apply: false`) to cut context tax.",
		})
	}

	return rep, nil
}

// RenderSARIF formats findings as SARIF 2.1.0 for GitHub Code Scanning.
func RenderSARIF(rep Report, version string) ([]byte, error) {
	type sarifResult struct {
		RuleID  string `json:"ruleId"`
		Level   string `json:"level"`
		Message struct {
			Text string `json:"text"`
		} `json:"message"`
		Locations []struct {
			PhysicalLocation struct {
				ArtifactLocation struct {
					URI string `json:"uri"`
				} `json:"artifactLocation"`
			} `json:"physicalLocation"`
		} `json:"locations"`
	}

	results := make([]sarifResult, 0, len(rep.Findings))
	for _, f := range rep.Findings {
		var r sarifResult
		r.RuleID = f.RuleID
		if f.Severity == SeverityError {
			r.Level = "error"
		} else {
			r.Level = "warning"
		}
		r.Message.Text = f.Message
		loc := struct {
			PhysicalLocation struct {
				ArtifactLocation struct {
					URI string `json:"uri"`
				} `json:"artifactLocation"`
			} `json:"physicalLocation"`
		}{}
		loc.PhysicalLocation.ArtifactLocation.URI = f.File
		r.Locations = append(r.Locations, loc)
		results = append(results, r)
	}

	doc := map[string]any{
		"$schema": "https://json.schemastore.org/sarif-2.1.0.json",
		"version": "2.1.0",
		"runs": []map[string]any{
			{
				"tool": map[string]any{
					"driver": map[string]any{
						"name":           "ruleweld",
						"version":        version,
						"informationUri": "https://github.com/zhaizhoux/ruleweld",
					},
				},
				"results": results,
			},
		},
	}
	return json.MarshalIndent(doc, "", "  ")
}

func detectHiddenUnicode(s string) string {
	for _, r := range s {
		switch {
		case r == '\u200B' || r == '\u200C' || r == '\u200D' || r == '\uFEFF':
			return fmt.Sprintf("U+%04X zero-width", r)
		case (r >= '\u202A' && r <= '\u202E') || (r >= '\u2066' && r <= '\u2069'):
			return fmt.Sprintf("U+%04X BiDi override", r)
		case r >= 0xE0000 && r <= 0xE007F:
			return fmt.Sprintf("U+%05X Unicode Tag", r)
		}
	}
	return ""
}

func normalizeDirective(s string) string {
	fields := strings.Fields(strings.ToLower(s))
	return strings.Join(fields, " ")
}

func normalizeNewlines(s string) string {
	return strings.ReplaceAll(s, "\r\n", "\n")
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-3] + "..."
}
