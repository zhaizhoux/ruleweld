package rules

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// Rule represents one canonical agent coding rule from .agents/rules/*.md.
type Rule struct {
	ID          string   `json:"id"`
	Description string   `json:"description,omitempty"`
	Globs       []string `json:"globs,omitempty"`
	AlwaysApply bool     `json:"always_apply"`
	Targets     []string `json:"targets,omitempty"` // Empty means all configured targets
	Priority    int      `json:"priority"`          // Lower runs first (default 50)
	Body        string   `json:"body"`
	SourceFile  string   `json:"source_file"`
	Tokens      int      `json:"tokens"`
}

// AppliesToTarget reports whether the rule should be emitted for target.
func (r Rule) AppliesToTarget(target string) bool {
	if len(r.Targets) == 0 {
		return true
	}
	for _, t := range r.Targets {
		if strings.EqualFold(strings.TrimSpace(t), target) {
			return true
		}
	}
	return false
}

// EstimateTokens approximates BPE tokens (~3.8 chars/token for Markdown prose/code).
func EstimateTokens(text string) int {
	n := len(strings.TrimSpace(text))
	if n == 0 {
		return 0
	}
	t := (n*10 + 37) / 38
	if t < 1 {
		return 1
	}
	return t
}

// LoadDir reads all *.md canonical rule files under rulesDir, sorted by Priority then ID.
func LoadDir(rootDir, rulesDir string) ([]Rule, error) {
	absRulesDir := rulesDir
	if !filepath.IsAbs(absRulesDir) {
		absRulesDir = filepath.Join(rootDir, rulesDir)
	}
	entries, err := os.ReadDir(absRulesDir)
	if err != nil {
		return nil, fmt.Errorf("read rules dir %s: %w", absRulesDir, err)
	}

	var out []Rule
	for _, ent := range entries {
		if ent.IsDir() || !strings.HasSuffix(strings.ToLower(ent.Name()), ".md") {
			continue
		}
		full := filepath.Join(absRulesDir, ent.Name())
		raw, rerr := os.ReadFile(full)
		if rerr != nil {
			return nil, fmt.Errorf("read rule %s: %w", full, rerr)
		}
		rel, _ := filepath.Rel(rootDir, full)
		rule := ParseMarkdown(string(raw), filepath.ToSlash(rel))
		out = append(out, rule)
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].Priority != out[j].Priority {
			return out[i].Priority < out[j].Priority
		}
		if out[i].ID != out[j].ID {
			return out[i].ID < out[j].ID
		}
		return out[i].SourceFile < out[j].SourceFile
	})
	return out, nil
}

// ParseMarkdown parses a Markdown rule file with optional YAML frontmatter (`--- ... ---`).
func ParseMarkdown(raw, sourceFile string) Rule {
	defaultID := sanitizeID(strings.TrimSuffix(filepath.Base(sourceFile), filepath.Ext(sourceFile)))
	r := Rule{
		ID:         defaultID,
		Priority:   50,
		SourceFile: sourceFile,
	}

	alwaysSet := false
	body := raw
	normalized := strings.ReplaceAll(raw, "\r\n", "\n")
	if strings.HasPrefix(normalized, "---\n") {
		if end := strings.Index(normalized[4:], "\n---"); end >= 0 {
			fm := normalized[4 : 4+end]
			rest := normalized[4+end+4:]
			rest = strings.TrimPrefix(rest, "\n")
			body = strings.TrimSpace(rest)
			parseFrontmatter(fm, &r, &alwaysSet)
		}
	} else {
		body = strings.TrimSpace(normalized)
	}

	if r.ID == "" {
		r.ID = defaultID
	}
	if !alwaysSet {
		// Rules without globs default to always_apply=true; glob-scoped rules default to false.
		r.AlwaysApply = len(r.Globs) == 0
	}
	if r.Description == "" {
		r.Description = firstLineSummary(body, r.ID)
	}
	r.Body = body
	r.Tokens = EstimateTokens(r.Description + "\n" + r.Body)
	return r
}

func parseFrontmatter(fm string, r *Rule, alwaysSet *bool) {
	lines := strings.Split(fm, "\n")
	currentListKey := ""
	for _, rawLine := range lines {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "- ") && currentListKey != "" {
			item := unquote(strings.TrimSpace(line[2:]))
			if item != "" {
				appendListField(r, currentListKey, item)
			}
			continue
		}
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		key := strings.ToLower(strings.TrimSpace(k))
		val := strings.TrimSpace(v)
		currentListKey = ""

		switch key {
		case "id":
			if s := sanitizeID(unquote(val)); s != "" {
				r.ID = s
			}
		case "description":
			r.Description = unquote(val)
		case "always_apply", "alwaysapply":
			if b, err := strconv.ParseBool(strings.ToLower(unquote(val))); err == nil {
				r.AlwaysApply = b
				*alwaysSet = true
			}
		case "priority":
			if n, err := strconv.Atoi(unquote(val)); err == nil {
				r.Priority = n
			}
		case "globs", "paths", "applyto", "apply_to":
			if val == "" {
				currentListKey = "globs"
			} else {
				for _, item := range parseInlineList(val) {
					r.Globs = append(r.Globs, item)
				}
			}
		case "targets":
			if val == "" {
				currentListKey = "targets"
			} else {
				for _, item := range parseInlineList(val) {
					r.Targets = append(r.Targets, strings.ToLower(item))
				}
			}
		}
	}
}

