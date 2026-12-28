# Contributing to ruleweld

Contributions are welcome!

## Principles

- **Zero external dependencies**: keep `go.mod` strictly Go standard library only.
- **Deterministic output**: running `ruleweld compile` twice must always yield byte-for-byte identical target files.
- **High-signal CI checks**: avoid noisy false positives; keep every lint finding actionable.

## Verification

```bash
gofmt -w .
go vet ./...
go test -count=1 -race -cover ./...
./scripts/smoke.sh
```
