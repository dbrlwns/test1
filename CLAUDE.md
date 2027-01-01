# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

Go를 배우며 만드는 다중 터미널이다. 루트의 `main.go`와 `internal/`이 메인 프로젝트(모듈 `ttyl`)이고, 새 기능은 여기에 넣는다. 이름은 2027-01-01에 exGo에서 ttyl로 바꿨고, 사용자의 폴더는 옛 이름 그대로다. `level0`~`level4`는 공부용이라 그대로 두고, 메인 프로젝트와 코드를 공유하지 않는다.

| 폴더 | 내용 |
|---|---|
| 루트 | 메인 프로젝트. `level4`의 코드를 역할별 폴더로 나눈 데서 시작했다 |
| `desktop` | 메인 프로젝트의 맥 앱과 윈도우 앱(Wails v3, xterm.js). 같은 모듈이고 `internal`을 함께 쓴다 |
| `level0` | Go 문법과 활용 25장. 장마다 폴더 하나에 설명과 실행 예제 |
| `level1` | 셸 하나를 PTY에 띄우고 진짜 터미널과 잇기 |
| `level2` | 화면을 둘로 나누고 칸 이동 |
| `level3` | 명령과 출력을 SQLite에 저장하고 검색 (zsh만) |
| `level4` | 서버와 클라이언트로 나눠, 창을 닫아도 셸 유지 |

`level1`~`level4`는 각각 따로 실행되는 완성본이고, 뒤 단계는 앞 단계를 복사해 기능을 더한 것이다. 코드 주석과 문서에서 말하는 "N단계"가 `levelN`이다.

## 명령

루트와 `level0`~`level4`에 `go.mod`가 따로 있다. 루트에서 쓰는 `./...`에는 `level0`~`level4`가 들어가지 않으니, 단계는 그 폴더 안에서 실행한다. `level1`~`level4`의 모듈 이름이 모두 `multiterm`이라 `go.work`로도 묶을 수 없다.

```bash
go run .
```

```bash
for d in . level?; do (cd $d && echo "== $d" && gofmt -l . && go vet ./... && go build -o /dev/null ./...); done
```

테스트는 메인 프로젝트의 `internal/server`, `internal/pane`, `internal/history`, `internal/claude`, `internal/message`, `desktop`과 `level0`의 16, 23, 24, 25장에 있고, `level1`~`level4`에는 없다. 전체와 하나만 실행하는 방법이다. 칸을 여닫는 코드는 여러 고루틴이 얽혀 있어서 `-race`로 돌려야 제대로 확인된다.

```bash
go test -race ./...
```

```bash
go test -run TestAddPane ./internal/server
```

```bash
cd level0 && go test -race ./...
```

```bash
cd level0 && go test -run 'TestSplit/세_칸' ./16_testing
```

맥 앱은 `./desktop/build.sh`가 `desktop/build/ttyl.app`으로 묶는다. Wails CLI와 Xcode는 필요 없다. 한글 입력과 단축키 안내의 테스트는 따로 있다.

```bash
node --test desktop/*.test.mjs
```

윈도우 앱은 맥에서 빌드까지만 확인할 수 있다. `internal`이나 `desktop`의 Go 코드를 고치면 이것도 돌린다.

```bash
CGO_ENABLED=0 GOOS=windows go vet ./...
```

- 메인 프로젝트, `level0`(22장), `level3`, `level4`는 `go-sqlite3` 때문에 cgo와 C 컴파일러가 필요하고, 첫 빌드가 느리다.

### 직접 실행해 확인할 때 (메인 프로젝트, level1~4)

- 표준 입력이 터미널이 아니면 바로 끝난다. 자동으로 확인하려면 PTY 안에서 띄워야 한다.
- 메인 프로젝트는 `~/Library/Application Support/ttyl/`을, `level3`과 `level4`는 `~/Library/Application Support/multiterm/`을 쓴다. 시험할 때는 `HOME`을 임시 폴더로 바꿔 사용자의 기록과 서버를 건드리지 않게 한다. 소켓 경로는 macOS에서 103바이트를 넘을 수 없으니 임시 폴더 경로를 짧게 잡는다.
- 맥 앱의 웹 화면 저장소(`~/Library/WebKit/dev.ttyl.desktop`)는 임시 `HOME`을 무시하고 사용자의 것을 쓴다. 앱을 시험할 때는 사본의 `Info.plist`에서 `CFBundleIdentifier`를 바꾸고 다시 서명해서 켠다.
- 메인 프로젝트와 `level4`의 서버는 창을 닫아도 **옛 코드로 계속 돈다.** 고친 코드를 보려면 모든 칸을 `exit`로 닫고 다시 실행한다. 서버의 오류는 기록 폴더의 `server.log`에 남는다.

## 고칠 때

