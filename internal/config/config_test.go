package config

import (
	"path/filepath"
	"testing"
)

func TestLoadSaveDefaultsAndValidation(t *testing.T) {
	dir := t.TempDir()
	// Absent ruleweld.json falls back cleanly to defaults.
	def, err := LoadFromDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if def.RulesDir != ".agents/rules" || len(def.Targets) != 5 || !def.DeadGlobIsError() || !def.DriftIsError() {
		t.Fatalf("unexpected defaults: %+v", def)
	}

	// Round-trip save & load
	custom := &Config{Targets: []string{"Claude", "cursor", "claude"}, MaxAlwaysTokens: 2500}
	if err := Save(filepath.Join(dir, "ruleweld.json"), custom); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadFromDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Targets) != 2 || loaded.MaxAlwaysTokens != 2500 {
		t.Fatalf("unexpected loaded config: %+v", loaded)
	}

	// Reject unknown target
	bad := &Config{Targets: []string{"unknown-ide"}}
	if err := bad.Validate(); err == nil {
		t.Fatal("expected error for unknown target")
	}
}
