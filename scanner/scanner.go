package scanner

import (
	"context"
	"os"
	"path/filepath"
	"sort"
)

// Node はツリーマップ用のノード。ECharts の "value" フィールドにサイズを格納する。
type Node struct {
	Name     string  `json:"name"`
	Path     string  `json:"path"`
	Size     int64   `json:"value"`
	Children []*Node `json:"children,omitempty"`
}

type ProgressFunc func(path string)
type SkipFunc func(path string)

// GetDrives はシステム上のローカルドライブ一覧を返す。
func GetDrives() []string {
	var drives []string
	for _, letter := range "ABCDEFGHIJKLMNOPQRSTUVWXYZ" {
		path := string(letter) + ":\\"
		if _, err := os.Stat(path); err == nil {
			drives = append(drives, path)
		}
	}
	return drives
}

// Scan は root 以下を再帰スキャンしてサイズツリーを返す。
func Scan(ctx context.Context, root string, onProgress ProgressFunc, onSkip SkipFunc) (*Node, error) {
	return scanDir(ctx, root, onProgress, onSkip)
}

func scanDir(ctx context.Context, path string, onProgress ProgressFunc, onSkip SkipFunc) (*Node, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	if onProgress != nil {
		onProgress(path)
	}

	name := filepath.Base(path)
	if len(name) <= 1 { // ドライブルート ("C:\") など
		name = path
	}

	node := &Node{Name: name, Path: path}

	entries, err := os.ReadDir(path)
	if err != nil {
		if onSkip != nil {
			onSkip(path)
		}
		return node, nil
	}

	var directFileSize int64

	for _, entry := range entries {
		select {
		case <-ctx.Done():
			return node, ctx.Err()
		default:
		}

		childPath := filepath.Join(path, entry.Name())

		if entry.IsDir() {
			child, err := scanDir(ctx, childPath, onProgress, onSkip)
			if err == context.Canceled {
				return node, err
			}
			if child != nil && child.Size > 0 {
				node.Children = append(node.Children, child)
				node.Size += child.Size
			}
		} else {
			info, err := entry.Info()
			if err == nil {
				directFileSize += info.Size()
			}
		}
	}

	// ディレクトリ直下のファイルを疑似ノードとして追加（1MB 以上の場合）
	const minFileSize = 1024 * 1024
	if directFileSize >= minFileSize {
		node.Children = append(node.Children, &Node{
			Name: "(ファイル)",
			Path: path,
			Size: directFileSize,
		})
	}
	node.Size += directFileSize

	sort.Slice(node.Children, func(i, j int) bool {
		return node.Children[i].Size > node.Children[j].Size
	})

	return node, nil
}
