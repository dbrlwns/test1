# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

Go를 배우며 다중 터미널을 네 단계에 걸쳐 만드는 학습용 프로젝트다. `level0`은 Go 문법 교재이고, 나머지와 코드를 공유하지 않는다. `level1`~`level4`는 각각 따로 실행되는 완성본이고, 뒤 단계는 앞 단계를 복사해 기능을 더한 것이다. 코드 주석과 문서에서 말하는 "N단계"가 `levelN`이다.

| 폴더 | 더해진 것 |
|---|---|
| `level0` | Go 문법과 활용 25장. 장마다 폴더 하나에 설명과 실행 예제 |
| `level1` | 셸 하나를 PTY에 띄우고 진짜 터미널과 잇기 |
| `level2` | 화면을 둘로 나누고 칸 이동 |
| `level3` | 명령과 출력을 SQLite에 저장하고 검색 (zsh만) |
| `level4` | 서버와 클라이언트로 나눠, 창을 닫아도 셸 유지 |

## 명령

루트에는 `go.mod`가 없다. `level1`~`level4`의 모듈 이름이 모두 `multiterm`이라 `go.work`로도 묶을 수 없으니, 항상 단계 폴더 안에서 실행한다.

```bash
cd level4 && go run .
```

```bash
for d in level?; do (cd $d && echo "== $d" && gofmt -l . && go vet ./... && go build -o /dev/null ./...); done
```

테스트는 `level0`의 16, 23, 24, 25장에만 있고 `level1`~`level4`에는 아직 없다. 전체와 하나만 실행하는 방법이다.

```bash
cd level0 && go test -race ./...
```

```bash
cd level0 && go test -run 'TestSplit/세_칸' ./16_testing
```

- `level0`(22장), `level3`, `level4`는 `go-sqlite3` 때문에 cgo와 C 컴파일러가 필요하고, 첫 빌드가 느리다.

### 직접 실행해 확인할 때 (level1~4)

- 표준 입력이 터미널이 아니면 바로 끝난다. 자동으로 확인하려면 PTY 안에서 띄워야 한다.
- `level3`과 `level4`는 실제 기록 폴더 `~/Library/Application Support/multiterm/`을 쓴다. 시험할 때는 `HOME`을 임시 폴더로 바꿔 사용자의 기록과 서버를 건드리지 않게 한다. 소켓 경로는 macOS에서 103바이트를 넘을 수 없으니 임시 폴더 경로를 짧게 잡는다.
- `level4`의 서버는 창을 닫아도 **옛 코드로 계속 돈다.** 고친 코드를 보려면 두 칸을 모두 `exit`로 닫고 다시 실행한다. 서버의 오류는 기록 폴더의 `server.log`에 남는다.

## 여러 단계에 걸친 수정

- `record.go`, `history.go`, `search.go`, `hooks.zsh`, `go.mod`, `go.sum`은 `level3`과 `level4`에서 완전히 같다. 한쪽을 고치면 다른 쪽에도 똑같이 반영한다.
- `app.go`와 `pane.go`는 `level2`부터 이어져 내려온다. 공통 부분의 버그는 세 폴더를 모두 확인한다.
- 각 `README.md`는 초보자를 위한 한국어 설명서이고, 소스 코드를 그대로 인용한다. 코드를 고치면 인용한 부분과 설명도 맞춘다.
- 주석, 화면 문구, 오류 메시지는 한국어로 쓴다.

### level0

- 각 장의 `README.md`에 실린 코드와 실행 결과는 실제와 같다. 예제를 고치면 다시 실행해서 결과까지 맞춘다.
- 장마다 `level1`~`level4`의 함수와 파일을 예로 들고 링크한다. 그쪽의 이름을 바꾸면 `level0`에서도 찾아 고친다.
- `13_mutex/race`는 경쟁 상태를 보여 주려고 일부러 틀리게 만든 예제다. 고치지 않는다.

## 구조

### 그리기 (level2부터)

셸 출력은 화면에 바로 나가지 않는다.

`watch`(칸마다 고루틴 하나) → `pane.screen`(`cvt` 화면 표) → `requestDraw` → `changed` 채널 → 반복문 하나가 `frame()`을 불러 출력

- 반복문은 `level2`와 `level3`에서는 `main.go`의 `run`, `level4`에서는 `server.go`의 `serve`다. 그린 뒤 1/60초를 쉬어 쌓인 변화를 한 번에 그린다.
- `frame`은 `app.drawn`과 비교해 달라진 줄만 내보낸다. 배치나 화면 종류가 바뀌면 `drawn`을 `nil`로 만들어 전부 다시 그리게 한다.
- 창의 맨 아래 한 줄은 안내 줄이라 칸의 높이는 `rows-1`이다.
- `app.mu`가 칸 목록과 화면 표를 지킨다. PTY에 쓰기(`send`)와 DB 저장(`save`)은 멈출 수 있으므로 잠금을 푼 뒤에 한다.

### 명령 기록 (level3부터)

- `installHooks`가 `hooks.zsh`를 기록 폴더의 `zsh/.zshenv`로 놓고, `ZDOTDIR`로 zsh가 그것을 먼저 읽게 한다. 사용자의 설정 파일은 고치지 않는다. `hooks.zsh`는 `go:embed`라서 고치면 다시 빌드해야 한다.
- 훅은 명령의 시작과 끝을 `OSC 7717`로 알린다. 칸마다 다른 비밀값이 들어 있어, 출력에 섞인 가짜 표시는 `recorder.mark`가 무시한다. 표시의 모양을 바꾸려면 `hooks.zsh`와 `record.go`를 함께 고친다.
- 출력은 셸이 보낸 글자를 모으지 않고 화면 표에서 꺼낸다. 시작 위치는 `OSC 133;C` 표시인데, `clear`에 지워지지 않도록 일부러 명령을 입력한 줄에 남긴다.
- `clean`은 macOS의 풀어 쓴 한글(NFD)을 합친 모양(NFC)으로 바꾼다. 저장할 때와 찾을 때 모두 거쳐야 검색이 된다.
- `history.db`는 `level3`과 `level4`가 함께 쓰고, 옛 파일을 새 구조로 바꾸는 코드는 없다. 표의 열을 바꾸면 이미 있는 파일과 맞지 않게 된다.

### 서버와 클라이언트 (level4)

- 실행 파일은 하나다. 클라이언트가 서버를 찾지 못하면 자기 자신을 `server <열> <행>`으로 다시 실행한다. `Setsid`로 창에서 떼어 내고, `server.lock`의 `flock`으로 하나만 돌게 한다.
- 셸, 화면 합치기, Ctrl+B 해석, 검색은 모두 서버가 한다. 클라이언트는 키와 창 크기를 보내고 받은 그림을 그대로 출력한다. 주고받는 내용은 `message.go`의 `request`와 `reply`(gob)가 전부다.
- 지금 접속한 창은 `serve`의 지역 변수 `client`이고 그 반복문만 만진다. 다른 고루틴은 `joined`, `left`, `leave` 채널로 알린다. 새 창이 접속하면 이전 창은 끊긴다.
- Ctrl+B를 눌렀다는 상태는 `app`이 아니라 창마다 있는 `keyboard`에 둔다. 창이 바뀔 때 다음 창으로 넘어가면 안 되기 때문이다.

## 라이브러리

화면 표는 `charm.land/cvt`를 쓴다. 비슷한 `github.com/charmbracelet/x/vt`는 지원이 중단되고 cvt로 옮겨 갔으니 되돌리지 않는다. cvt는 `SetScrollbackSize(0)`을 무시한다.
