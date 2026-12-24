# 3단계: 명령과 출력을 SQLite에 저장하고 검색하기

실행한 명령과 그 출력을 자동으로 저장하고, 나중에 찾아보는 단계예요. 터미널에 DB가 붙는 단계이기도 해요.

```bash
cd ~/Desktop/exGo/level3 && go run .
```

SQLite를 함께 빌드하기 때문에 처음 실행할 때는 시간이 조금 걸려요. 두 번째부터는 빨라요.

| 키 | 하는 일 |
|---|---|
| Ctrl+B를 눌렀다 뗀 뒤 ← 또는 → | 칸 이동 |
| Ctrl+B를 눌렀다 뗀 뒤 `/` | 기록 검색 열기 |
| `exit` 입력 | 그 칸 닫기 |

검색 화면에서는 이렇게 써요.

| 키 | 하는 일 |
|---|---|
| 글자 입력 | 입력하는 대로 바로 찾아요. 명령과 출력 양쪽에서 찾아요 |
| ↑ ↓ PageUp PageDown | 고르기, 출력을 볼 때는 넘기기 |
| Enter | 고른 명령의 출력 보기 |
| Esc | 출력에서 목록으로, 목록에서 원래 화면으로 |

[2단계](../level2/README.md)의 내용을 안다고 보고 설명해요.

## 가장 큰 문제: 어디까지가 명령 하나일까?

우리 프로그램이 셸에서 받는 건 **끝없이 이어지는 글자**뿐이에요.

```
$ ls
main.go  go.mod
$ date
Thu Dec 24 21:00:00 KST 2026
$
```

사람 눈에는 명령 두 개가 보이지만, 프로그램은 어디서 명령이 시작되고 끝났는지 몰라요. 성공했는지 실패했는지도 화면에는 안 나와요.

그래서 **셸이 직접 알려 주게** 해요. zsh에는 "명령을 실행하기 직전"과 "명령이 끝난 직후"에 함수를 불러 주는 기능이 있어요. 거기에 우리 함수를 걸어서, 화면에는 안 보이는 표시를 끼워 넣어요.

```
[시작 표시: ls, 폴더] main.go  go.mod [끝 표시: 종료 코드 0]
```

이제 두 표시 사이가 `ls`의 출력이라는 걸 알 수 있어요.

## 먼저 알아둘 말

| 말 | 뜻 |
|---|---|
| SQLite | 파일 하나로 된 데이터베이스예요. 따로 서버를 띄우지 않아도 돼요. |
| SQL | 데이터베이스에 "저장해 줘", "찾아 줘"라고 말하는 언어예요. |
| 종료 코드 | 명령이 끝나면서 남기는 숫자예요. 0이면 성공, 나머지는 실패예요. |
| 훅 | 정해진 순간에 불리도록 걸어 두는 함수예요. |
| OSC | 터미널에 보내는, 화면에는 보이지 않는 쪽지예요. `\x1b]번호;내용` 모양이에요. 창 제목을 바꿀 때도 이걸 써요. |
| 스크롤백 | 화면 위로 밀려나서 안 보이는 줄들이에요. |

## 구조

2단계의 세 파일은 거의 그대로이고, 네 파일이 늘었어요.

| 파일 | 맡은 일 | |
|---|---|---|
| `main.go` | 진짜 터미널을 빌리고 돌려줘요 | 그대로 |
| `app.go` | 키를 나눠 주고 화면을 합쳐요 | 저장과 검색 연결을 추가 |
| `pane.go` | 칸 하나 | 기록 담당을 추가 |
| `hooks.zsh` | zsh 안에서 시작 표시와 끝 표시를 보내요 | 새 파일 |
| `record.go` | 표시를 받아 명령과 출력을 잘라 내요 | 새 파일 |
| `history.go` | SQLite에 저장하고 찾아요 | 새 파일 |
| `search.go` | 검색 화면을 그리고 키를 처리해요 | 새 파일 |

저장과 검색은 서로 반대 방향으로 흘러요.

```
저장   hooks.zsh ──→ record.go ──→ app.go ──→ history.go ──→ history.db
검색   history.db ──→ history.go ──→ search.go ──→ app.go ──→ 화면
```

### 저장되는 표

`history.db` 안에는 `commands`라는 표 하나가 있어요. 명령 하나가 한 줄이에요.

| 열 | 내용 | 예 |
|---|---|---|
| `id` | 번호. 나중 것일수록 커요 | 12 |
| `text` | 입력한 명령 | `ls` |
| `directory` | 실행한 폴더 | `/Users/me/Desktop` |
| `started_at` | 시작한 시각. 1970년부터 센 초예요 | 1798113600 |
| `exit_code` | 종료 코드 | 0 |
| `output` | 출력 | `main.go  go.mod` |

## 동작

### `ls`를 실행하면 저장되기까지