func appendListField(r *Rule, key, item string) {
	switch key {
	case "globs":
		r.Globs = append(r.Globs, item)
	case "targets":
		r.Targets = append(r.Targets, strings.ToLower(item))
	}
}

func parseInlineList(val string) []string {
	s := strings.TrimSpace(val)
	if strings.HasPrefix(s, "[") && strings.HasSuffix(s, "]") {
		s = s[1 : len(s)-1]
	}
	if strings.TrimSpace(s) == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if item := unquote(strings.TrimSpace(p)); item != "" {
			out = append(out, item)
		}
	}
	return out
}

// RenderCanonical serializes a Rule back into canonical .agents/rules/<id>.md Markdown.
func RenderCanonical(r Rule) string {
	var b strings.Builder
	b.WriteString("---\n")
	fmt.Fprintf(&b, "id: %s\n", r.ID)
	fmt.Fprintf(&b, "description: %q\n", r.Description)
	fmt.Fprintf(&b, "always_apply: %t\n", r.AlwaysApply)
	fmt.Fprintf(&b, "priority: %d\n", r.Priority)
	if len(r.Globs) > 0 {
		b.WriteString("globs:\n")
		for _, g := range r.Globs {
			fmt.Fprintf(&b, "  - %q\n", g)
		}
	}
	if len(r.Targets) > 0 {
		fmt.Fprintf(&b, "targets: [%s]\n", strings.Join(r.Targets, ", "))
	}
	b.WriteString("---\n\n")
	b.WriteString(strings.TrimSpace(r.Body))
	b.WriteString("\n")
	return b.String()
}

// ImportFromRepo discovers existing CLAUDE.md, AGENTS.md, .cursor/rules/*.mdc,
// .github/copilot-instructions.md, and .windsurfrules files and converts them
// into canonical Rule structs (skipping files already generated by ruleweld).
func ImportFromRepo(rootDir string) ([]Rule, error) {
	var imported []Rule
	seenIDs := make(map[string]bool)

	addIfValid := func(relPath, idOverride string, always bool, priority int) {
		full := filepath.Join(rootDir, filepath.FromSlash(relPath))
		raw, err := os.ReadFile(full)
		if err != nil {
			return
		}
		txt := string(raw)
		if strings.Contains(txt, "ruleweld:managed") {
			return
		}
		rule := ParseMarkdown(txt, relPath)
		if idOverride != "" {
			rule.ID = sanitizeID(idOverride)
		}
		if len(rule.Globs) == 0 && always {
			rule.AlwaysApply = true
		}
		rule.Priority = priority
		if strings.TrimSpace(rule.Body) == "" {
			return
		}
		baseID := rule.ID
		suffix := 2
		for seenIDs[rule.ID] {
			rule.ID = fmt.Sprintf("%s-%d", baseID, suffix)
			suffix++
		}
		seenIDs[rule.ID] = true
		imported = append(imported, rule)
	}

	addIfValid("CLAUDE.md", "claude-core", true, 10)
	addIfValid("AGENTS.md", "agents-core", true, 15)
	addIfValid(".github/copilot-instructions.md", "copilot-core", true, 20)
	addIfValid(".windsurfrules", "windsurf-core", true, 25)

	// Import .cursor/rules/*.mdc
	cursorDir := filepath.Join(rootDir, ".cursor", "rules")
	if entries, err := os.ReadDir(cursorDir); err == nil {
		for _, ent := range entries {
			if ent.IsDir() || !strings.HasSuffix(strings.ToLower(ent.Name()), ".mdc") {
				continue
			}
			rel := filepath.ToSlash(filepath.Join(".cursor", "rules", ent.Name()))
			id := strings.TrimSuffix(ent.Name(), filepath.Ext(ent.Name()))
			addIfValid(rel, id, false, 30)
		}
	}

	// Import .claude/rules/*.md
	claudeDir := filepath.Join(rootDir, ".claude", "rules")
	if entries, err := os.ReadDir(claudeDir); err == nil {
		for _, ent := range entries {
			if ent.IsDir() || !strings.HasSuffix(strings.ToLower(ent.Name()), ".md") {
				continue
			}
			rel := filepath.ToSlash(filepath.Join(".claude", "rules", ent.Name()))
			id := strings.TrimSuffix(ent.Name(), filepath.Ext(ent.Name()))
			addIfValid(rel, id, false, 35)
		}
	}

	if len(imported) == 0 {
		return nil, fmt.Errorf("no importable CLAUDE.md, AGENTS.md, .cursor/rules/*.mdc, or copilot instruction files found in %s", rootDir)
	}
	return imported, nil
}

func unquote(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && ((s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'')) {
		return s[1 : len(s)-1]
	}
	return s
}

func sanitizeID(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(s)) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		} else {
			b.WriteByte('-')
		}
	}
	return strings.Trim(b.String(), "-_")
}

func firstLineSummary(body, fallback string) string {
	for _, line := range strings.Split(body, "\n") {
		t := strings.TrimSpace(strings.TrimLeft(line, "#-* "))
		if t != "" {
			if len(t) > 96 {
				return t[:93] + "..."
			}
			return t
		}
	}
	return "Coding rules for " + fallback
}
