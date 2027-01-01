# TTYL

**English** | [한국어](README.ko.md)

A terminal for macOS and Windows that keeps your work running after you close the window.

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

## License

[MIT](LICENSE)
