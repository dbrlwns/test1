# exGo

창을 닫아도 작업이 계속되는 다중 터미널이에요. 창 하나를 여러 칸으로 나눠 쓰고, 지금까지 실행한 명령과 출력, Claude와 나눈 대화를 찾아볼 수 있어요.

```bash
cd ~/Desktop/exGo && go run .
```

| 키 | 하는 일 |
|---|---|
| Ctrl+B를 눌렀다 뗀 뒤 `N` | 새 칸 만들기 |
| Ctrl+B를 눌렀다 뗀 뒤 `W` | 지금 칸 닫기. 실행 중인 명령이 있으면 먼저 물어봐요 |
| Ctrl+B를 눌렀다 뗀 뒤 ← → | 칸 옮기기 |
| Ctrl+B를 눌렀다 뗀 뒤 `R` | 칸 크기 조절. → 넓게, ← 좁게, `=` 모두 똑같이, Enter 끝내기 |
| Ctrl+B를 눌렀다 뗀 뒤 `P` | 지금 칸의 시크릿 모드 켜고 끄기. 켠 동안에는 기록하지 않아요 |
| Ctrl+B를 눌렀다 뗀 뒤 `/` | 기록 검색. 목록에서 Ctrl+D를 누르면 지울 수 있어요 |
| Ctrl+B를 눌렀다 뗀 뒤 `D` | 화면만 닫기. 셸은 뒤에서 계속 돌아요 |
| 같은 명령을 다시 실행 | 이어서 보기 |
| `exit` 입력 | 이것도 지금 칸 닫기. 칸을 모두 닫으면 완전히 끝나요 |

Ctrl+B를 누르면 맨 아랫줄에 다음에 누를 수 있는 키가 나와요. 방향키는 **꼭 Ctrl에서 손을 떼고** 누르세요. Ctrl을 누른 채로 ← →를 누르면 맥이 바탕화면을 옮기는 단축키로 알아들어서, 이 프로그램까지 오지 않아요. 나머지 키는 Ctrl을 누르고 있어도 돼요. 한글 입력 상태에서 `N`이나 `W`가 바로 안 먹으면 Ctrl을 누른 채로 눌러 보세요.

아랫줄이 바뀌지 않으면 Ctrl+B가 이 프로그램에 도착하지 않은 거예요. herdr나 tmux 안에서 실행하면 그 프로그램이 Ctrl+B를 먼저 가져가니, 새 터미널 창에서 바로 실행하세요.

[level4](level4/README.md)에서 시작해서 새 기능을 하나씩 더해 가요. `level0`~`level4`는 공부용이라 그대로 두고, 이 프로그램과 코드를 나눠 쓰지 않아요. 기능마다 왜 그렇게 만들었고 어디에서 실패했는지는 [history.md](history.md)에, 앞으로 무엇을 만들지는 [spec.md](spec.md)에 적어 둬요.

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
    │   ├── app_test.go      app.go의 테스트
    │   └── search.go        검색 화면
    ├── pane/
    │   ├── pane.go          칸 하나. 셸과 그 화면 표
    │   ├── record.go        명령이 언제 시작하고 끝났는지 알아내요
    │   └── hooks.zsh        셸이 시작과 끝을 알려 주게 하는 스크립트
    ├── claude/
    │   ├── claude.go        칸에서 켠 Claude와 나눈 대화를 서버에 알려요
    │   └── claude_test.go   claude 폴더의 테스트
    ├── history/
    │   ├── history.go       세션, 명령, 대화를 SQLite에 저장하고 찾아요
    │   ├── history_test.go  history 폴더의 테스트
    │   └── schema.go        기록 표의 구조. 옛 파일을 새 구조로 바꿔요
    └── message/
        └── message.go       화면 담당과 서버가 주고받는 내용