- 주석, 화면 문구, 오류 메시지는 한국어로 쓴다. `level0`~`level4`의 `README.md`와 루트의 `guide.md`는 초보자를 위한 한국어 설명서다.
- 루트 `README.md`(영어)와 `README.ko.md`(한국어)는 처음 보는 사람을 위한 소개와 설치법이다. 짧게 두고, 한쪽을 고치면 다른 쪽도 같이 고친다. 자세한 것은 `guide.md`에 쓴다.
- `guide.md`에는 폴더 구조, 키가 지나가는 길, 기능별로 볼 곳이 함수 이름과 함께 적혀 있다. 폴더나 함수의 이름을 바꾸면 같이 고친다.
- 앞으로 만들 것과 제품의 방향은 루트 `spec.md`에 있다. 새 기능을 만들기 전에 읽고, 정한 것이 바뀌면 같이 고친다.
- 사용자가 요청한 기능을 메인 프로젝트에 더하고 확인까지 마치면, `history.md`의 맨 위에 섹션을 하나 더한다. 요청하지 않아도 늘 한다. 커밋하기 전에 써서 기능과 같은 커밋에 들어가게 한다.
  - 제목은 `## 기능 이름 (날짜)`이고, 그 아래에 무엇을 하는 기능인지 한두 문장으로 쓴다. 소제목은 "어떻게 만들었나", "왜 이렇게 했나", "실패한 것", "테스트", "남은 점"이고, 적을 것이 없는 소제목은 뺀다.
  - 실제로 있었던 일만 쓴다. 실패한 시도, 잘못 쓴 테스트, 확인하지 못한 것도 빼지 않는다. 생각했지만 고르지 않은 방법은 이유와 함께 쓴다.
  - 초보자가 나중에 읽는 글이다. `guide.md`처럼 쉬운 해요체로 짧게 쓴다.

### level1~4

- 메인 프로젝트에서 고친 것을 `level4`로 옮기지 않는다. 둘은 갈라진 코드다.
- `record.go`, `history.go`, `search.go`, `hooks.zsh`, `go.mod`, `go.sum`은 `level3`과 `level4`에서 완전히 같다. 한쪽을 고치면 다른 쪽에도 똑같이 반영한다.
- `app.go`와 `pane.go`는 `level2`부터 이어져 내려온다. 공통 부분의 버그는 세 폴더를 모두 확인한다.
- `README.md`가 소스 코드를 그대로 인용한다. 코드를 고치면 인용한 부분과 설명도 맞춘다.

### level0

- 각 장의 `README.md`에 실린 코드와 실행 결과는 실제와 같다. 예제를 고치면 다시 실행해서 결과까지 맞춘다.
- 장마다 `level1`~`level4`의 함수와 파일을 예로 들고 링크한다. 그쪽의 이름을 바꾸면 `level0`에서도 찾아 고친다.
- `13_mutex/race`는 경쟁 상태를 보여 주려고 일부러 틀리게 만든 예제다. 고치지 않는다.

## 구조

이름은 메인 프로젝트를 기준으로 적었다. `level2`~`level4`에도 같은 구조가 있고, 거기서는 모두 `package main` 하나에 소문자 이름으로 들어 있다.

`desktop`은 터미널 판의 `main.go`처럼 `client`(접속), `server`, `claude`, `message`를 쓴다. 서버와 훅은 실행 파일 자신을 다시 부르는 것이라, `desktop/main.go`도 `server`와 `hook` 인자를 받아야 한다.

`internal`의 폴더는 한 방향으로만 기댄다. `client`와 `claude`는 `message`만, `server`는 `pane`과 `history`와 `claude`와 `message`를, `pane`은 `history`와 `message`를 쓴다. `message`에는 화면 담당과 서버가 함께 알아야 하는 것(주고받는 내용, 기록 폴더와 소켓의 위치, 둘이 같이 쓰는 상수)만 둔다.

### 그리기 (level2부터)

셸 출력은 화면에 바로 나가지 않는다.

`watch`(칸마다 고루틴 하나) → `pane.Update`가 `Pane.Screen`(`cvt` 화면 표)에 적기 → `requestDraw` → `changed` 채널 → 반복문 하나가 `frame()`을 불러 출력

- 반복문은 메인 프로젝트와 `level4`에서는 `server.go`의 `serve`, `level2`와 `level3`에서는 `main.go`의 `run`이다. 그린 뒤 1/60초를 쉬어 쌓인 변화를 한 번에 그린다.
- `frame`은 `app.drawn`과 비교해 달라진 줄만 내보낸다. 배치나 화면 종류가 바뀌면 `drawn`을 `nil`로 만들어 전부 다시 그리게 한다.
- 창의 맨 아래 한 줄은 안내 줄이라 칸의 높이는 `rows-1`이다.
- `Pane`에는 잠금이 없고 `app.mu`가 칸 목록과 화면 표를 지킨다. 셸을 기다리는 `Pane.Read`, `Write`, `Close`와 DB 저장(`save`)은 멈출 수 있으므로 잠금을 푼 뒤에 한다.

### 탭과 칸을 만들고 없애기 (메인 프로젝트)

