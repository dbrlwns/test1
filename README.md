# exGo

창을 닫아도 작업이 계속되는 다중 터미널이에요. 창 하나를 두 칸으로 나눠 쓰고, 지금까지 실행한 명령과 출력을 찾아볼 수 있어요.

```bash
cd ~/Desktop/exGo && go run .
```

| 키 | 하는 일 |
|---|---|
| Ctrl+B를 눌렀다 뗀 뒤 ← → | 칸 옮기기 |
| Ctrl+B를 눌렀다 뗀 뒤 `/` | 기록 검색 |
| Ctrl+B를 눌렀다 뗀 뒤 `D` | 화면만 닫기. 셸은 뒤에서 계속 돌아요 |
| 같은 명령을 다시 실행 | 이어서 보기 |
| `exit` 입력 | 그 칸 닫기. 두 칸을 다 닫으면 완전히 끝나요 |

지금은 [level4](level4/README.md)와 하는 일이 똑같아요. 여기에 새 기능을 하나씩 더해 가요. `level0`~`level4`는 공부용이라 그대로 두고, 이 프로그램과 코드를 나눠 쓰지 않아요.

## 폴더 구조

```
exGo/
├── main.go                  시작점. 화면 담당으로 돌지, 서버로 돌지 골라요
└── internal/
    ├── client/
    │   └── client.go        화면 담당. 키를 보내고, 받은 그림을 보여 줘요
    ├── server/
    │   ├── server.go        접속을 받고 그림을 보내요
    │   ├── app.go           키를 칸에 나눠 주고, 칸들을 한 화면으로 합쳐요
    │   └── search.go        검색 화면
    ├── pane/
    │   ├── pane.go          칸 하나. 셸과 그 화면 표
    │   ├── record.go        명령이 언제 시작하고 끝났는지 알아내요
    │   └── hooks.zsh        셸이 시작과 끝을 알려 주게 하는 스크립트
    ├── history/
    │   └── history.go       명령 기록을 SQLite에 저장하고 찾아요
    └── message/
        └── message.go       화면 담당과 서버가 주고받는 내용
```

"화면 표"는 칸의 몇 번째 줄, 몇 번째 자리에 어떤 글자가 있는지 적어 둔 표예요.

`internal`은 Go가 정해 둔 폴더 이름이에요. 이 안의 코드는 다른 프로젝트에서 가져다 쓸 수 없어요. 그래서 다른 사람 걱정 없이 마음껏 고칠 수 있어요.

### 누가 누구를 쓰나

화살표는 "가져다 쓴다(`import`)"는 뜻이에요.

```
main ─┬─→ client ───→ message
      │
      └─→ server ─┬─→ message
                  ├─→ history
                  └─→ pane ─┬─→ history
                            └─→ message
```

화살표는 늘 한 방향이에요. 두 폴더가 서로를 `import`하면 Go는 빌드해 주지 않아요. 예를 들어 `pane`이 `server`를 부르고 싶어지면, 그 코드는 `server`에 있어야 한다는 신호예요.

## 키 하나가 지나가는 길

`ls`를 치고 Enter를 누르면 이렇게 움직여요.

| 순서 | 어디에서 | 하는 일 |
|---|---|---|
| 1 | `client`의 `show` | 키를 읽어 `message.Request`에 담아 보내요 |
| 2 | `server`의 `listen`, `press` | Ctrl+B 단축키면 여기서 처리하고, 아니면 선택된 칸에 넘겨요 |
| 3 | `pane`의 `Write` | 셸에 넣어요 |
| 4 | `server`의 `watch` | 셸의 출력을 `Read`로 읽고, `Update`로 화면 표에 적어요 |
| 5 | `history`의 `Save` | 끝난 명령이 있으면 저장해요 |
| 6 | `server`의 `serve`, `frame` | 칸들을 한 화면으로 합쳐 `message.Reply`에 담아 보내요 |
| 7 | `client`의 `show` | 받은 그림을 내 터미널에 써요 |

## 새 기능은 어디에 넣나

| 하고 싶은 일 | 볼 곳 |
|---|---|
| 단축키 더하기 | `server/app.go`의 `command` |
| 칸의 개수와 배치 바꾸기 | `server/app.go`의 `newApp`, `split`, `layout`, `frame` |
| 안내 줄의 글자 바꾸기 | `server/app.go`의 `label` |
| 검색 화면 바꾸기 | `server/search.go` |
| 저장하는 내용 바꾸기 | `history/history.go` |
| 화면 담당과 서버가 새로운 것을 주고받기 | `message/message.go`의 `Request`, `Reply` |

## 코드를 고친 뒤에는

서버는 **처음 실행했을 때의 코드**로 계속 돌아요. 고친 코드를 보려면 두 칸에서 모두 `exit`를 입력해 서버를 끝낸 다음 다시 실행하세요.

실행하기 전에 실수가 없는지 먼저 확인할 수도 있어요. 아무 말도 안 나오면 괜찮은 거예요.

```bash
cd ~/Desktop/exGo && go vet ./...
```

`go run .` 대신 `go build`를 하면 `exgo`라는 실행 파일이 생겨요. 이 파일은 git에 올라가지 않게 해 뒀어요(`.gitignore`).

## level4와 달라진 점

**다른 폴더에서 쓰는 이름은 대문자로 시작해요.** Go의 규칙이에요. 앞에 폴더 이름이 붙으니까 이름은 짧아졌어요. 자세한 내용은 [level0의 10장](level0/10_packages/README.md)에 있어요.

| level4 | 여기 |
|---|---|
| `runClient`, `runServer` | `client.Run`, `server.Run` |
| `newPane` | `pane.New` |
| `openHistory`, `command` | `history.Open`, `history.Command` |
| `request`, `reply`, `link` | `message.Request`, `message.Reply`, `message.Link` |

**셸과 주고받는 일은 `pane`이 맡아요.** level4의 `app`은 칸에 들어 있는 가짜 터미널을 직접 읽고 썼어요. 여기서는 `pane`의 `Read`, `Write`, `Update`를 불러요.

**파일을 두는 곳이 달라요.** 기록과 접속 통로는 `~/Library/Application Support/exgo/`에 있어요. level4 서버가 뒤에서 돌고 있어도 서로 만나지 않고, 기록도 따로 쌓여요.

## 원리가 궁금하면

| 궁금한 것 | 설명서 |
|---|---|
| Go 문법 | [level0](level0/README.md) |
| 셸과 가짜 터미널 | [level1](level1/README.md) |
| 화면 표, 칸을 합쳐 그리기 | [level2](level2/README.md) |
| 명령 기록과 검색 | [level3](level3/README.md) |
| 화면 담당과 서버 | [level4](level4/README.md) |
