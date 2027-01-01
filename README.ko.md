# TTYL

[English](README.md) | **한국어**

[Claude Code](https://claude.com/claude-code)를 쓰는 환경에 최적화한 맥과 윈도우용 터미널이에요. 창을 닫아도 작업이 계속돼요.

- **닫았다가 다시 열어도 그대로예요.** 셸과 Claude Code가 뒤에서 계속 돌아요.
- **탭과 칸을 나눠 써요.** 탭은 9개까지, 탭마다 칸은 2개까지 열 수 있어요.
- **지난 기록을 찾아요.** 실행한 명령과 출력, Claude Code와 나눈 대화를 찾을 수 있어요. 기록은 내 컴퓨터에만 있어요.
- **Claude Code의 상태를 보여 줘요.** 탭마다 Claude가 일하는 중인지, 끝났는지, 대답을 기다리는지 나와요.

윈도우에서는 명령의 출력을 저장하지 않아요.

## 설치

아직 내려받을 수 있는 파일이 없어서 직접 빌드해야 해요. [Git](https://git-scm.com/)과 [Go](https://go.dev/dl/) 1.27.5 이상이 필요해요.

### 맥

macOS 13 이상과 Xcode 명령줄 도구(`xcode-select --install`)가 필요해요.

```bash
git clone https://github.com/dbrlwns/ttyl.git
cd ttyl
./desktop/build.sh
open desktop/build/ttyl.app
```

계속 쓰려면 `ttyl.app`을 응용 프로그램 폴더로 끌어다 놓으세요.

### 윈도우

윈도우 11이나, WebView2 런타임이 있는 윈도우 10(1809 이상)이 필요해요.

```powershell
git clone https://github.com/dbrlwns/ttyl.git
cd ttyl
powershell -ExecutionPolicy Bypass -File desktop\build.ps1
.\desktop\build\ttyl.exe
```

## 사용법

맥에서는 `⌘/`, 윈도우에서는 `Ctrl+Shift+/`를 누르면 모든 단축키가 나와요.

맥에서는 쓰던 터미널 안에서 `go run .`으로도 켤 수 있어요. 이때는 `Ctrl+B`를 누른 뒤 `?`를 누르면 단축키가 나와요.

코드의 구조와 자세한 설명은 [guide.md](guide.md)에 있어요.

## 만든 방법

TTYL은 Go로 만들었어요. 저는 설계와 명세만 하고, 코드는 모두 Claude Code가 썼어요. 앱의 창에는 [Wails](https://wails.io/)와 [xterm.js](https://xtermjs.org/)를 써요.

## 라이선스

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