- `app.tabs`에 탭이 9개까지 있고, 탭마다 칸이 1개나 2개다. 어디에 어떤 칸이 있는지는 `tab.go`가, 그리는 일은 `frame`이 맡는다. 나중에 데스크톱 앱이 칸을 따로 그릴 수 있게 나눠 둔 것이니 섞지 않는다.
- `app.active`가 nil이면 서버가 끝나는 중이다. 이때 칸을 더하면 나중에 `done`을 두 번 닫게 된다. 칸을 쓰기 전에 `focused()`가 nil인지 확인한다.
- 탭 줄은 탭이 2개 이상일 때만 있다(`top`). 그래서 탭이 1개와 2개 사이를 오갈 때 모든 칸의 높이가 바뀐다. `layout`은 가려진 탭의 칸도 맞춘다.
- 위아래로 놓으면 위 칸의 안내 줄이 구분선을 겸한다. 칸마다 바로 아래에 안내 줄이 하나씩 있는 셈이다.
- 새 칸의 폴더는 `Pane.Folder`가 알아낸다. 맥에서는 `proc_pidinfo`로, 윈도우에서는 PowerShell이 알려 준 것(`recorder.folder`)으로 안다.
- `watch`는 셸이 끝난 칸을 `remove`로 목록에서 먼저 빼고 나서 `Close`한다. 순서를 바꾸면 다른 고루틴의 `layout`이 닫힌 칸의 크기를 바꾸려다 경쟁 상태가 생긴다. `level2`~`level4`에는 옛 순서가 남아 있다.
- `closePane`(Ctrl+B W)은 `Hangup`으로 셸에 SIGHUP만 보낸다. 칸을 목록에서 빼는 일은 `exit`와 똑같이 `watch`가 한다. bash는 켜지는 몇 밀리초 동안 이 신호를 놓칠 수 있어서, 1초 뒤에도 살아 있으면 강제로 끝낸다.
- 명령이 실행 중이면 닫기 전에 묻는다. `recorder.running`으로 알기 때문에, 기록하지 않는 명령은 묻지 못한다. 물어본 칸은 `keyboard.asked`에 두고 다른 키를 누르면 지운다. 참/거짓이 아니라 칸을 적어 두는 것은, 그사이 그 칸이 저절로 닫혔을 때 다른 칸을 묻지 않고 닫지 않기 위해서다.
- 두 칸의 크기는 `tab.ratio`(첫 칸의 비율)로 `split`이 정한다. `enlarge`는 `split`의 계산을 거꾸로 해서 비율을 적는다. 그래야 창 크기를 되돌렸을 때 똑같이 돌아온다.
- 크기 조절 중이라는 상태(`keyboard.resizing`)도 Ctrl+B처럼 창마다 둔다. 조절과 상관없는 키는 버리지 않고 셸로 보낸다.
- 크게 보기(`tab.zoomed`)에서는 `layout`이 선택된 칸만 맞추고 가려진 칸은 옛 자리에 둔다. 칸을 그리거나 마우스 자리를 찾을 때는 `tab.shows`를 먼저 확인한다. 보고 있는 탭이라도 가려진 칸이 있을 수 있어서, Claude 표시도 `shows`로 판단한다.
- 셸에 명령을 대신 적을 때는 `Pane.Prepare`를 쓴다. zsh가 입력을 받을 준비가 되면(`AtPrompt`) `watch`가 bracketed paste로 보낸다. 실행은 늘 사용자가 Enter로 한다. `watch` 안에서 바로 `Write`하면 셸의 출력을 읽을 고루틴이 없어 서로 멈출 수 있으므로 따로 보낸다. 셸에 적는 대화 번호는 `resumeCommand`로 모양을 확인한다.
- `notice`에 넣은 말은 다음 키 입력이나 창 크기 변경 전까지 맨 아랫줄 전체에 보인다. Ctrl+B를 누르면 `typed`가 여기에 `commandGuide`를 넣어 다음에 누를 키를 알려 준다.
- 올려 보기(`Pane.Scroll`)는 시작한 순간의 글을 베껴 둔 것이다. cvt의 `SetScrollOffset`은 맨 아래에 있을 때 새 출력에 글이 밀려서 쓰지 않는다. 칸마다 따로 있어서, 올려 둔 채로 옆 칸에서 일할 수 있다. 크기가 바뀌면 `Place`가 끝낸다.
- 화면 전체를 쓰는 프로그램(Claude, vim)의 칸에는 지나간 줄이 없다. Claude는 PageUp을 받아 스스로 올린다.
- 올려 보기는 두 가지다. `Scroll.ByLine`이 참이면 키보드로 줄을 고르는 중(Ctrl+B U)이라 키가 셸로 가지 않고, 거짓이면 휠이나 드래그로 연 것이라 키를 누르는 순간 끝나고 그 키는 셸로 간다.
- 너비를 바꾸기 전에 `erasePrompt`가 zsh의 프롬프트 줄을 지운다. zsh는 크기가 바뀌면 옛 줄 수만큼만 올라가 다시 그리는데, cvt가 긴 프롬프트를 먼저 여러 줄로 나누면 조각이 쌓인다. 입력을 기다리는 중인지는 bracketed paste가 켜져 있는지로 안다. zsh가 다시 그리는 중에 크기가 또 바뀌어도 조각이 남을 수 있어서, 구분선을 끄는 동안에는 `dividerRest`마다 한 번만 바꾼다.
- 마우스는 `press`가 키 입력에서 떼어 내 `mouse.go`의 `point`로 보낸다. 칸 안의 프로그램이 마우스를 켰으면(`WantsMouse`) 그대로 넘긴다. Claude가 그렇고, 드래그 복사도 스스로 한다. cvt의 `SendMouse`는 프로그램이 입력을 읽을 때까지 멈추는데 잠금을 쥔 채 불러야 해서 쓰지 않고, `MouseKeys`로 글자를 만들어 잠금을 푼 뒤 `Write`한다.
- 진짜 터미널의 마우스 설정(`message.MouseModes`)은 `paint`가 켜고, 창을 닫을 때 클라이언트가 끈다. 검색과 단축키 화면에서는 터미널 앱의 드래그를 쓰도록 꺼 둔다.
- 복사는 서버가 `pbcopy`로 한다. `LC_ALL`이 없으면 한글이 깨질 수 있다. 테스트에서는 `fakeClipboard`를 써서 사용자의 클립보드를 바꾸지 않는다.
- 단축키를 더하거나 바꾸면 `help.go`의 `shortcuts`도 고친다. 80x24 창에 한 번에 들어가야 한다(`TestHelp`).
- macOS는 Ctrl+방향키를 바탕화면 이동과 Mission Control에 써서 프로그램까지 보내지 않는다. Ctrl을 누른 채 방향키를 누르는 단축키는 만들지 않는다.

