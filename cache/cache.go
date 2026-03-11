package cache

import (
	"encoding/json"
	"fatfinder/scanner"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Entry はキャッシュファイルの構造体。
type Entry struct {
	Path      string        `json:"path"`
	ScannedAt time.Time     `json:"scanned_at"`
	Tree      *scanner.Node `json:"tree"`
}

// dir はキャッシュ保存ディレクトリを返す。
func dir() string {
	appData := os.Getenv("APPDATA")
	if appData == "" {
		appData = os.TempDir()
	}
	return filepath.Join(appData, "fatfinder")
}

// pathToKey はスキャンパスをファイル名用のキーに変換する。
// 例: "C:\" → "C_", "C:\Users" → "C_Users"
func pathToKey(scanPath string) string {
	key := strings.NewReplacer(":", "", "\\", "_", "/", "_").Replace(scanPath)
	key = strings.Trim(key, "_")
	if key == "" {
		key = "root"
	}
	return key
}

// Save はスキャン結果をキャッシュファイルに保存する。
func Save(path string, tree *scanner.Node) error {
	if err := os.MkdirAll(dir(), 0755); err != nil {
		return err
	}

	entry := Entry{
		Path:      path,
		ScannedAt: time.Now(),
		Tree:      tree,
	}

	data, err := json.Marshal(entry)
	if err != nil {
		return err
	}

	cacheFile := filepath.Join(dir(), pathToKey(path)+".json")
	return os.WriteFile(cacheFile, data, 0644)
}

// Load はキャッシュファイルを読み込む。存在しない場合は error を返す。
func Load(path string) (*Entry, error) {
	cacheFile := filepath.Join(dir(), pathToKey(path)+".json")

	data, err := os.ReadFile(cacheFile)
	if err != nil {
		return nil, err
	}

	var entry Entry
	if err := json.Unmarshal(data, &entry); err != nil {
		return nil, err
	}

	return &entry, nil
}