```

"화면 표"는 칸의 몇 번째 줄, 몇 번째 자리에 어떤 글자가 있는지 적어 둔 표예요.

`internal`은 Go가 정해 둔 폴더 이름이에요. 이 안의 코드는 다른 프로젝트에서 가져다 쓸 수 없어요. 그래서 다른 사람 걱정 없이 마음껏 고칠 수 있어요.

### 누가 누구를 쓰나

화살표는 "가져다 쓴다(`import`)"는 뜻이에요.

```
main ─┬─→ client ───→ message
      ├─→ claude ───→ message
      │
      └─→ server ─┬─→ message
                  ├─→ claude ───→ message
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
| 5 | `history`의 `Save` | 시작했거나 끝난 명령이 있으면 저장해요 |
| 6 | `server`의 `serve`, `frame` | 칸들을 한 화면으로 합쳐 `message.Reply`에 담아 보내요 |
| 7 | `client`의 `show` | 받은 그림을 내 터미널에 써요 |

## 새 칸이 생기는 과정

Ctrl+B 다음에 `N`을 누르면 `server/app.go`가 이렇게 움직여요.

1. `press`가 Ctrl+B 다음에 온 `N`을 `command`에 넘기고, `command`가 `addPane`을 불러요.
2. `addPane`은 칸이 하나 늘었을 때의 너비를 `split`으로 먼저 계산해요. 크기를 바꿔 둔 칸들은 그 비율을 지켜요. 그러다 한 칸이라도 10글자보다 좁아지면 모두 똑같이 나눠 보고, 그래도 좁으면 만들지 않고 맨 아랫줄에 이유를 보여 줘요.
3. `pane.New`로 셸을 띄우고, 선택된 칸의 바로 오른쪽에 끼워 넣어요. 이제 새 칸이 선택된 칸이에요.
4. `layout`이 모든 칸의 자리와 크기를 다시 맞춰요.
5. `go a.watch(p)`로 새 칸의 출력을 읽는 고루틴을 띄워요. 고루틴은 칸마다 하나씩 있어요.

새 칸의 셸은 이 프로그램을 처음 실행한 폴더에서 시작해요. 다른 칸에서 `cd`로 옮겨 간 폴더는 따라가지 않아요.

## 칸이 닫히는 과정

Ctrl+B 다음에 `W`를 누르면 이렇게 움직여요.

1. `command`가 `closePane`을 불러요. 명령이 실행 중이면 닫지 않고 맨 아랫줄에 알려 줘요. 이때는 Ctrl+B `W`를 한 번 더 눌러야 닫혀요.
2. `pane`의 `Hangup`이 셸에 "터미널이 닫혔다"는 신호를 보내요. 터미널 창을 그냥 닫았을 때 셸이 받는 신호와 같아요. 셸은 실행 중이던 명령과 함께 끝나요.
3. 그 칸의 출력을 읽던 `watch`가 셸이 끝난 것을 알고, 끝나지 않은 명령과 세션의 끝을 저장한 뒤 `remove`를 불러요.
4. `remove`가 칸을 빼고, `layout`이 남은 칸을 넓혀요. 선택은 왼쪽 칸으로 가니까, 새 칸을 만들기 전에 있던 칸으로 돌아와요.

`exit`를 입력하면 셸이 스스로 끝나고, 그 뒤는 3번부터 똑같아요.

명령이 실행 중인지는 명령을 기록하면서 알게 돼요. 그래서 기록하지 않는 명령(zsh가 아니거나 빈칸으로 시작한 명령)은 묻지 않고 바로 닫혀요.

## 칸 크기가 바뀌는 과정

Ctrl+B 다음에 `R`을 누르면 방향키가 셸로 가지 않고 크기를 바꿔요. Ctrl+B를 다시 누르지 않고 이어서 누를 수 있어요.

1. `resizeKey`가 방향키를 받아 `widen`을 불러요. 한 번에 두 글자씩 바뀌어요.
2. `widen`은 선택된 칸을 넓히고 오른쪽 칸을 좁혀요. 오른쪽에 내줄 칸이 없으면 왼쪽 칸이 내줘요. 어느 칸도 10글자보다 좁아지지 않아요.
3. 바뀐 너비를 칸마다 몫(`Share`)으로 적어 둬요. 창 크기가 바뀌면 `split`이 이 비율대로 다시 나눠요.