1. Enter를 치면 zsh가 명령을 실행하기 직전에 `_multiterm_start`를 불러요.
2. 이 함수가 시작 표시를 PTY로 보내요. 명령과 폴더가 들어 있어요.
3. `watch`가 읽어서 화면 표에 적어요. 화면 표는 표시를 만나면 화면에 그리지 않고 `recorder`의 `mark`를 불러요. `mark`는 "지금 `ls`가 실행 중"이라고 적어 둬요.
4. `ls`의 출력이 평소처럼 화면 표에 쌓여요.
5. 명령이 끝나면 zsh가 `_multiterm_end`를 불러요. 종료 코드가 담긴 끝 표시가 와요.
6. `mark`가 화면 표에서 출력 부분을 꺼내 `finished`에 넣어요.
7. `watch`가 `finished`를 가져다가 `history.save`로 저장해요.

### Ctrl+B `/`를 누르면

1. `command`가 `newSearch`로 검색 화면을 만들어 `a.search`에 넣어요.
2. `a.search`가 있는 동안 `frame`은 칸들 대신 검색 화면을 그리고, 키도 셸이 아니라 검색 화면으로 가요.
3. 글자를 칠 때마다 `find`가 DB에서 다시 찾아요.
4. Esc로 닫으면 `a.search`가 비워지고 칸들이 다시 보여요.

검색하는 동안에도 셸은 멈추지 않아요. `watch`가 계속 화면 표에 적고 있어서, 닫으면 그사이의 출력이 다 나와 있어요.

## 코드 흐름

### 1. 사용자 설정을 건드리지 않고 훅을 걸어요

훅을 거는 쉬운 방법은 `~/.zshrc`를 고치는 거예요. 하지만 남의 설정 파일을 고치는 프로그램은 불안하죠. 그래서 환경 변수 `ZDOTDIR`을 이용해요. zsh는 이 변수가 가리키는 폴더에서 설정 파일을 찾아요.

1. `installHooks`가 `hooks.zsh`의 내용을 우리 폴더에 `.zshenv`라는 이름으로 놓아요.
2. 셸을 띄울 때 `ZDOTDIR`을 그 폴더로 정해요.
3. zsh가 우리 `.zshenv`를 읽고 훅을 걸어요.
4. 그 파일이 `ZDOTDIR`을 원래대로 돌려놓고, 사용자의 `.zshenv`를 읽어요.
5. 그 뒤로 zsh는 평소처럼 `~/.zshrc`를 읽어요.

`hooks.zsh`는 `//go:embed`로 프로그램 안에 들어가 있어요. 그래서 빌드한 파일 하나만 옮겨도 돌아가요.

### 2. 표시를 보내요

```zsh
preexec_functions+=(_multiterm_start)
precmd_functions=(_multiterm_end $precmd_functions)
```

`preexec`는 명령 직전, `precmd`는 명령이 끝나고 프롬프트가 나오기 직전이에요. 실제로 나가는 표시는 이런 모양이에요.

```
7717;비밀값;start;bHM=;L1VzZXJz...
7717;비밀값;end;0
```

`bHM=`은 `ls`를 base64로 바꾼 거예요. 명령에 `;`이나 줄바꿈이 있어도 표시의 모양이 깨지지 않게 하려고 바꿔 보내요. 7717은 다른 프로그램과 겹치지 않게 고른 번호예요.

### 3. 표시를 받아요

```go
	fields := strings.Split(string(data), ";")
	if len(fields) < 4 || fields[1] != r.secret {
		return true
	}
```

**비밀값**이 맞지 않으면 무시해요. 표시도 결국 글자라서, 인터넷에서 받은 파일을 `cat`으로 열었을 때 그 안에 가짜 표시가 들어 있을 수도 있어요. 칸마다 무작위로 만든 값을 그 칸의 셸에만 알려 줘서 가짜를 걸러요.

### 4. 출력을 잘라 내요

```go
	start := -r.screen.ScrollbackLen() // 출력이 너무 길어 표시가 사라졌으면, 남아 있는 맨 위부터
	if marks := r.screen.Marks(cvt.OutputStart); len(marks) > 0 {
		start = marks[len(marks)-1] + 1
	}
	cursor := r.screen.CursorPosition()
```

시작 표시를 보낼 때, 명령을 입력한 줄에 "여기부터 출력"이라는 책갈피도 함께 남겨요. 책갈피 다음 줄부터 커서까지가 출력이에요.

셸이 보낸 글자를 그대로 모으지 않고 **화면 표에서 꺼내는** 이유가 있어요. 진행률 막대는 같은 줄을 수백 번 덮어써요. 그대로 모으면 `1% 2% 3% ...`가 모두 저장되지만, 화면 표에는 마지막 모습만 남아 있어요. 색을 바꾸는 신호도 섞이지 않아요.

### 5. 저장해요

```go
		a.mu.Lock()
		p.screen.Write(buf[:n])
		var finished []command
		if p.recorder != nil {
			finished, p.recorder.finished = p.recorder.finished, nil
		}
		a.mu.Unlock()
		a.save(finished) // 저장하는 동안 화면이 멈추지 않도록 잠금을 푼 뒤에 한다.
```