### 명령 기록 (level3부터)

- `InstallHooks`가 `hooks.zsh`를 기록 폴더의 `zsh/.zshenv`로 놓고, `ZDOTDIR`로 zsh가 그것을 먼저 읽게 한다. 사용자의 설정 파일은 고치지 않는다. `hooks.zsh`는 `go:embed`라서 고치면 다시 빌드해야 한다.
- 훅은 명령의 시작과 끝을 `OSC 7717`로 알린다. 칸마다 다른 비밀값이 들어 있어, 출력에 섞인 가짜 표시는 `recorder.mark`가 무시한다. 표시의 모양을 바꾸려면 `hooks.zsh`와 `record.go`를 함께 고친다.
- 출력은 셸이 보낸 글자를 모으지 않고 화면 표에서 꺼낸다. 시작 위치는 `OSC 133;C` 표시인데, `clear`에 지워지지 않도록 일부러 명령을 입력한 줄에 남긴다.
- `Clean`은 macOS의 풀어 쓴 한글(NFD)을 합친 모양(NFC)으로 바꾼다. 저장할 때와 찾을 때 모두 거쳐야 검색이 된다.
- `level3`과 `level4`에는 옛 `history.db`를 새 구조로 바꾸는 코드가 없다. 표의 열을 바꾸면 이미 있는 파일과 맞지 않게 된다. 둘은 파일 하나를 함께 쓴다.
- 메인 프로젝트는 `schema.go`의 `upgrade`가 바꾼다. 표를 고치면 `version`을 올리고, 이미 배포한 번호에서 오는 길을 더한다. 바꾸기 전에 사본을 남기고, 트랜잭션 하나로 바꾼다.

메인 프로젝트에만 있는 것:

- 이름이 exGo였을 때의 기록 폴더(`exgo`)는 `message.DataDir`이 `ttyl`로 옮긴다. 옛 서버가 돌고 있으면 옮기지 않고 그 서버에 접속한다. 앱의 글꼴과 색은 `desktop/main.go`의 `inheritLook`이 옮긴다.
- 배치는 `layout.json`에 적는다(`layout.go`). `serve`가 바뀐 지 2초 뒤에 적고, 모든 칸이 닫히면 지운다. 신호를 받고 끝날 때는 새로 적지 않고 남긴다. 컴퓨터를 끌 때 Claude가 먼저 꺼져서 대화 번호가 빠질 수 있기 때문이다. 시크릿 모드인 칸의 폴더와 대화는 적지 않는다.
- 칸의 대화 번호(`Pane.Conversation`)는 Claude를 켠 명령이 실행 중일 때만 있다. 되살린 뒤 아직 잇지 않은 번호는 `Pane.Offered`에 따로 둔다. 이것이 없으면 두 번 연달아 꺼졌을 때 대화를 잃는다.
- 대화를 이을 폴더는 `DirectoryOf`가 첫 질문에서 찾는다. Claude는 다른 폴더에서도 대화를 이어 주지만(2.1.358의 `-p`로 확인), 그러면 엉뚱한 폴더에서 일하게 된다. 대화 도중에 폴더를 옮길 수 있어서 마지막 질문의 폴더는 쓰지 않는다.
- 세션은 칸 하나가 열려서 닫힐 때까지다. `watch`가 만들고 닫는다. 마지막 칸을 빼면 서버가 끝나므로, 저장은 `remove`보다 먼저 한다.
- 명령은 시작할 때와 끝날 때 두 번 저장한다. `Update`가 같은 `*history.Command`를 두 번 돌려주고, `Save`는 `ID`가 0이면 넣고 아니면 고친다. 잠금을 푼 채 저장하므로 그 내용은 `watch` 고루틴만 만진다. 그래서 `Hangup`과 `SetPrivate`은 명령을 고치지 않고 `recorder.keep`으로 출력만 떼어 둔다.
- `exit_code`가 NULL이면 끝을 보지 못한 명령이다. `ended_at`까지 NULL이면 실행 중이고, 있으면 중단된 것이다. 옛 기록은 끝났어도 `ended_at`이 NULL이다.
- Claude와 나눈 대화는 Claude Code의 훅(`UserPromptSubmit`, `Stop`)으로 받는다. Claude가 별도 화면을 써서 화면 표에서는 꺼낼 수 없다. `hooks.zsh`의 `claude` 함수가 `--settings`로 훅을 더한다. `--settings`는 마지막 것만 적용되므로, 사용자가 직접 넘기면 더하지 않는다.
- 훅 `SessionStart`는 `--resume`으로 켰을 때만 받고, 대화 번호를 알아 두는 데만 쓴다. 훅 `PermissionRequest`, `StopFailure`, `Interrupt`는 저장하지 않고 칸의 표시(`setAlert`)만 바꾼다. 사용자가 허락했는지는 알려 주는 훅이 없어서, 그 칸에 Enter나 번호를 입력하면 다시 "작업 중"으로 본다(`answer`). 방향키, 마우스 움직임, 창을 눌렀다는 신호도 입력으로 들어오므로 대답으로 치지 않는다.
- 훅은 실행 파일의 사본(`ttyl-hook`)을 부른다. `go run`의 파일은 사라질 수 있고, 서버와 같은 코드여야 하기 때문이다. 훅은 아무것도 출력하지 않고 늘 성공으로 끝나야 한다. `UserPromptSubmit`의 출력은 Claude의 대화에 들어가고, 실패하면 질문이 막힐 수 있다.
- `internal/server`와 `internal/claude`의 테스트는 `TestMain`이 `hook`을 받아 자기 자신을 훅으로 쓴다. `Install`을 부르는 테스트를 다른 패키지에 만들면 거기에도 `TestMain`이 있어야 한다.
- 답변을 중단하면 `Interrupt`만 오고 `Stop`은 오지 않는다. `Interrupt`는 표시에만 쓰고 저장하지 않는다. 그래서 `answered_at`이 NULL이면 답하는 중인지 중단됐는지 알 수 없다.
- 시크릿 모드에서 시작한 명령은 `recorder.hidden`으로 표시해서, 도중에 모드를 꺼도 저장하지 않는다. `Running`은 그대로 알아야 하므로(닫기 전에 묻는다) `running`에는 넣는다.
- `Answer`는 질문의 기록이 없으면 아무것도 저장하지 않는다. 시크릿 모드에서 물었거나 사용자가 지운 질문의 답변이 남지 않게 하는 장치이므로, 답변만 따로 넣는 코드를 더하지 않는다.
- 지울 때는 `erase`를 거친다. `_secure_delete`와 `wal_checkpoint(TRUNCATE)`가 없으면 지운 글자가 파일에 남는다. 구조 0에서 온 기록은 사본 `history-v0.db`에서도 지운다. 기록을 다른 곳에 더 복사하는 기능을 만들면 거기서도 지워야 한다.
- SQLite는 지운 번호를 다시 쓴다. 실행 중에 지운 명령이 다른 칸의 새 명령을 덮어쓰지 않도록, `Save`는 번호와 함께 세션도 견준다.
- `startRecording`이 실패하면 `app.history`가 nil이고 `app.unavailable`에 이유가 있다. 이때도 셸은 떠야 하므로, 기록을 쓰는 코드는 nil인지 먼저 확인한다. 문제가 있는 기록 파일은 옮기거나 고치지 않는다. 사용자에게 그렇게 약속해 두었다.
- 검색 화면은 `view`(Tab으로 바꾸는 네 화면)와 `session`(세션 하나만 보는 중)으로 상태를 나눈다. 세션에 들어가면 이전 화면을 `outer`에 통째로 두고, Esc를 누르면 되돌린 다음 다시 찾는다. 안에서 지운 기록이 있을 수 있기 때문이다.
- 안내 줄의 문구를 바꾸면 `TestGuidesFit`과 `TestSearchHelpFits`가 80글자에 들어가는지 확인한다.
- 화면에 쓴 글자를 확인하는 테스트는 셸 대신 `silent`(`/bin/cat`)로 띄운다. 셸은 아무 때나 프롬프트를 써서 가끔 실패한다.
- 테스트에서 크기를 쉴 새 없이 바꿀 때는 zsh를 쓴다. macOS의 `/bin/sh`(bash 3.2)는 크기 변경 신호를 처리하다가 가끔 죽는다(신호 처리 중에 malloc을 다시 부르는 bash의 버그. ttyl 없이도 160번 중 4번). 1초에 60번 정도로는 400번 시험해도 생기지 않았다.
- `CloseLeftovers`는 열린 칸이 없을 때(서버가 켜질 때)만 부른다. 다른 때 부르면 실행 중인 명령까지 중단된 것으로 바뀐다.

### 맥 앱 (메인 프로젝트)

