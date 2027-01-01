# TTYL

**English** | [한국어](README.ko.md)

A terminal for macOS and Windows, optimized for working with [Claude Code](https://claude.com/claude-code). Your work keeps running after you close the window.

- **Close it, come back later.** Your shells and Claude Code sessions keep running in the background.
- **Tabs and split panes.** Up to 9 tabs, with two panes each.
- **Searchable history.** Find past commands, their output, and your Claude Code conversations. Everything stays on your computer.
- **Claude Code status.** Each tab shows whether Claude is working, done, or waiting for you.

The interface is in Korean for now. On Windows, command output is not saved.

## Install

There are no prebuilt downloads yet, so you build it yourself. You need [Git](https://git-scm.com/) and [Go](https://go.dev/dl/) 1.27.5 or later.

### macOS

Requires macOS 13 or later and the Xcode Command Line Tools (`xcode-select --install`).

```bash
git clone https://github.com/dbrlwns/ttyl.git
cd ttyl
./desktop/build.sh
open desktop/build/ttyl.app
```

To keep it, drag `ttyl.app` into your Applications folder.

### Windows

Requires Windows 11, or Windows 10 (1809 or later) with the WebView2 runtime.

```powershell
git clone https://github.com/dbrlwns/ttyl.git
cd ttyl
powershell -ExecutionPolicy Bypass -File desktop\build.ps1
.\desktop\build\ttyl.exe
```

## Use

Press `⌘/` on macOS or `Ctrl+Shift+/` on Windows to see all shortcuts.

On macOS you can also run it inside your terminal with `go run .`, then press `Ctrl+B` and `?` for shortcuts.

## How it was made

TTYL is written in Go. I did only the design and the spec, and Claude Code wrote all the code. The app window uses [Wails](https://wails.io/) and [xterm.js](https://xtermjs.org/).

## License

```
MIT License

Copyright (c) 2026 dbrlwns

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
```
