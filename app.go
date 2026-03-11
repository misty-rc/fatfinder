package main

import (
	"context"
	"fatfinder/scanner"
	"os/exec"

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

// StartScan は指定パスのスキャンを別ゴルーチンで開始する。
// 進捗は scan:progress イベント、完了は scan:complete イベントで通知する。
func (a *App) StartScan(path string) {
	if a.cancelScan != nil {
		a.cancelScan()
	}

	ctx, cancel := context.WithCancel(a.ctx)
	a.cancelScan = cancel

	go func() {
		var skipped []string

		node, err := scanner.Scan(
			ctx,
			path,
			func(p string) {
				wailsruntime.EventsEmit(a.ctx, "scan:progress", p)
			},
			func(p string) {
				skipped = append(skipped, p)
			},
		)

		if err == context.Canceled {
			wailsruntime.EventsEmit(a.ctx, "scan:cancelled", nil)
			return
		}
		if err != nil {
			wailsruntime.EventsEmit(a.ctx, "scan:error", err.Error())
			return
		}

		wailsruntime.EventsEmit(a.ctx, "scan:complete", map[string]interface{}{
			"tree":    node,
			"skipped": skipped,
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