- 앱이 접속하면 `app.desktop`이 참이 되고, `serve`가 `frame` 대신 `update`를 보낸다. `update`는 바뀐 것만 담는다. 탭과 칸을 바꾸는 코드는 터미널 판과 같은 함수(`addPane`, `closePane` 등)를 쓴다. 앱만을 위해 따로 만들지 않는다.
- 이때 칸의 크기는 앱이 `size`로 정한다. `layout`은 아무것도 하지 않는다. 터미널 창이 접속하면 `join`이 `layout`을 불러 되돌린다.
- 셸의 출력은 `feed`에 모았다가 앱이 `ready`로 답하면 보낸다. `feedLimit`를 넘거나, 처음 접속했거나, 별도 화면에서 돌아왔으면 `Pane.Snapshot`으로 통째로 보낸다. 출력은 신호나 글자의 가운데에서 끊겨 오므로, `Snapshot` 뒤에 `Unfinished`를 붙여야 이어진다. `Snapshot`은 줄 끝의 빈칸을 뺀다. xterm.js는 받은 빈칸도 글자로 여겨서, 칸이 좁아질 때 빈 줄을 만든다.
- 터미널에 대한 질문(DA, DSR, OSC 10 등)에는 서버의 cvt가 답한다. xterm.js까지 답하면 셸에 이상한 글자가 두 번 들어가서 `leaveAnswersToServer`로 막아 뒀다.
- Wails는 화면이 보낸 메시지의 순서를 지키지 않는다(메시지마다 고루틴 하나). `bridge.js`가 번호를 붙이고 `bridge.hear`가 번호대로 처리한다.
- gob은 빈 목록을 보내지 않아서, 앱에는 `null`로 온다.
- WebKit은 맥의 한글 입력기에서 composition 신호를 보내지 않고, 키를 눌렀다는 신호(229)보다 글자를 먼저 보낸다. `hangul.js`가 xterm.js보다 먼저 받아 처리한다. xterm.js를 새 판으로 바꿀 때는 https://github.com/xtermjs/xterm.js/issues/6284 가 고쳐졌는지 보고, 진짜 입력기로 다시 확인한다.
- 제목 줄은 `MacTitleBarHidden`이어야 한다. `HiddenInset`은 맥의 도구 막대가 위쪽 클릭을 가져가 탭을 누를 수 없다.
- 터미널 판의 단축키가 적힌 말(`notice` 등)은 `desktopKeys`가 앱의 단축키로 바꾼다. 안내 문구에 새 단축키를 쓰면 여기에도 더한다.
- 메뉴(`main.go`의 `menu`)의 단축키를 바꾸면 `index.html`의 `#guide`도 고친다. 빠뜨리면 `guide.test.mjs`가 실패한다.
- 가려진 탭과 칸은 `visibility`로 숨기면서 창 밖으로 밀어낸다(`style.css`). xterm.js는 창 안에 있으면 보이지 않아도 계속 그린다. `display: none`으로 숨기면 크기를 잴 수 없다.
- 보이는 칸은 WebGL로 그린다(`terminal.js`의 `show`). 웹 화면이 한 번에 16개쯤만 허락하므로 가려지면 끈다. 그릴 때와 끌 때 글자의 너비가 달라서, 가려진 칸의 크기는 보일 때 맞춘다. `addon-webgl.mjs`는 xterm.js와 판을 함께 올린다(6.0.0에는 0.19.0). 글자 모양을 바꾸면 기본 글꼴뿐 아니라 D2Coding으로도 확인한다. 레티나 화면에서는 xterm.js가 그림판을 반 픽셀 늘려 놓아서, `style.css`의 `image-rendering: pixelated`가 없으면 흐려진다. 맥의 WebKit은 페이지에 붙지 않은 canvas에서 사용자가 설치한 글꼴을 찾지 못해서, `terminal.js`가 글꼴을 정하는 동안만 canvas를 붙이고 `OffscreenCanvas`를 감춘다. 글꼴을 시험할 때는 맥에 들어 있는 것 말고 직접 설치한 것으로도 본다. 창이 배율이 다른 모니터로 가면 `app.js`의 `followScreen`이 너비를 다시 맞춘다. 맥과 윈도우에서 모두 쓴다.
- Claude Code(2.1.358)는 누른 채 한 칸만 밀려도 끌기로 봐서 선택지가 눌리지 않는다. `terminal.js`의 `steadyClicks`가 12픽셀까지는 제자리에서 눌렀다 뗀 것으로 바꾼다. 맥에서 ⌥를 누르고 끄는 것은 xterm.js로 글자를 고르는 것이라 뺀다. Claude Code가 고쳐지면 지운다.
- 앱의 기록 찾기는 Enter를 눌러야 찾는다(터미널 판은 칠 때마다 찾는다). 찾는 말을 고치지 않았을 때의 Enter는 이어 하기다. 한글을 조합하던 중이거나 길게 누른 Enter가 두 가지를 다 하지 않게 `history.js`의 `entered`로 막는다.
- xterm.js는 창이나 칸이 선택됐다는 신호(`\x1b[I`, `\x1b[O`)도 `input`으로 보낸다. 키가 아니므로 `desk.do`가 알림과 `asked`를 지우지 않는다.
- 터미널 위에 뜨는 창은 모두 `section[role]`이고 `dialog()`가 맨 앞의 것을 찾는다. 새로 만들면 `commands.close`(⌘W)에도 더한다. Esc로 닫을 때는 `preventDefault`를 해야 한다. 안 하면 Esc가 셸로도 들어가 다음 글자를 삼킨다.
- 설정 가운데 보이는 것(글꼴, 커서, 여백)은 앱이 `localStorage`에, 탭의 이름과 색은 서버가 `layout.json`에 둔다. `tab.name`은 저절로 정한 이름이고 보여 줄 때는 `label`을 쓴다. 탭의 색을 더하면 `tab.go`의 `tabColors`, `style.css`, `index.html`을 함께 고친다.
- 칸에 놓은 파일은 Wails가 `data-file-drop-target`에 적힌 칸과 함께 알려 준다(`bridge.drop`). `drop.js`가 경로를 셸에 맞게 적고 xterm.js의 `paste`로 넣는다. `paste`는 글 안의 `\x1b[201~`를 거르지 않으므로, 제어 문자가 든 이름은 반드시 뺀다.
- 글꼴 목록은 설정 창을 열 때 `fonts`로 물으면 `fontFamilies`(`fonts_darwin.go`, `fonts_windows.go`)가 답한다. 너비가 일정한 것을 고르는 일은 `settings.js`가 한다. 프롬프트의 아이콘은 `look.js`가 기본 글꼴 뒤에 둔 Nerd Font에서 찾는다. 그보다 앞에 두면 기본 글꼴이 Nerd Font로 바뀐다. 나눔고딕코딩처럼 `⇣`, `…` 같은 한 칸짜리 기호를 두 칸 너비로 그리는 글꼴이 있어서, `terminal.js`가 `fillText`를 감싸 그런 글자만 다음 글꼴로 그린다.
- 글자 크기는 탭 줄(`tabSize`, 설정에서만 바꾼다)과 나머지(`fontSize`, 단축키로도 바꾼다) 둘이다. `look.js`의 `dress`가 `--scale`을 정하고 `style.css`가 터미널이 아닌 곳을 그만큼 키운다. 새로 뜨는 창은 `.card`나 `.sheet`를 쓰면 따라간다. `zoom` 안에서는 `vw`, `vh`를 쓰지 않는다. WebKit과 크롬이 다르게 계산한다. `--scale`은 창의 너비를 640으로 나눈 값을 넘지 않아서, 좁은 창은 그냥 `@media (max-width: 640px)`로 맞추면 된다.
- Finder에서 켜면 `TERM`, `LANG`이 없고 `PATH`도 짧다. 터미널에서 `open`으로 켜면 `TERM`은 있지만 폴더가 `/`라서, 이것도 같게 다룬다. `likeTerminal`이 `LANG`을 정하고 `message.LoginKey`를 켜서, 셸이 로그인 셸로 뜬다. 터미널 판에서는 로그인 셸로 띄우지 않는다.
- 앱을 자동으로 확인할 때 뒤에서 보내는 클릭과 키는 진짜와 다르다. 제목 줄이 클릭을 가로채는 버그는 뒤에서 누르면 보이지 않았고, 한글은 뒤에서 치면 낱자로 끊긴다. 진짜 마우스와 입력기로 확인한다. `HOME`은 `open --env HOME=…`으로 바꾼다.

