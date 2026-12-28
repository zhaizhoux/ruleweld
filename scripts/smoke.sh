#!/usr/bin/env bash
set -euo pipefail

TMPDIR="$(mktemp -d)"
trap 'rm -rf "$TMPDIR"' EXIT

echo "==> Building ruleweld..."
go build -o "$TMPDIR/ruleweld" ./cmd/ruleweld

echo "==> 1. Version"
"$TMPDIR/ruleweld" version

echo "==> 2. 100% Offline 4-Stage Cross-Agent Demo"
"$TMPDIR/ruleweld" demo

echo "==> 3. Init -> Compile -> Check -> Stats"
mkdir -p "$TMPDIR/sample"
"$TMPDIR/ruleweld" init -dir "$TMPDIR/sample"
"$TMPDIR/ruleweld" compile -dir "$TMPDIR/sample"
"$TMPDIR/ruleweld" check -dir "$TMPDIR/sample"
"$TMPDIR/ruleweld" stats -dir "$TMPDIR/sample"

echo "ALL RULEWELD SMOKE CHECKS PASSED!"
