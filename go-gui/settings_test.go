package main

import (
	"os"
	"path/filepath"
	"testing"
)

// The divider offsets must round-trip through gui.json, and an old gui.json
// that predates the split fields must load with zero offsets (so the layout
// defaults stand) without error.

func TestSettingsSplitRoundTrip(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	s := Settings{
		Port:      "/dev/ttyUSB0",
		Mode:      "External (CXR)",
		Filter:    "ERR",
		Geometry:  "1000x660",
		TopSplit:  0.15,
		MainSplit: 0.9,
		HSplit:    0.6,
	}
	s.save()

	got := loadSettings()
	if got.TopSplit != s.TopSplit || got.MainSplit != s.MainSplit || got.HSplit != s.HSplit {
		t.Fatalf("split offsets not round-tripped: got top=%v main=%v h=%v",
			got.TopSplit, got.MainSplit, got.HSplit)
	}
	if got.Port != s.Port || got.Mode != s.Mode || got.Filter != s.Filter || got.Geometry != s.Geometry {
		t.Fatalf("other fields not round-tripped: got %+v", got)
	}
}

func TestSettingsLegacyFileHasNoSplits(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)

	cfgDir := filepath.Join(dir, ".config", "ps3syscon")
	if err := os.MkdirAll(cfgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	old := `{"port":"/dev/ttyUSB0","mode":"External (CXR)","filter":"","geometry":"1000x660"}`
	if err := os.WriteFile(filepath.Join(cfgDir, "gui.json"), []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}

	got := loadSettings()
	if got.TopSplit != 0 || got.MainSplit != 0 || got.HSplit != 0 {
		t.Fatalf("expected zero split offsets for legacy file, got top=%v main=%v h=%v",
			got.TopSplit, got.MainSplit, got.HSplit)
	}
	if got.Port != "/dev/ttyUSB0" {
		t.Fatalf("port not loaded from legacy file: %+v", got)
	}
}
