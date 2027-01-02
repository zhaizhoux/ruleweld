---
name: ruleweld
description: Compile canonical .agents/rules/*.md files into OpenAI Codex AGENTS.md, Claude Code CLAUDE.md, Cursor .mdc, VS Code Copilot, and Windsurf rules, and lint for dead globs, token budgets, or prompt-injection patterns.
---

# ruleweld — Multi-IDE AI Coding Rules Compiler & Linter

Use this skill whenever a repository needs synchronized rules across OpenAI Codex CLI (`AGENTS.md`), Claude Code (`CLAUDE.md`), Cursor (`.cursor/rules/*.mdc`), GitHub Copilot, and Windsurf.

## Workflow

1. Install the zero-dependency Go binary if not present:
   ```bash
   brew install zhaizhoux/tap/ruleweld
   ```
2. Author or edit canonical Markdown rules under `.agents/rules/*.md`.
3. Deterministically compile all IDE targets:
   ```bash
   ruleweld build
   ```
4. Audit for drift, dead globs, token-budget blowups, and prompt-injection patterns (with SARIF 2.1.0 output for CI):
   ```bash
   ruleweld check --format sarif
   ```
5. Or preview compilation locally in the browser at https://zhaizhoux.github.io/ruleweld/.
