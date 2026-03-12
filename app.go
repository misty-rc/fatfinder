package main

import (
	"context"
	"fatfinder/cache"
	"fatfinder/config"
	"fatfinder/scanner"
	"os/exec"
	"runtime"
	"sync"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx        context.Context
	cancelScan context.CancelFunc
}

func NewApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// GetDrives はローカルドライブ一覧を返す。
func (a *App) GetDrives() []string {
	return scanner.GetDrives()
}

// GetDriveInfos はドライブ一覧をボリューム名付きで返す。
func (a *App) GetDriveInfos() []scanner.DriveInfo {
	return scanner.GetDriveInfos()
}

// StartScan はキャッシュがあれば即座に返し、バックグラウンドで再スキャンする。
// キャッシュなし: scan:progress → scan:complete
// キャッシュあり: scan:cached → (バックグラウンド) → scan:complete
func (a *App) StartScan(path string) {
	if a.cancelScan != nil {
		a.cancelScan()
	}

	ctx, cancel := context.WithCancel(a.ctx)
	a.cancelScan = cancel

	// キャッシュがあれば即座にフロントへ送る
	if entry, err := cache.Load(path); err == nil {
		wailsruntime.EventsEmit(a.ctx, "scan:cached", map[string]interface{}{
			"tree":      entry.Tree,
			"scannedAt": entry.ScannedAt.Format("2006-01-02 15:04:05"),
		})
	}

	// バックグラウンドでフルスキャン
	go func() {
		workers := runtime.NumCPU() * 2
		if workers < 8 {
			workers = 8
		}
		if workers > 32 {
			workers = 32
		}

		var (
			skipped   []string
			skippedMu sync.Mutex
		)

		s := scanner.New(
			workers,
			func(p string) {
				wailsruntime.EventsEmit(a.ctx, "scan:progress", p)
			},
			func(p string) {
				skippedMu.Lock()
				skipped = append(skipped, p)
				skippedMu.Unlock()
			},
		)

		node, err := s.Scan(ctx, path)

		if err == context.Canceled {
			wailsruntime.EventsEmit(a.ctx, "scan:cancelled", nil)
			return
		}
		if err != nil {
			wailsruntime.EventsEmit(a.ctx, "scan:error", err.Error())
			return
		}

		// キャッシュ保存（失敗しても続行）
		_ = cache.Save(path, node)

		skippedMu.Lock()
		finalSkipped := skipped
		skippedMu.Unlock()

		wailsruntime.EventsEmit(a.ctx, "scan:complete", map[string]interface{}{
			"tree":    node,
			"skipped": finalSkipped,
		})
	}()
}

// CancelScan は進行中のスキャンをキャンセルする。
func (a *App) CancelScan() {
	if a.cancelScan != nil {
		a.cancelScan()
	}
}

// OpenInExplorer は指定パスをエクスプローラで開く。
func (a *App) OpenInExplorer(path string) {
	exec.Command("explorer.exe", path).Start() //nolint:errcheck
}

// GetSettings はユーザー設定を返す。
func (a *App) GetSettings() config.Settings {
	s, _ := config.Load()
	return *s
}

// SaveSettings はユーザー設定を保存する。
func (a *App) SaveSettings(s config.Settings) error {
	return config.Save(&s)
}
