# 윈도우 앱

맥 앱을 윈도우에서도 켤 수 있게 나눠 둔 첫 뼈대예요. 윈도우 11에서 셸과 Claude Code가 도는 것까지 확인했어요. 나머지는 아래 목록에서 하나씩 확인해요.

이 문서는 윈도우 컴퓨터에서 무엇부터 해 볼지 적어 둔 거예요.

## 준비

- 윈도우 10(1809) 이후나 윈도우 11
- [Go](https://go.dev/dl/) 1.27.5 이후와 [Git](https://git-scm.com/)
- WebView2 런타임. 윈도우 11에는 들어 있어요

C 컴파일러는 없어도 돼요.

```powershell
git clone -b feat/windows-app https://github.com/dbrlwns/test1.git exGo
```

## 1. 가짜 터미널부터 확인하기

가장 걱정되는 곳이에요. 앱을 켜기 전에 이 테스트부터 돌리세요. PowerShell을 띄워 명령을 하나 실행하고, 크기를 바꾸고, 닫아 봐요.

```powershell
go test -v -run "TestTerminal|TestHangup" ./internal/pane
```

여기서 실패하면 앱도 되지 않아요. `internal/pane/terminal_windows.go`를 먼저 고치세요.

`go test ./...`는 아직 쓸 수 없어요. `internal/server`와 `internal/claude`의 테스트는 `/bin/sh`와 zsh를 쓰고, `internal/history`의 테스트는 C 컴파일러가 필요해요.

## 2. 앱 만들고 켜기

```powershell
powershell -ExecutionPolicy Bypass -File desktop\build.ps1
```

```powershell
.\desktop\build\exGo.exe
```

서명이 없어서 "Windows의 PC 보호" 창이 뜰 수 있어요.

맥에서도 만들 수 있어요. 윈도우로 `exGo.exe` 파일만 옮기면 돼요.

```bash
GOOS=windows GOARCH=amd64 go build -tags production -trimpath -ldflags "-s -w -H windowsgui" -o desktop/build/exGo.exe ./desktop
```

## 3. 확인할 것

- [ ] 창이 뜨고 PowerShell 프롬프트가 보인다
- [ ] 명령을 실행하면 출력이 나오고, `exit`를 입력하면 칸이 닫힌다
- [ ] 창 크기를 바꾸거나 구분선을 끌어도 글자가 겹치거나 사라지지 않는다
- [ ] 단축키 안내(Ctrl+Shift+/)에 적힌 단축키가 모두 된다
- [ ] `ping -t localhost`를 켜고 Ctrl+C를 누르면 멈춘다
- [ ] 한글을 치면 낱자로 흩어지지 않고, 빨리 쳐도 빠지거나 두 번 들어가지 않는다
- [ ] 글자를 끌면 복사되고, Ctrl+V와 Ctrl+Shift+V로 붙여 넣을 수 있다
- [ ] 창을 닫았다 다시 켜면 하던 셸이 그대로 있다
- [ ] 탭을 둘 열고 컴퓨터를 다시 시작한 다음 앱을 켜면 탭이 돌아온다. 윈도우가 셸을 서버보다 먼저 끝내면, 서버가 사용자가 다 닫은 줄 알고 `layout.json`을 지울 수 있다
- [ ] 윈도우 사용자 이름이 한글이어도 켜진다. 접속 통로(`server.sock`)의 경로에 이름이 들어간다
- [ ] 화면 배율이 125%나 150%여도 글자가 흐리지 않다

창이 아예 뜨지 않으면 이유도 보이지 않아요. 콘솔이 딸린 것을 만들어 켜면 오류가 나와요.

```powershell
go build -tags production -o desktop\build\exGo-debug.exe .\desktop
```

```powershell
.\desktop\build\exGo-debug.exe
```

그 밖에 안 되는 것이 있으면 `%LocalAppData%\exgo\server.log`를 보세요. 창을 닫아도 서버는 옛 코드로 계속 돌아요. 고친 뒤에는 칸을 모두 `exit`로 닫고 다시 켜세요. 그래도 남아 있으면 작업 관리자에서 `exGo.exe`를 끝내세요.

## 아직 안 되는 것

- **명령과 Claude 대화 기록.** 맥에서는 zsh가 명령의 시작과 끝을 알려 줘요(`hooks.zsh`). PowerShell용은 따로 만들어야 해요. 기록을 켜려면 SQLite 때문에 C 컴파일러도 필요해져요. 그래서 기록 찾기, 시크릿 모드, 대화 이어 가기도 안 돼요. 탭의 Claude 표시는 돼요(`hooks.ps1`).
- **명령 프롬프트(cmd)의 Claude 표시.** 앱은 PowerShell을 띄워요. 그 안에서 `cmd`를 켜고 `claude`를 실행하면 표시가 나오지 않아요. PowerShell 설정 파일에 `claude`라는 함수나 별명을 직접 만들어 뒀을 때도 그 함수를 그대로 써서 나오지 않아요.
- **실행 중인 명령이 있는 칸을 닫을 때 묻기.** 명령이 도는 중인지 기록으로 알아내서, 지금은 묻지 않고 닫아요.
- **`cd`로 옮긴 폴더 따라가기.** 새 칸은 셸이 처음 시작한 폴더에서 열려요. PowerShell용 훅이 생기면 폴더도 함께 알 수 있어요.
- **터미널 판.** 윈도우에는 앱만 있어요.
- **최대화 단추에 마우스를 올리면 나오는 창 배치 메뉴(윈도우 11).** 단추를 직접 그려서 나오지 않아요. Win+Z를 누르거나 창을 화면 맨 위로 끌면 돼요.
- **아이콘과 설치 파일.**

## 맥과 다른 곳

| 하는 일 | 맥 | 윈도우 |
|---|---|---|
| 셸과 가짜 터미널 | `pane/terminal_darwin.go` (PTY) | `pane/terminal_windows.go` (ConPTY) |
| 서버를 창에서 떼어 내기 | `client/detach_darwin.go` | `client/detach_windows.go` |
| 서버를 하나만 돌리기 | `server/lock_darwin.go` | `server/lock_windows.go` |
| 단축키 | `desktop/main.go`의 `menu` | `desktop/frontend/keys.js` |
| 창 단추 | 맥이 그려요 | `desktop/frontend/frame.js` |
| 한글 입력 | `desktop/frontend/hangul.js` | xterm.js가 그대로 처리해요 |
| 앱 만들기 | `desktop/build.sh` | `desktop/build.ps1` |
| 기록 폴더 | `~/Library/Application Support/exgo` | `%LocalAppData%\exgo` |

이름이 `_darwin.go`로 끝나면 맥에서만, `_windows.go`로 끝나면 윈도우에서만 빌드돼요. Go가 파일 이름을 보고 골라요.

크기를 바꿀 때 줄이 겹치면 xterm.js의 `windowsPty` 설정부터 찾아보세요. 윈도우의 가짜 터미널은 크기가 바뀌면 화면을 스스로 다시 그려요.