Enter나 Esc를 누르면 끝나요. 다른 키를 누르면 조절이 끝나고, 그 키는 셸로 들어가요.

## 기록이 저장되는 과정

칸 하나가 열려서 닫힐 때까지가 세션 하나예요. 명령마다 세션 번호를 함께 적어서, 어느 칸에서 실행했는지 알 수 있어요.

1. 칸이 열리면 `watch`가 `SaveSession`으로 세션을 저장해요.
2. 명령을 시작하면 `Save`로 바로 저장해요. 이때는 검색 화면에 "실행 중"으로 나와요.
3. 명령이 끝나면 같은 기록에 종료 코드와 출력을 채워요. 끝나기 전에 칸을 닫으면 그때까지의 출력을 적고, "중단됨"으로 보여 줘요.
4. 칸이 닫히면 세션이 끝난 시각을 적어요.

서버가 갑자기 꺼지면 3번과 4번을 하지 못해요. 다음에 서버가 켜질 때 `CloseLeftovers`가 "중단됨"으로 정리해요.

세션이 없던 때의 기록 파일은 처음 열 때 새 구조로 바꿔요. 바꾸기 전의 파일은 같은 폴더에 `history-v0.db`로 남겨 둬요. 옛 명령은 어느 칸에서 실행했는지 알 수 없어서 세션 번호가 비어 있어요.

## Claude와 나눈 대화가 저장되는 과정

Claude Code에는 정해진 순간에 다른 프로그램을 불러 주는 "훅"이 있어요. exGo는 질문을 보냈을 때와 답변이 끝났을 때 두 가지를 받아요.

1. 서버가 켜질 때 `claude`의 `Install`이 기록 폴더에 훅 설정(`claude.json`)과 훅이 부를 프로그램(`exgo-hook`)을 놓아요. `exgo-hook`은 exGo를 복사한 거예요.
2. 칸에서 `claude`를 입력하면 `hooks.zsh`가 이 설정을 더해서 실행해요. 내 Claude 설정 파일은 고치지 않아요.
3. 질문하거나 답변이 끝나면 Claude Code가 `exgo-hook`을 부르고, `Hook`이 그 내용을 서버에 보내요.
4. 서버의 `saveClaude`가 어느 칸에서 왔는지 찾아서, 그 칸의 세션으로 저장해요.

이런 대화는 저장하지 않아요.

- zsh가 아닌 셸에서 켠 Claude
- 시크릿 모드인 칸에서 묻거나 답한 대화
- 빈칸을 먼저 치고 ` claude`로 켠 Claude
- `--settings`를 직접 넘긴 Claude. Claude Code가 설정을 하나만 받아서, 내가 넘긴 것을 따라요.
- `/Users/…/claude`처럼 경로로 켰거나, 다른 스크립트가 켠 Claude

답변은 마지막에 정리한 글만 저장해요. 도중에 쓴 글과 도구를 쓴 내용은 저장하지 않아요. 저장하지 못한 이유는 기록 폴더의 `server.log`에 남아요.

## 기록 검색 화면

`Ctrl+B /`를 누르면 열려요. 글자를 입력하면 명령, 출력, 질문, 답변에서 찾아요.

| 키 | 하는 일 |
|---|---|
| Tab | 전체 → 명령만 → 대화만 → 세션별 순서로 바꿔 보기 |
| Enter | 고른 기록의 출력이나 답변 읽기. 세션이면 그 안으로 들어가기 |
| Ctrl+S | 고른 기록의 앞뒤 보기. 그 칸에서 한 일을 순서대로 보여 줘요 |
| Ctrl+D | 지우기. 먼저 물어봐요 |
| Esc | 뒤로 가기. 목록에서 누르면 닫혀요 |

