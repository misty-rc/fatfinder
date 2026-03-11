package scanner

import (
	"context"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"golang.org/x/sys/windows"
)

// DriveInfo はドライブパスとボリューム名を保持する。
type DriveInfo struct {
	Path  string `json:"path"`
	Label string `json:"label"`
}

// Node はツリーマップ用ノード。ECharts の "value" フィールドにサイズを格納する。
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

// GetDriveInfos はドライブ一覧をボリューム名付きで返す。
func GetDriveInfos() []DriveInfo {
	var infos []DriveInfo
	for _, letter := range "ABCDEFGHIJKLMNOPQRSTUVWXYZ" {
		path := string(letter) + ":\\"
		if _, err := os.Stat(path); err == nil {
			infos = append(infos, DriveInfo{
				Path:  path,
				Label: volumeLabel(path),
			})
		}
	}
	return infos
}

// volumeLabel は Windows の GetVolumeInformation でボリューム名を取得する。
// 取得できない場合は空文字を返す。
func volumeLabel(path string) string {
	pathPtr, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return ""
	}
	var buf [256]uint16
	err = windows.GetVolumeInformation(pathPtr, &buf[0], uint32(len(buf)), nil, nil, nil, nil, 0)
	if err != nil {
		return ""
	}
	return windows.UTF16ToString(buf[:])
}

// Scanner は並列スキャンを管理する。
type Scanner struct {
	sem        chan struct{} // ReadDir の同時実行数を制限するセマフォ
	onProgress ProgressFunc
	onSkip     SkipFunc

	// 進捗イベントを一定間隔に絞るためのフィールド
	progressMu   sync.Mutex
	lastProgress time.Time
}

// New は workers 個の並列 ReadDir を許可するスキャナを返す。
func New(workers int, onProgress ProgressFunc, onSkip SkipFunc) *Scanner {
	return &Scanner{
		sem:        make(chan struct{}, workers),
		onProgress: onProgress,
		onSkip:     onSkip,
	}
}

// Scan は root 以下を並列スキャンしてサイズツリーを返す。
func (s *Scanner) Scan(ctx context.Context, root string) (*Node, error) {
	return s.scanDir(ctx, root)
}

func (s *Scanner) emitProgress(path string) {
	if s.onProgress == nil {
		return
	}
	s.progressMu.Lock()
	if time.Since(s.lastProgress) >= 100*time.Millisecond {
		s.lastProgress = time.Now()
		s.progressMu.Unlock()
		s.onProgress(path)
	} else {
		s.progressMu.Unlock()
	}
}

func (s *Scanner) scanDir(ctx context.Context, path string) (*Node, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	s.emitProgress(path)

	name := filepath.Base(path)
	if len(name) <= 1 { // ドライブルート ("C:\") など
		name = path
	}

	node := &Node{Name: name, Path: path}

	// セマフォを取得して ReadDir を実行
	select {
	case s.sem <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	entries, err := os.ReadDir(path)
	<-s.sem

	if err != nil {
		if s.onSkip != nil {
			s.onSkip(path)
		}
		return node, nil
	}

	var (
		mu             sync.Mutex
		wg             sync.WaitGroup
		children       []*Node
		directFileSize int64
	)

	for _, entry := range entries {
		if !entry.IsDir() {
			info, err := entry.Info()
			if err == nil {
				directFileSize += info.Size()
			}
			continue
		}

		childPath := filepath.Join(path, entry.Name())
		wg.Add(1)
		go func(cp string) {
			defer wg.Done()
			child, err := s.scanDir(ctx, cp)
			if err == context.Canceled {
				return
			}
			if child != nil && child.Size > 0 {
				mu.Lock()
				children = append(children, child)
				mu.Unlock()
			}
		}(childPath)
	}

	wg.Wait()

	// ディレクトリ直下のファイルを疑似ノードとして追加（1MB 以上の場合）
	const minFileSize = 1024 * 1024
	if directFileSize >= minFileSize {
		children = append(children, &Node{
			Name: "(ファイル)",
			Path: path,
			Size: directFileSize,
		})
	}

	node.Size = directFileSize
	for _, c := range children {
		node.Size += c.Size
	}

	sort.Slice(children, func(i, j int) bool {
		return children[i].Size > children[j].Size
	})
	node.Children = children

	return node, nil
}
