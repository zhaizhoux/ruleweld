---
id: go-backend
description: "Go backend error handling & concurrency rules"
always_apply: false
priority: 20
globs:
  - "**/*.go"
  - "go.mod"
---

- Wrap errors with `fmt.Errorf("...: %w", err)` and preserve context.
- Run `go test -count=1 -race ./...` whenever modifying goroutines or shared state.