오른쪽 위에는 기록 파일이 차지하는 크기가 나와요. 세션을 구분하기 전에 저장한 옛 기록은 세션별 화면에 나오지 않아요.

목록은 최근 200개까지, 세션 안에서는 2000개까지 보여 줘요. 더 오래된 것은 글자를 입력해서 찾으세요.

## 시크릿 모드와 기록 지우기

**시크릿 모드**는 앞으로 할 일을 저장하지 않게 해요. 칸마다 따로 켜고, 켠 칸의 아랫줄에는 "시크릿"이라고 나와요. `toggleSecret`이 켜고 꺼요.

- 켜기 전에 시작한 명령은 켜기 전까지의 출력만 저장해요.
- 켠 동안 시작한 명령이나 질문은, 끝나기 전에 시크릿 모드를 꺼도 저장하지 않아요.
- exGo의 기록만 막아요. Claude Code와 zsh가 따로 남기는 기록은 그대로예요.

**지우기**는 이미 저장한 것을 없애요. 검색 화면에서 Ctrl+D를 누르면 하나만 지울지, 그 칸에서 한 일을 모두 지울지 물어봐요. `history`의 `Delete`와 `DeleteSession`이 지워요.

SQLite는 보통 지운 글자를 파일 안에 그대로 남겨 두고 "빈자리"라고만 적어요. exGo는 그 자리를 0으로 덮어써서, 파일을 뒤져도 나오지 않게 해요. 옛 기록이면 사본(`history-v0.db`)에서도 지워요.

## 새 기능은 어디에 넣나

| 하고 싶은 일 | 볼 곳 |
|---|---|
| 단축키 더하기 | `server/app.go`의 `command` |
| 칸을 만들고 없애기 | `server/app.go`의 `addPane`, `closePane`, `remove` |
| 칸의 배치 바꾸기 | `server/app.go`의 `split`, `layout`, `frame` |
| 칸의 크기 조절 바꾸기 | `server/app.go`의 `resizeKey`, `widen`, `equalize` |
| 안내 줄의 글자 바꾸기 | `server/app.go`의 `label`, `commandGuide`, `resizeGuide` |
| 검색 화면 바꾸기 | `server/search.go`. 찾는 방법은 `history/history.go`의 `Find`, `Sessions` |
| Claude에게서 받는 소식 바꾸기 | `claude/claude.go`의 `Install`, `parse`, `server/app.go`의 `saveClaude` |
| 저장하지 않을 때를 바꾸기 | `pane/pane.go`의 `SetPrivate`, `pane/record.go`의 `mark`, `server/app.go`의 `saveClaude` |
| 저장하는 내용 바꾸기 | `history/history.go`, 표의 구조는 `history/schema.go` |
| 화면 담당과 서버가 새로운 것을 주고받기 | `message/message.go`의 `Request`, `Reply` |

## 코드를 고친 뒤에는

서버는 **처음 실행했을 때의 코드**로 계속 돌아요. 고친 코드를 보려면 칸을 모두 닫아 서버를 끝낸 다음 다시 실행하세요.

실행하기 전에 테스트로 먼저 확인할 수도 있어요. `FAIL`이 없으면 괜찮은 거예요. `no test files`는 그 폴더에 아직 테스트가 없다는 뜻이에요.

```bash
cd ~/Desktop/exGo && go test ./...
```

`go run .` 대신 `go build`를 하면 `exgo`라는 실행 파일이 생겨요. 이 파일은 git에 올라가지 않게 해 뒀어요(`.gitignore`).

## level4와 달라진 점

**칸을 더 만들고, 단축키로 닫고, 크기를 바꿀 수 있어요.** level4는 칸 두 개로 시작하고, `exit`로만 닫고, 너비가 늘 똑같아요.

**Ctrl+B를 누르면 다음에 누를 키를 알려 줘요.** level4는 아무 표시 없이 다음 키를 기다려요.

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


add to
- 메모장 기능 