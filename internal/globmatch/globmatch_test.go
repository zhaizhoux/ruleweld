package globmatch

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRecursiveGlobMatchingAndWalk(t *testing.T) {
	cases := []struct {
		pat  string
		path string
		want bool
	}{
		{"**/*.go", "main.go", true},
		{"**/*.go", "internal/api/handler.go", true},
		{"**/*.go", "internal/api/handler.ts", false},
		{"src/**/*.tsx", "src/components/Button.tsx", true},
		{"src/**/*.tsx", "src/App.tsx", true},
		{"src/**/*.tsx", "web/App.tsx", false},
		{"go.mod", "go.mod", true},
		{"src/legacy/**", "src/legacy/old.js", true},
		{"src/legacy/**", "src/new/app.js", false},
	}
	for _, tc := range cases {
		if got := Match(tc.pat, tc.path); got != tc.want {
			t.Fatalf("Match(%q, %q) = %v, want %v", tc.pat, tc.path, got, tc.want)
		}
	}

	dir := t.TempDir()
	_ = os.MkdirAll(filepath.Join(dir, "internal", "api"), 0o755)
	_ = os.MkdirAll(filepath.Join(dir, "node_modules", "pkg"), 0o755)
	_ = os.WriteFile(filepath.Join(dir, "internal", "api", "srv.go"), []byte("package api\n"), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "node_modules", "pkg", "idx.go"), []byte("package pkg\n"), 0o644)

	files, err := WalkRepoFiles(dir)
	if err != nil {
		t.Fatal(err)
	}
	if CountMatches("**/*.go", files) != 1 {
		t.Fatalf("expected 1 non-ignored .go file, got files=%v", files)
	}
}
