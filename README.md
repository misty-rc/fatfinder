# FATFINDER

[![日本語](https://img.shields.io/badge/lang-日本語-blue?style=flat-square)](README-ja.md)

A Windows GUI application that visualizes local drive folder sizes as a treemap.
Quickly identify large or unnecessary folders at a glance.

---

![Screenshot](images/screenshot.png)

---

## Features

- **Drive Selection** — Choose a target drive from a dropdown with volume labels
- **Treemap View** — Visualize folder sizes by area (large = red, small = green)
- **Parallel Scanning** — Fast scanning with a worker pool (CPU cores × 2)
- **Disk Cache** — Shows previous scan results instantly while refreshing in the background
- **Themes** — 5 themes configurable via `~/.config/fatfinder/setting.json`
- **Explorer Integration** — Click a folder to open it in Windows Explorer

### Available Themes

| Theme | Description |
|---|---|
| `dark` | Default. Dark purple |
| `light` | Light |
| `nord` | Nord color palette |
| `mocha` | Catppuccin Mocha |
| `eva` | Evangelion-style (NERV black + orange) |

Theme configuration example:

```json
// ~/.config/fatfinder/setting.json
{
  "theme": "eva"
}
```

---

## Tech Stack

- **Go 1.25** / **Wails v2**
- **Vue 3** + **TypeScript** + **Vite**
- **ECharts 5** (treemap)
- **golang.org/x/sys/windows** (volume label retrieval)

---

## Build

### Prerequisites

- [Go 1.21+](https://go.dev/)
- [Node.js 18+](https://nodejs.org/)
- [Wails v2](https://wails.io/) — `go install github.com/wailsapp/wails/v2/cmd/wails@latest`
- Windows 10/11 (WebView2 runtime)

### Steps

```bash
# Install frontend dependencies
cd frontend && npm install && cd ..

# Production build
wails build
# → Outputs build/bin/fatfinder.exe

# Development mode (hot reload)
wails dev
```

---

## Notes

- **Windows only.** Requires the WebView2 runtime (included by default on Windows 11)
- Scanning a system drive (e.g. C:\\) may take a few minutes
- Folders that cannot be accessed are skipped and listed in the sidebar
- Cache is stored in `%APPDATA%\fatfinder\`

---

## Credits

The Eva theme design was inspired by:

- **ews-concept** by [bagusindrayana](https://github.com/bagusindrayana)
  - https://github.com/bagusindrayana/ews-concept
  - A UI design sample modeled after the MAGI system from Neon Genesis Evangelion

---

## License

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