### 윈도우 앱 (메인 프로젝트)

- 셸과 Claude Code가 도는 것까지 윈도우 11에서 확인했다. 확인할 것과 안 되는 것은 `windows.md`에 있다. 확인하거나 만들면 거기서 지운다.
- 운영체제마다 다른 코드는 `internal`에서는 `terminal`, `detached`, `lock` 세 곳뿐이고 `_darwin.go`와 `_windows.go`에 있다. `desktop`에는 글꼴 목록(`fonts_*.go`)과 `taskbar_windows.go`가 있다. 다른 파일에서 `syscall`의 맥 전용 함수를 부르지 않는다.
- 터미널 판(`main.go`, `client.go`)은 `!windows`다. `Connect`는 앱도 쓰므로 `connect.go`에 따로 둔다.
- 명령은 입력한 글과 폴더, 시각만 저장하고 출력과 종료 코드는 저장하지 않는다. 사용자가 정한 것이다(2026-12-31). `Pane.RecordsOutput`과 `search.go`의 `savesOutput`이 거짓이다. 종료 코드가 없어서 끝난 것과 중단된 것을 구분하지 않고 "끝남"으로 보여 준다.
- SQLite는 `modernc.org/sqlite`(Go로 옮긴 것)로 연다. C 컴파일러가 없어도 되고 `CGO_ENABLED=0`으로 빌드된다. 맥은 `go-sqlite3`다. 다른 것은 `history/driver_*.go`에만 둔다. 이 라이브러리는 모르는 설정 이름을 조용히 무시하므로, 여는 설정을 더하면 정말 켜졌는지 테스트로 확인한다. `LIKE`가 느려서 `ttyl_contains`로 견주고, 답이 `LIKE`와 같은지는 `TestContainsLikeSQLite`가 확인한다.
- 탭의 Claude 표시는 `hooks.ps1`이 만드는 `claude` 함수가 맡는다. 스크립트 실행이 막힌 컴퓨터에서도 되게 파일이 아니라 `-Command`로 넘긴다. PSReadLine이 없으면 명령이 끝난 것을 알 수 없어서, Claude가 꺼지면 이 함수가 훅을 `SessionEnd`로 불러 알린다. PowerShell 5.1은 훅에 보내는 글 앞에 BOM을 붙인다.
- `hooks.ps1`은 `PSConsoleHostReadLine`을 감싸서 입력을 기다릴 때(`ready`)와 Enter를 눌렀을 때(`start`) 표시를 보낸다. 이때 `recorder.watching`이 참이다. zsh와 달리 빈칸으로 시작한 명령도 알려 주고, 저장만 하지 않는다(`hidden`).
- Ctrl+C를 무시하는 상태는 부모 프로그램에서 물려받는다. `launch`가 셸을 띄우기 직전에 푼다. 시험 도구로 앱을 띄우면 이 상태일 때가 많다.
- Claude Code는 터미널에 상태를 직접 알리는 규약(OSC 7501)도 쓴다. 윈도우에서는 ConPTY가 터미널의 대답을 버려서 쓸 수 없다(2.1.358로 확인).
- 가짜 터미널(ConPTY)은 셸이 끝나도 닫지 않으면 `Read`가 끝나지 않는다. 닫을 때는 남은 출력을 누가 읽을 때까지 멈출 수 있어서, `closeConsole`은 잠금을 푼 뒤에 닫는다.
- Wails 3.2.0의 윈도우판은 `/ [ ] = - ,`와 Enter가 든 메뉴 단축키를 알아듣지 못한다(누른 키를 `oem_2`, `return`으로 부른다). 그래서 메뉴를 만들지 않고 `keys.js`가 단축키를 받는다. 화면의 글은 맥의 단축키로 쓰고 `label`로 바꾼다.
- 제목 줄이 없다(`Frameless`). 창 단추와 두 번 눌러 최대화하기는 `frame.js`가, 끌어서 옮기기와 가장자리로 크기 바꾸기는 Wails가 한다. 탭 줄에 새로 넣는 단추는 `--wails-draggable: no-drag`여야 누를 수 있다(`#bar button`이면 된다). Wails의 `WebView2CompositionHosting`을 켜면 윈도우가 창 단추를 직접 다루지만, 웹 화면을 얹는 방법이 바뀌어 한글 입력을 다시 확인해야 해서 쓰지 않았다.
- `taskbar_windows.go`는 최대화한 창을 한 픽셀 줄인다. 화면을 빈틈없이 덮으면 자동으로 숨는 작업 표시줄이 올라오지 않을 수 있다.
- 윈도우의 Claude Code(2.1.358)는 복사할 때마다 PowerShell을 켠다. 그래서 Claude가 켜진 칸(`PaneState.Claude`)의 두 번, 세 번 누르기는 `terminal.js`의 `copyForClaude`가 가로채 xterm.js로 고른다. 대답을 기다리는 동안(`choosing`)에는 선택지를 누르는 것일 수 있어 가로채지 않는다. Claude Code가 고쳐지면 지운다. 복사를 시험할 때는 사용자의 클립보드를 바꾸지 않게 한다.
- 윈도우의 웹 화면은 크로미움이라 `hangul.js`를 쓰지 않는다.
- 서버를 띄울 때 `CREATE_NEW_PROCESS_GROUP`을 쓰지 않는다. Ctrl+C를 무시하는 설정이 셸이 켠 프로그램까지 내려간다.
- Ctrl+V는 `terminal.js`의 `shortcut`이 웹 화면의 붙여넣기에 맡긴다. xterm.js가 받으면 `^V`를 보내고 붙여넣기를 막는다.