잠근 채로 `finished`를 꺼내 오고, 파일에 쓰는 느린 일은 잠금을 푼 뒤에 해요.

```go
	_, err := h.db.Exec(
		`INSERT INTO commands (text, directory, started_at, exit_code, output) VALUES (?, ?, ?, ?, ?)`,
		clean(c.text), clean(c.directory), c.startedAt.Unix(), c.exitCode, clean(c.output))
```

`?` 자리에 값이 차례로 들어가요. 글자를 직접 이어 붙여 SQL을 만들면, 명령에 따옴표가 들어 있을 때 깨지거나 엉뚱한 SQL이 실행될 수 있어요. DB를 쓸 때는 항상 `?`를 쓰세요.

저장에 실패하면 안내 줄에 이유가 나와요.

### 6. 찾아요

```go
	rows, err := h.db.Query(`SELECT id, text, directory, started_at, exit_code FROM commands
		WHERE text LIKE ? ESCAPE '\' OR output LIKE ? ESCAPE '\'
		ORDER BY id DESC LIMIT 200`, pattern, pattern)
```

풀어 읽으면 이래요. "`commands` 표에서, 명령이나 출력에 이 글자가 들어 있는 것을, 최근 것부터, 200개까지 줘."

`LIKE '%글자%'`에서 `%`는 "아무 글자나 여러 개"라는 뜻이에요. 그래서 앞뒤에 `%`를 붙이면 어디에 들어 있든 찾아요. 사용자가 친 `%`는 글자 그대로 찾도록 앞에 `\`를 붙여 줘요.

목록에는 출력이 필요 없어서 여기서는 읽지 않아요. Enter를 쳤을 때 `history.output`이 하나만 따로 읽어요.

## 왜 이렇게 만들었나

**한글을 왜 바꿔서 저장하나요?** macOS의 파일 이름은 `단`을 `ㄷㅏㄴ`처럼 풀어서 저장할 때가 있어요. 눈에는 똑같아 보이지만 컴퓨터에게는 다른 글자예요. `clean`이 저장할 때와 찾을 때 모두 합친 모양으로 바꿔서 서로 맞춰요.

**책갈피를 왜 한 줄 위에 남기나요?** 출력이 시작되는 빈 줄에 남기면, `clear`처럼 화면을 지우는 명령이 책갈피까지 지울 수 있어요. 그러면 더 오래된 책갈피를 찾게 되어 앞 명령의 출력까지 딸려 와요.

**스크롤백을 왜 2,000줄로 정했나요?** 저장할 출력은 화면 표에 남아 있어야 꺼낼 수 있어요. 많이 남기면 긴 출력도 저장되지만 칸마다 메모리를 더 써요. `record.go`의 `recordedLines`로 바꿀 수 있어요.

**창을 두 개 켜도 괜찮나요?** 괜찮아요. SQLite를 WAL 모드로 열고, 다른 창이 쓰는 중이면 최대 5초를 기다리게 했어요.

## 기록과 개인정보

- 기록은 `~/Library/Application Support/multiterm/history.db`에 있어요. 4단계와 같이 써요.
- **암호화하지 않아요.** 폴더는 내 계정만 열 수 있지만, 비밀번호가 들어간 명령도 그대로 저장돼요.
- 남기기 싫은 명령은 **앞에 빈칸을 하나** 넣고 실행하세요.
- 전부 지우려면 프로그램을 끄고, 그 폴더에서 `history.db`로 시작하는 파일들을 지우세요.

## 직접 해보기

**DB를 직접 열어 보기.** macOS에는 `sqlite3` 명령이 들어 있어요. 최근 기록 5개를 봐요.

```bash
sqlite3 ~/Library/Application\ Support/multiterm/history.db "SELECT id, exit_code, text FROM commands ORDER BY id DESC LIMIT 5"
```

**실패한 명령만 찾기.** 위 명령의 `ORDER BY` 앞에 `WHERE exit_code != 0`을 넣어 보세요.

**기록되지 않는지 확인하기.** `echo 하나`와, 앞에 빈칸을 넣은 ` echo 둘`을 실행하고 검색해 보세요. `하나`만 나와요.

**진행률 확인하기.** 아래 명령을 실행하고 저장된 출력을 보세요. 숫자 다섯 개를 출력했지만 마지막 하나만 남아 있어요.

```bash
for i in 1 2 3 4 5; do printf "\r$i"; sleep 0.2; done; echo
```

## 한계와 다음 단계

- zsh에서만 기록해요. 다른 셸은 그대로 쓸 수 있지만 기록이 남지 않고, 안내 줄에 표시돼요.
- 끝난 명령만 저장해요. 실행 중에 칸이 닫히면 그 명령은 남지 않아요.
- `vim`이나 `less`처럼 별도의 화면을 쓰는 프로그램의 내용은 저장되지 않아요.
- 찾을 때마다 기록을 처음부터 훑어요. 기록이 아주 많아지면 느려질 수 있어요.
- 창을 닫으면 실행 중이던 작업도 함께 꺼져요.

마지막 문제는 [4단계](../level4/README.md)에서 풀어요.
