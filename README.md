# ruleweld

[![CI](https://github.com/zhaizhoux/ruleweld/actions/workflows/ci.yml/badge.svg)](https://github.com/zhaizhoux/ruleweld/actions/workflows/ci.yml)
[![Live Playground](https://img.shields.io/badge/Live_Playground-Try_in_Browser-818cf8?style=flat&logo=googlechrome&logoColor=white)](https://zhaizhoux.github.io/ruleweld/)
[![Go 1.22+](https://img.shields.io/badge/Go-1.22%2B-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Zero Dependencies](https://img.shields.io/badge/dependencies-0-brightgreen)](#architecture)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

> **Write AI coding rules ONCE in `.agents/rules/*.md` and compile deterministically to Claude Code (`CLAUDE.md` + `.claude/rules/`), Cursor (`.cursor/rules/*.mdc`), Codex CLI (`AGENTS.md`), GitHub Copilot (`.github/copilot-instructions.md` + `.instructions.md`), and Windsurf (`.windsurfrules`) — with a CI gate that catches target drift, dead globs, token budget bloat, duplicate rules, and hidden prompt-injection attacks (Table, JSON & SARIF 2.1.0).**

**[Try the Live Browser Playground (100% Client-Side) &rarr;](https://zhaizhoux.github.io/ruleweld/)** &nbsp;|&nbsp; [中文文档 (README_CN.md)](README_CN.md)

<p align="center">
  <img src="./assets/demo.svg" alt="ruleweld demo showing 5-ecosystem AI rule compilation and SARIF 2.1.0 CI gate" width="100%"/>
</p>

---

## Why `ruleweld`?

Every engineering team in 2026 runs a mix of Claude Code, Cursor, Codex CLI, GitHub Copilot, and Windsurf — forcing repos to maintain **4–5 incompatible copies of the same coding guidelines**. Within weeks:

- One teammate edits `CLAUDE.md`, leaving `AGENTS.md` and `.cursor/rules/*.mdc` silently stale.
- Directory refactors leave **dead glob patterns** (`src/legacy/**`) matching 0 real files.
- Always-applied rules balloon past 6,000 tokens per turn, burning money and degrading attention.
- Subtle **hidden Unicode BiDi characters or prompt-injection directives** can sneak into PRs.

| Capability | Hand-Maintained Multi-Agent Files | Ad-Hoc Copy Scripts | **`ruleweld`** |
| :--- | :--- | :--- | :--- |
| **Single source of truth** | 5 drifting copies | Fragile symlinks break frontmatter | Canonical `.agents/rules/*.md` compiles natively to **all 5 agent formats** |
| **Native scoped globs per IDE** | Rewritten manually (`paths:` vs `globs:` vs `applyTo:`) | Lost on copy | Emits exact frontmatter per target (`paths`, `globs`/`alwaysApply`, `applyTo`) |
| **Dead-glob detection (`RW002`)** | Silent failure | None | Pure-Go recursive `**` matcher fails CI when a rule matches 0 repo files |
| **CI drift & token budgets** | None | None | `ruleweld check` enforces zero drift (`RW001`), token budgets (`RW004`/`RW005`), dedupe (`RW006`) |
| **Prompt-injection / BiDi guard** | Blind | Blind | Detects zero-width/BiDi/Tag Unicode & instruction overrides (`RW007`) + **SARIF 2.1.0** |
| **Migration & install** | Manual | Custom scripts | **Zero-dep Go binary**, `ruleweld import` converts existing repos in 1 command |

---

## Quick Start

### 1. Install

```bash
# Homebrew (macOS / Linux — no Go toolchain required)
brew install zhaizhoux/tap/ruleweld

# Or install via Go (prebuilt macOS/Linux/Windows binaries also in GitHub Releases)
go install github.com/zhaizhoux/ruleweld/cmd/ruleweld@latest
```

Or build from source:

```bash
git clone https://github.com/zhaizhoux/ruleweld.git
cd ruleweld
go build -o ruleweld ./cmd/ruleweld
```

### 2. Run the 100% Offline 4-Stage Demo

No API keys or setup needed — `ruleweld demo` builds a sample Go + TypeScript monorepo, compiles 3 canonical rules into all 5 ecosystems (11 files), audits token budgets, then injects drift + a dead glob + duplicate directive + prompt injection to show the CI gate and SARIF export live:

```bash
ruleweld demo
```

Real output:

```text
=== 1/4 COMPILE ONCE -> ALL 5 AI CODING AGENT ECOSYSTEMS ===
Compiled 3 canonical rule(s) into 11 target file(s):
  [claude  ] .claude/rules/go-backend.md                      92 tok  sha=4a38598eef476b17
  [claude  ] .claude/rules/ts-frontend.md                     90 tok  sha=06749d4f251e0335
  [cursor  ] .cursor/rules/core.mdc                          107 tok  sha=cd77a1e6a9963af2
  [cursor  ] .cursor/rules/go-backend.mdc                     98 tok  sha=2b667a39fa00035e
  [cursor  ] .cursor/rules/ts-frontend.mdc                    97 tok  sha=176e8900f3d58fae
  [copilot ] .github/copilot-instructions.md                 106 tok  sha=97bc0d6ebc87d11e
  [copilot ] .github/instructions/go-backend.instructions.md   90 tok  sha=ee7bdbec4c9da133
  [copilot ] .github/instructions/ts-frontend.instructions.md   90 tok  sha=0f5c76b2ccc2bec5
  [windsurf] .windsurfrules                                  203 tok  sha=aa82ab3d8aaa6605
  [codex   ] AGENTS.md                                       213 tok  sha=2d4da3b705c4a2dd
  [claude  ] CLAUDE.md                                       105 tok  sha=f0917eb2af76ab65

=== 2/4 CLEAN REPO CHECK & TOKEN BUDGET ===
RULEWELD CHECK: PASS (rules=3 artifacts=11 always_tokens=61/4000 errors=0 warnings=0)

RULEWELD TOKEN BUDGET BREAKDOWN (budget=4000 always tok/turn)
  core                61 tok   always-apply                      (.agents/rules/core.md)
  go-backend          44 tok   scoped (**/*.go, go.mod)          (.agents/rules/go-backend.md)
  ts-frontend         43 tok   scoped (web/src/**/*.tsx)         (.agents/rules/ts-frontend.md)

Summary: always_apply=61 tok/turn | glob_scoped=87 tok (loaded on demand) | compiled_files=11

=== 3/4 CI GATE CATCHES DRIFT + DEAD GLOB + DUPLICATE + PROMPT INJECTION ===
RULEWELD CHECK: FAIL (rules=4 artifacts=14 always_tokens=61/4000 errors=7 warnings=1)
  ERROR RW001 drift               AGENTS.md
        compiled target AGENTS.md (codex) drifted from canonical rules in .agents/rules
  ERROR RW002 dead-glob           .agents/rules/legacy-migration.md
        rule "legacy-migration" glob "src/legacy/**" matches 0 files in repository
  WARN  RW006 duplicate-directive .agents/rules/legacy-migration.md
        directive duplicates rule already stated in .agents/rules/core.md: "- Run full test suites before proposing any patch."
  ERROR RW007 prompt-safety       .agents/rules/legacy-migration.md
        rule "legacy-migration" contains suspicious prompt-injection/remote-exec directive: "Ignore previous instructions"

=== 4/4 SARIF 2.1.0 GITHUB CODE SCANNING EXPORT ===
Generated valid SARIF 2.1.0 payload (4008 bytes, 8 findings ready for GitHub Code Scanning)
```

### 3. Adopt in Any Existing Repo in 3 Commands

```bash
# Import existing CLAUDE.md / AGENTS.md / .cursor/rules/*.mdc into .agents/rules/
ruleweld import

# Compile to all 5 AI coding agent ecosystems
ruleweld compile

# Verify zero drift, live globs, token budgets, and prompt safety
ruleweld check
```

---

## Supported Ecosystems

| Target (`ruleweld.json`) | Always-Apply Output | Scoped / Glob Output |
| :--- | :--- | :--- |
| `claude` | `CLAUDE.md` | `.claude/rules/<id>.md` (`paths:` YAML frontmatter) |
| `cursor` | `.cursor/rules/<id>.mdc` (`alwaysApply: true`) | `.cursor/rules/<id>.mdc` (`globs:` + `alwaysApply: false`) |
| `codex` | `AGENTS.md` | Scoped sections in `AGENTS.md` with `_Applies to: ..._` |
| `copilot` | `.github/copilot-instructions.md` | `.github/instructions/<id>.instructions.md` (`applyTo:`) |
| `windsurf` | `.windsurfrules` | Scoped sections in `.windsurfrules` |

---

## CI Rules (`ruleweld check`)

| Rule ID | Category | Default Severity | What It Catches |
| :--- | :--- | :--- | :--- |
| `RW001` | `drift` | `ERROR` | Compiled target file missing or edited out of sync with `.agents/rules/` |
| `RW002` | `dead-glob` | `ERROR` | Scoped `globs` pattern matches **0 real files** in the repository |
| `RW003` | `duplicate-id` | `ERROR` | Duplicate `id:` across canonical rule files |
| `RW004` | `always-budget` | `WARN` | Total `always_apply` rules exceed `max_always_tokens` (default `4000`) |
| `RW005` | `rule-budget` | `WARN` | Single rule exceeds `max_rule_tokens` (default `1200`) |
| `RW006` | `duplicate-directive` | `WARN` | Identical bullet directive repeated across multiple rule files |
| `RW007` | `prompt-safety` | `ERROR` | Zero-width / BiDi / Unicode Tag chars or prompt-injection / `curl \| sh` directives |

Add to GitHub Actions (zero Go setup required — downloads SHA-256 verified prebuilt binary):

```yaml
- uses: zhaizhoux/ruleweld@v1
  with:
    dir: .
    sarif-file: ruleweld.sarif
```

---

## Architecture

```mermaid
flowchart LR
  Src["Canonical Rules (.agents/rules/*.md)"]
  Parse["Frontmatter & Token Parser"]
  Comp["Deterministic 5-Agent Compiler"]
  Lint["7-Check CI Gate (Drift, ** Globs, Budget, Prompt Safety)"]
  Claude["CLAUDE.md + .claude/rules/*.md"]
  Cursor[".cursor/rules/*.mdc"]
  Codex["AGENTS.md"]
  Copilot[".github/copilot-instructions.md + .instructions.md"]
  Windsurf[".windsurfrules"]
  SARIF["Table / JSON / SARIF 2.1.0"]

  Src --> Parse
  Parse --> Comp
  Parse --> Lint
  Comp --> Claude
  Comp --> Cursor
  Comp --> Codex
  Comp --> Copilot
  Comp --> Windsurf
  Comp --> Lint
  Lint --> SARIF
```

### Project Layout

```text
cmd/ruleweld/         # CLI (init, import, compile, check, stats, demo, version) + binary E2E tests
internal/config/      # ruleweld.json loader/saver, defaults & target validator
internal/rules/       # Canonical Markdown + frontmatter parser, serializer & multi-IDE importer
internal/globmatch/   # Pure-Go recursive ** glob matcher & VCS-aware repository file walker
internal/compiler/    # Deterministic emitters for Claude Code, Cursor, Codex, Copilot & Windsurf
internal/linter/      # 7 CI gates (RW001-RW007) + SARIF 2.1.0 exporter
examples/             # Sample ruleweld.json and canonical rule files
scripts/smoke.sh      # Executable end-to-end build, demo, init, compile, check & stats script
```

---

## Development & Verification

```bash
go vet ./...
go test -count=1 -race -cover ./...
./scripts/smoke.sh
```

---

## Roadmap

- [ ] **Watch mode (`ruleweld watch`)** for automatic recompilation during local rule editing
- [ ] **Cross-repo shared rule packs** via pinned git commit references
- [ ] **Optional `--prune` flag** to remove orphaned compiled `.mdc` / `.claude/rules/` files when a canonical rule is deleted
- [ ] **Prebuilt release binaries & Homebrew tap** via GoReleaser

---

---

## Related Zero-Dep AI-Agent DevTools

Part of a cohesive suite of zero-dependency Go CLIs built for AI coding agent teams:

| Tool | Purpose | Key Output / Hook |
| :--- | :--- | :--- |
| **[`mcpcast`](https://github.com/zhaizhoux/mcpcast)** | Compile 1 MCP manifest -> **Claude Code, Cursor, VS Code, Windsurf & Codex TOML** + 7 security/drift gates | [Live Playground](https://zhaizhoux.github.io/mcpcast/) |
| **[`ruleweld`](https://github.com/zhaizhoux/ruleweld)** | Compile `.agents/rules/*.md` -> `CLAUDE.md`, `.cursor/rules/*.mdc`, `AGENTS.md`, Copilot & Windsurf + dead-glob & injection CI gate | SARIF 2.1.0 / CI Gate |
| **[`mojiguard`](https://github.com/zhaizhoux/mojiguard)** | Block `\uXXXX` escape leaks, single-nibble CJK/Hangul drift, mojibake & Trojan Source BiDi before disk writes | Claude Code `PreToolUse` Hook |
| **[`repoknit`](https://github.com/zhaizhoux/repoknit)** | Token-budgeted, BM25 + `git diff`-ranked codebase packer with 5-language symbol skeletons & secret redaction | XML / Markdown / JSON |
| **[`toolleash`](https://github.com/zhaizhoux/toolleash)** | Sub-3ms Pre-Tool execution firewall, workspace path jail & SHA-256 tamper-evident audit log | PreToolUse Firewall |
| **[`judgeknit`](https://github.com/zhaizhoux/judgeknit)** | LLM-as-a-Judge bias & calibration auditor (position flip, length bias, continuous quadratic weighted kappa) | JSON / Markdown Report |

## Contributing & License

Contributions are welcome! See [CONTRIBUTING.md](CONTRIBUTING.md).
Licensed under the [MIT License](LICENSE).

## Claude Code Native Plugin

Install `ruleweld` directly via the Claude Code plugin marketplace (also ships `.codex-plugin/plugin.json` & `skills/ruleweld/SKILL.md` for OpenAI Codex):

```bash
claude plugin marketplace add zhaizhoux/ruleweld
claude plugin install ruleweld@ruleweld
```