### 서버와 클라이언트 (메인 프로젝트, level4)

- 실행 파일은 하나다. 클라이언트가 서버를 찾지 못하면 자기 자신을 `server <열> <행>`으로 다시 실행하고, `main.go`가 그것을 보고 서버로 돌린다. `detached`(맥은 `Setsid`)로 창에서 떼어 내고, `server.lock`을 `lock`(맥은 `flock`)으로 잠가 하나만 돌게 한다.
- 셸, 화면 합치기, Ctrl+B 해석, 검색은 모두 서버가 한다. 클라이언트는 키와 창 크기를 보내고 받은 그림을 그대로 출력한다. 주고받는 내용은 `message.go`의 `Request`와 `Reply`(gob)가 전부다.
- 지금 접속한 창은 `serve`의 지역 변수 `client`이고 그 반복문만 만진다. 다른 고루틴은 `joined`, `left`, `leave` 채널로 알린다. 새 창이 접속하면 이전 창은 끊긴다.
- Ctrl+B를 눌렀다는 상태는 `app`이 아니라 창마다 있는 `keyboard`에 둔다. 창이 바뀔 때 다음 창으로 넘어가면 안 되기 때문이다.

## 라이브러리

화면 표는 `charm.land/cvt`를 쓴다. 비슷한 `github.com/charmbracelet/x/vt`는 지원이 중단되고 cvt로 옮겨 갔으니 되돌리지 않는다. cvt는 `SetScrollbackSize(0)`을 무시한다. cvt 1.1.0은 앞 글자를 반복하라는 신호(REP)에서 영어가 아닌 글자를 잊어서, `pane/repeat.go`가 미리 풀어 쓴다.
