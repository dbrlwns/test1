# 윈도우 앱

맥 앱을 윈도우에서도 켤 수 있게 나눠 둔 첫 뼈대예요. 윈도우 11에서 셸과 Claude Code가 도는 것까지 확인했어요. 나머지는 아래 목록에서 하나씩 확인해요.

이 문서는 윈도우 컴퓨터에서 무엇부터 해 볼지 적어 둔 거예요.

## 준비

- 윈도우 10(1809) 이후나 윈도우 11
- [Go](https://go.dev/dl/) 1.27.5 이후와 [Git](https://git-scm.com/)
- WebView2 런타임. 윈도우 11에는 들어 있어요

C 컴파일러는 없어도 돼요.

```powershell
git clone https://github.com/dbrlwns/ttyl.git
```

## 1. 가짜 터미널부터 확인하기

가장 걱정되는 곳이에요. 앱을 켜기 전에 이 테스트부터 돌리세요. PowerShell을 띄워 명령을 하나 실행하고, 크기를 바꾸고, 닫아 봐요.

```powershell
go test -v -run "TestTerminal|TestHangup" ./internal/pane
```

여기서 실패하면 앱도 되지 않아요. `internal/pane/terminal_windows.go`를 먼저 고치세요.

`go test ./...`는 아직 쓸 수 없어요. `internal/server`와 `internal/claude`의 테스트는 대부분 `/bin/sh`와 zsh를 써요.

GitHub에 올리면 윈도우에서 돌 수 있는 테스트와 빌드를 자동으로 돌려요(`.github/workflows/check.yml`). 결과는 저장소의 Actions 탭에서 봐요. 화면과 마우스, 한글 입력은 확인하지 않으니 아래 목록은 직접 봐야 해요.

## 2. 앱 만들고 켜기

```powershell
powershell -ExecutionPolicy Bypass -File desktop\build.ps1
```

```powershell
.\desktop\build\ttyl.exe
```

서명이 없어서 "Windows의 PC 보호" 창이 뜰 수 있어요.

맥에서도 만들 수 있어요. 윈도우로 `ttyl.exe` 파일만 옮기면 돼요.

```bash
GOOS=windows GOARCH=amd64 go build -tags production -trimpath -ldflags "-s -w -H windowsgui" -o desktop/build/ttyl.exe ./desktop
```

## 3. 확인할 것

- [ ] exGo를 쓰던 컴퓨터에서 `ttyl.exe`를 켜면 전의 기록과 글꼴 설정이 그대로 있다
- [ ] 설정(Ctrl+,)의 글꼴 목록에 Consolas와 직접 설치한 글꼴이 나오고, 고르면 바뀐다
- [ ] 탐색기에서 파일을 칸에 끌어다 놓으면 경로가 들어간다. 빈칸이 든 이름도 되고, Claude에 놓은 이미지는 `[Image #1]`이 된다
- [ ] 명령을 실행하면 출력이 나오고, `exit`를 입력하면 칸이 닫힌다
- [ ] 창 크기를 바꾸거나 구분선을 끌어도 글자가 겹치거나 사라지지 않는다
- [ ] 단축키 안내(Ctrl+Shift+/)에 적힌 단축키가 모두 된다
- [ ] 한글을 치면 낱자로 흩어지지 않고, 빨리 쳐도 빠지거나 두 번 들어가지 않는다
- [ ] 글자를 끌면 복사되고, Ctrl+V와 Ctrl+Shift+V로 붙여 넣을 수 있다
- [ ] 창을 닫았다 다시 켜면 하던 셸이 그대로 있다
- [ ] 탭을 둘 열고 컴퓨터를 다시 시작한 다음 앱을 켜면 탭이 돌아온다. 윈도우가 셸을 서버보다 먼저 끝내면, 서버가 사용자가 다 닫은 줄 알고 `layout.json`을 지울 수 있다
- [ ] 윈도우 사용자 이름이 한글이어도 켜진다. 접속 통로(`server.sock`)의 경로에 이름이 들어간다
- [ ] 화면 배율이 125%나 150%여도 글자가 흐리지 않다

창이 아예 뜨지 않으면 이유도 보이지 않아요. 콘솔이 딸린 것을 만들어 켜면 오류가 나와요.

```powershell
go build -tags production -o desktop\build\ttyl-debug.exe .\desktop
```

```powershell
.\desktop\build\ttyl-debug.exe
```

그 밖에 안 되는 것이 있으면 `%LocalAppData%\ttyl\server.log`를 보세요. 창을 닫아도 서버는 옛 코드로 계속 돌아요. 고친 뒤에는 칸을 모두 `exit`로 닫고 다시 켜세요. 그래도 남아 있으면 작업 관리자에서 `ttyl.exe`를 끝내세요.

## 아직 안 되는 것

- **명령의 출력과 성공 여부 기록.** 입력한 명령과 폴더, 시각만 저장하기로 했어요. 그래서 오류 메시지로는 찾을 수 없어요.
- **여러 줄 명령 다시 쓰기.** PowerShell에 적으면 줄마다 바로 실행돼서, 복사해서 써야 해요.
- **명령 프롬프트(cmd)의 Claude 표시.** 앱은 PowerShell을 띄워요. 그 안에서 `cmd`를 켜고 `claude`를 실행하면 표시가 나오지 않아요. PowerShell 설정 파일에 `claude`라는 함수나 별명을 직접 만들어 뒀을 때도 그 함수를 그대로 써서 나오지 않아요.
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
| 기록 파일을 여는 라이브러리 | `history/driver_darwin.go` (`go-sqlite3`, C 코드) | `history/driver_windows.go` (`modernc.org/sqlite`, C 컴파일러가 필요 없어요) |
| 창 단추 | 맥이 그려요 | `desktop/frontend/frame.js` |
| 한글 입력 | `desktop/frontend/hangul.js` | xterm.js가 그대로 처리해요 |
| 앱 만들기 | `desktop/build.sh` | `desktop/build.ps1` |
| 기록 폴더 | `~/Library/Application Support/ttyl` | `%LocalAppData%\ttyl` |

이름이 `_darwin.go`로 끝나면 맥에서만, `_windows.go`로 끝나면 윈도우에서만 빌드돼요. Go가 파일 이름을 보고 골라요.

크기를 바꿀 때 줄이 겹치면 xterm.js의 `windowsPty` 설정부터 찾아보세요. 윈도우의 가짜 터미널은 크기가 바뀌면 화면을 스스로 다시 그려요.
