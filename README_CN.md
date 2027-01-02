# ruleweld

[![CI](https://github.com/zhaizhoux/ruleweld/actions/workflows/ci.yml/badge.svg)](https://github.com/zhaizhoux/ruleweld/actions/workflows/ci.yml)
[![Live Playground](https://img.shields.io/badge/在线体验-Live_Playground-818cf8?style=flat&logo=googlechrome&logoColor=white)](https://zhaizhoux.github.io/ruleweld/)
[![Go 1.22+](https://img.shields.io/badge/Go-1.22%2B-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Zero Dependencies](https://img.shields.io/badge/dependencies-0-brightgreen)](#架构设计)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

> **一份规范源（`.agents/rules/*.md`），一键确定性编译同步至 5 大 AI 编码助手生态：Claude Code（`CLAUDE.md` + `.claude/rules/`）、Cursor（`.cursor/rules/*.mdc`）、Codex CLI（`AGENTS.md`）、GitHub Copilot（`.github/copilot-instructions.md` + `.instructions.md`）与 Windsurf（`.windsurfrules`）——内置 CI 防漂移、死 Glob 拦截、Token 预算控制、重复指令去重与隐藏 Unicode / 提示词注入门禁（支持 Table / JSON / SARIF 2.1.0）。**

**[立即打开在线 Playground（纯浏览器本地运行）&rarr;](https://zhaizhoux.github.io/ruleweld/)** &nbsp;|&nbsp; [English Documentation (README.md)](README.md)

<p align="center">
  <img src="./assets/demo.svg" alt="ruleweld 演示：5 大 AI 编码生态规则编译与 SARIF 2.1.0 CI 门禁" width="100%"/>
</p>

---

## 解决什么痛点？

当团队成员同时混用 Claude Code、Cursor、Codex CLI、GitHub Copilot 与 Windsurf 时，每个仓库都要手工维护 **4–5 份格式各异的规则文件**：

- 改了 `CLAUDE.md` 忘了同步 `AGENTS.md` 与 `.cursor/rules/*.mdc`，规则迅速漂移；
- 目录重构后，旧规则里的 `globs`（如 `src/legacy/**`）**匹配 0 个文件却静默失效**；
- 全局 `always_apply` 规则越堆越大，每轮对话白白烧掉数千 Token；
- PR 里混入隐藏零宽/BiDi 控制字符或提示词注入指令难以人工肉眼察觉。

`ruleweld` 用单个零依赖 Go 二进制彻底解决：

| 痛点 | 手工维护 5 份文件 | 简单复制脚本 | **`ruleweld`** |
| :--- | :--- | :--- | :--- |
| **单一事实来源** | 5 处各自漂移 | 软链接破坏 Frontmatter | `.agents/rules/*.md` 统一维护，**一次编译输出 5 大生态原生格式** |
| **作用域 Glob 语法转换** | 手写 `paths:` / `globs:` / `applyTo:` | 丢失作用域 | 按目标自动生成规范 YAML Frontmatter |
| **死 Glob 拦截（`RW002`）** | 静默失效 | 无检测 | 纯 Go 递归 `**` 匹配器，匹配 0 文件直接 CI 报错 |
| **漂移与 Token 预算** | 无管控 | 无管控 | `ruleweld check` 拦截目标漂移（`RW001`）、超预算（`RW004`/`RW005`）与重复条款（`RW006`） |
| **提示词注入与隐形字符防线** | 盲区 | 盲区 | 识别零宽/BiDi/Tag 字符与越权指令（`RW007`），支持 **SARIF 2.1.0** |
| **存量仓库迁移** | 手工搬运 | 需改脚本 | `ruleweld import` 一条命令导入现有 `CLAUDE.md` / `AGENTS.md` / `.cursor/rules/*.mdc` |

---

## 快速开始

### 1. 安装

```bash
# Homebrew (macOS / Linux，无需安装 Go 环境)
brew install zhaizhoux/tap/ruleweld

# 或使用 Go 直接安装（预编译全平台二进制见 GitHub Releases）
go install github.com/zhaizhoux/ruleweld/cmd/ruleweld@latest
```

或源码编译：

```bash
git clone https://github.com/zhaizhoux/ruleweld.git
cd ruleweld
go build -o ruleweld ./cmd/ruleweld
```

### 2. 一行命令体验 100% 离线 4 阶段全生态演示

无需 API Key 或外部配置，`ruleweld demo` 会在临时目录创建 Go + TypeScript 示例仓库，将 3 份规范规则编译为 5 大生态共 11 个目标文件，统计 Token 预算，随后故意制造漂移、死 Glob、重复条款与提示词注入，展示 CI 门禁与 SARIF 2.1.0 导出：

```bash
ruleweld demo
```

### 3. 三条命令接入现有仓库

```bash
# 1. 自动导入现有的 CLAUDE.md / AGENTS.md / .cursor/rules/*.mdc
ruleweld import

# 2. 一次编译输出 5 大 AI 编码助手目标文件
ruleweld compile

# 3. CI 校验防漂移、死 Glob、Token 预算与提示词安全
ruleweld check
```

---

## 架构设计

```mermaid
flowchart LR
  Src["规范规则源 (.agents/rules/*.md)"]
  Parse["Frontmatter 与 Token 解析器"]
  Comp["5 生态确定性编译器"]
  Lint["7 项 CI 门禁 (漂移 / 死 Glob / 预算 / 提示词安全)"]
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

---

## 测试与验证

```bash
go vet ./...
go test -count=1 -race -cover ./...
./scripts/smoke.sh
```

---

## 相关零依赖 AI Agent 工程工具矩阵

同属纯 Go 标准库零依赖的 AI 编程助手工程化工具套件：

| 工具 | 解决的核心痛点 | 亮点能力 |
| :--- | :--- | :--- |
| **[`mcpcast`](https://github.com/zhaizhoux/mcpcast)** | 一次编写 MCP 配置 -> 确定性编译同步至 **Claude Code / Cursor / VS Code / Windsurf / Codex TOML** + 7 项安全审计 | [在线交互 Playground](https://zhaizhoux.github.io/mcpcast/) |
| **[`ruleweld`](https://github.com/zhaizhoux/ruleweld)** | 一次编写编码规则 -> 编译至 `CLAUDE.md`、`.cursor/rules/*.mdc`、`AGENTS.md`、Copilot 与 Windsurf + 死 Glob / Token 预算 / 提示词注入门禁 | SARIF 2.1.0 / CI 门禁 |
| **[`mojiguard`](https://github.com/zhaizhoux/mojiguard)** | 拦截大模型工具调用中的 `\uXXXX` 转义泄漏、单半字节中日韩字符漂移、乱码与 BiDi 隐藏字符 | Claude Code `PreToolUse` Hook |
| **[`repoknit`](https://github.com/zhaizhoux/repoknit)** | 基于 `--budget` Token 预算与 BM25 + `git diff` 相关性排序的代码库打包器（5 语言符号骨架 + 自动密钥脱敏） | XML / Markdown / JSON |
| **[`toolleash`](https://github.com/zhaizhoux/toolleash)** | 亚 3ms AI Agent 工具调用前防火墙、工作区路径沙箱与 SHA-256 防篡改审计日志 | PreToolUse 安全防火墙 |
| **[`judgeknit`](https://github.com/zhaizhoux/judgeknit)** | LLM-as-a-Judge 评测偏差与校准审计工具（位置翻转、长度偏好与连续二次加权 Kappa） | JSON / Markdown 报告 |

## 开源协议

基于 [MIT License](LICENSE) 开源。
