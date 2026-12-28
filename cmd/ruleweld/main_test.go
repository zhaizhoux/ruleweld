package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestEndToEndBinaryDemoInitCompileCheckAndImport(t *testing.T) {
	tmp := t.TempDir()
	bin := filepath.Join(tmp, "ruleweld")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build ruleweld: %v\n%s", err, string(out))
	}

	// 1. Offline 4-stage demo
	demoOut, err := exec.Command(bin, "demo").CombinedOutput()
	if err != nil {
		t.Fatalf("demo failed: %v\n%s", err, string(demoOut))
	}
	for _, want := range []string{
		"CLAUDE.md",
		".cursor/rules/go-backend.mdc",
		"AGENTS.md",
		".github/copilot-instructions.md",
		".windsurfrules",
		"RULEWELD CHECK: PASS",
		"RW001",
		"RW002",
		"RW007",
		"SARIF 2.1.0",
	} {
		if !strings.Contains(string(demoOut), want) {
			t.Fatalf("demo output missing %q:\n%s", want, string(demoOut))
		}
	}

	// 2. Init -> Compile -> Check (PASS) -> Drift (FAIL exit 1)
	repo := filepath.Join(tmp, "repo")
	_ = os.MkdirAll(repo, 0o755)
	if out, err := exec.Command(bin, "init", "-dir", repo).CombinedOutput(); err != nil {
		t.Fatalf("init failed: %v\n%s", err, string(out))
	}
	if out, err := exec.Command(bin, "compile", "-dir", repo).CombinedOutput(); err != nil {
		t.Fatalf("compile failed: %v\n%s", err, string(out))
	}
	if out, err := exec.Command(bin, "check", "-dir", repo).CombinedOutput(); err != nil {
		t.Fatalf("check expected PASS: %v\n%s", err, string(out))
	}

	// Introduce drift on CLAUDE.md and confirm non-zero CI exit + SARIF format
	_ = os.WriteFile(filepath.Join(repo, "CLAUDE.md"), []byte("drifted\n"), 0o644)
	driftOut, err := exec.Command(bin, "check", "-dir", repo, "-format", "sarif").CombinedOutput()
	if err == nil {
		t.Fatalf("expected non-zero exit on drifted CLAUDE.md, got 0:\n%s", string(driftOut))
	}
	if !strings.Contains(string(driftOut), `"ruleId": "RW001"`) {
		t.Fatalf("expected SARIF RW001, got:\n%s", string(driftOut))
	}

	// 3. Import from existing CLAUDE.md + Cursor .mdc
	legacy := filepath.Join(tmp, "legacy")
	_ = os.MkdirAll(filepath.Join(legacy, ".cursor", "rules"), 0o755)
	_ = os.WriteFile(filepath.Join(legacy, "CLAUDE.md"), []byte("- Always write regression tests.\n"), 0o644)
	_ = os.WriteFile(filepath.Join(legacy, ".cursor", "rules", "api.mdc"),
		[]byte("---\ndescription: API rules\nglobs: **/*.go\nalwaysApply: false\n---\n- Validate request payloads.\n"), 0o644)
	impOut, err := exec.Command(bin, "import", "-dir", legacy).CombinedOutput()
	if err != nil {
		t.Fatalf("import failed: %v\n%s", err, string(impOut))
	}
	if !strings.Contains(string(impOut), "Imported 2 rule file(s)") {
		t.Fatalf("unexpected import output:\n%s", string(impOut))
	}
}
