# FATFINDER

ローカルドライブのフォルダサイズをツリーマップで可視化する Windows GUI アプリ。
不要ファイルや肥大化したフォルダをひと目で把握できます。

---

![Screenshot](images/screenshot.png)

---

## 概要

- **ドライブ選択** — ボリューム名付きのドロップダウンで対象ドライブを選択
- **ツリーマップ表示** — フォルダサイズを面積で視覚化（大＝赤、小＝緑）
- **並列スキャン** — ワーカープール（CPU コア数 × 2）による高速スキャン
- **ディスクキャッシュ** — 前回スキャン結果を即時表示しつつバックグラウンドで更新
- **テーマ切替** — `~/.config/fatfinder/setting.json` で 5 種類のテーマを設定可能
- **エクスプローラ連携** — フォルダをクリックしてエクスプローラで開く

### テーマ一覧

| テーマ名 | 説明 |
|---|---|
| `dark` | デフォルト。ダーク紫系 |
| `light` | ライト系 |
| `nord` | Nord カラーパレット |
| `mocha` | Catppuccin Mocha |
| `eva` | エヴァンゲリオン風（NERV ブラック＋オレンジ） |

テーマ設定例:

```json
// ~/.config/fatfinder/setting.json
{
  "theme": "eva"
}
```

---

## 技術スタック

- **Go 1.25** / **Wails v2**
- **Vue 3** + **TypeScript** + **Vite**
- **ECharts 5**（treemap）
- **golang.org/x/sys/windows**（ボリューム名取得）

---

## ビルド手順

### 前提条件

- [Go 1.21+](https://go.dev/)
- [Node.js 18+](https://nodejs.org/)
- [Wails v2](https://wails.io/) — `go install github.com/wailsapp/wails/v2/cmd/wails@latest`
- Windows 10/11（WebView2 ランタイム）

### ビルド

```bash
# 依存関係のインストール
cd frontend && npm install && cd ..

# 本番ビルド
wails build
# → build/bin/fatfinder.exe が生成されます

# 開発モード（ホットリロード）
wails dev
```

---

## 注意事項

- **Windows 専用** です。WebView2 ランタイムが必要です（Windows 11 は標準搭載）
- システムドライブ（C:\ など）のスキャンには数分かかる場合があります
- アクセス権のないフォルダはスキップされ、サイドバーに一覧表示されます
- キャッシュは `%APPDATA%\fatfinder\` に保存されます

---

## 引用・参考

Eva テーマのデザインは以下のリポジトリを参考にしました。

- **ews-concept** by [bagusindrayana](https://github.com/bagusindrayana)
  - https://github.com/bagusindrayana/ews-concept
  - エヴァンゲリオンの MAGI システムを模した UI デザインサンプル

---

## ライセンス

MIT License

Copyright (c) 2026 misty

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
