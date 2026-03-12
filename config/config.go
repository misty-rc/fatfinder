package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Settings はユーザー設定を保持する。
type Settings struct {
	Theme string `json:"theme"`
}

// dir は設定ディレクトリのパスを返す。
func dir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		home = os.TempDir()
	}
	return filepath.Join(home, ".config", "fatfinder")
}

func settingsPath() string {
	return filepath.Join(dir(), "setting.json")
}

// Load は設定ファイルを読み込む。存在しない場合はデフォルト値を返す。
func Load() (*Settings, error) {
	data, err := os.ReadFile(settingsPath())
	if err != nil {
		return defaultSettings(), nil
	}
	var s Settings
	if err := json.Unmarshal(data, &s); err != nil {
		return defaultSettings(), nil
	}
	if s.Theme == "" {
		s.Theme = "dark"
	}
	return &s, nil
}

// Save は設定ファイルに書き込む。
func Save(s *Settings) error {
	if err := os.MkdirAll(dir(), 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(settingsPath(), data, 0644)
}

func defaultSettings() *Settings {
	return &Settings{Theme: "dark"}
}
