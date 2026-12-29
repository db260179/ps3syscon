package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Settings are persisted between runs, like the Python GUI.
type Settings struct {
	Port      string  `json:"port"`
	Mode      string  `json:"mode"`
	Filter    string  `json:"filter"`
	Geometry  string  `json:"geometry"`
	TopSplit  float64 `json:"top_split"`
	MainSplit float64 `json:"main_split"`
	HSplit    float64 `json:"h_split"`
	Theme     string  `json:"theme"`
}

func configDir() string {
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		home, herr := os.UserHomeDir()
		if herr != nil || home == "" {
			return ""
		}
		dir = home
	}
	return filepath.Join(dir, ".config", "ps3syscon")
}

func loadSettings() Settings {
	var s Settings
	data, err := os.ReadFile(filepath.Join(configDir(), "gui.json"))
	if err != nil {
		return s
	}
	_ = json.Unmarshal(data, &s)
	return s
}

func (s Settings) save() {
	dir := configDir()
	if dir == "" {
		return
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}
	data, err := json.Marshal(s)
	if err != nil {
		return
	}
	_ = os.WriteFile(filepath.Join(dir, "gui.json"), data, 0o644)
}
