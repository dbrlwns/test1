# 25장. 작은 프로젝트: 채팅 서버

여러 명이 접속해서 이야기하는 서버예요. 고루틴과 채널(11~12장)로 여러 사람을 한꺼번에 다뤄요. `level4`의 서버와 구조가 비슷해서, 이걸 이해하면 `level4`가 훨씬 쉬워져요.

## 써 보기

터미널 창 세 개가 필요해요. 첫 번째 창에서 서버를 켜요.

```bash
cd ~/Desktop/exGo/level0 && go run ./25_chat server
```

두 번째와 세 번째 창에서 이름을 정해 들어가요.

```bash
cd ~/Desktop/exGo/level0 && go run ./25_chat 민수
```

```bash
cd ~/Desktop/exGo/level0 && go run ./25_chat 지영
```

글을 쓰고 Enter를 누르면 상대 창에 나와요. 나갈 때는 Ctrl+D, 서버를 끌 때는 Ctrl+C를 누르세요. 내 컴퓨터 안에서만 접속할 수 있어요.

민수의 창에는 이렇게 나와요. `안녕하세요`는 민수가 직접 친 글이에요.

```text
* 어서 오세요, 민수님. 지금 1명이 있어요
* 지영님이 들어왔어요
안녕하세요
지영: 반가워요
* 지영님이 나갔어요
* 연결이 끝났어요
```

## 구조

| 파일 | 맡은 일 |
|---|---|
| `main.go` | 서버로 돌지, 들어갈지 골라요 |
| `server.go` | 사람들의 접속을 받고 말을 전해요 |
| `client.go` | 키보드와 화면을 서버에 이어요 |
| `chat_test.go` | 두 사람이 이야기하는 상황을 만들어 확인해요 |

### 서버 안의 고루틴

| 고루틴 | 개수 | 하는 일 |
|---|---|---|
| `serve` | 1 | 새 접속을 기다려요 |
| `listen` | 한 사람에 1 | 그 사람이 보낸 줄을 읽어요 |
| `write` | 한 사람에 1 | 그 사람에게 말을 보내요 |
| `run` | 1 | **누가 있는지 알고**, 말을 나눠 줘요 |

## 동작

민수가 "안녕"이라고 쓰면 이렇게 흘러가요.

```
민수 키보드 → listen(민수) ──said──→ run ──out──→ write(지영) → 지영 화면
                                      └──out──→ write(하나) → 하나 화면
```

1. `listen`이 민수의 연결에서 한 줄을 읽어 `said` 채널에 넣어요.
2. `run`이 꺼내서, 민수를 뺀 모두의 `out` 채널에 넣어요.
3. 사람마다 있는 `write`가 자기 `out`에서 꺼내 연결에 써요.

## 코드 흐름

### 1. 값을 한 고루틴만 만지게 해요

```go
		select {
		case m := <-r.joined:
			members[m] = true
```

누가 있는지를 담은 `members`는 `run`의 지역 변수예요. 다른 고루틴은 볼 수도 없어요. 들어오고, 나가고, 말하는 일은 모두 **채널로 알려 주고**, `run`이 하나씩 처리해요.

13장의 잠금으로도 만들 수 있어요. 하지만 "들어온 사람을 적고, 인사하고, 모두에게 알리기"처럼 여러 단계가 이어지는 일은, 한 명이 차례로 처리하는 쪽이 생각하기 쉬워요.

### 2. 느린 한 사람이 모두를 막지 않게 해요

```go
			select {
			case m.out <- text:
			default: // 너무 밀렸다. 연결을 끊으면 listen이 끝나면서 left로 알려 온다
				m.conn.Close()
			}
```

`run`이 직접 연결에 쓰면, 인터넷이 느린 한 사람 때문에 모두가 기다려요. 그래서 사람마다 16개짜리 보관함(`out`)을 두고 넣기만 해요. 보관함이 꽉 차면 기다리지 않고 그 사람의 연결을 끊어요. 12장의 "기다리지 않기"예요.

여기서 `members`에서 바로 지우지 않는 점을 보세요. 연결을 끊으면 `listen`이 끝나면서 `left`로 알려 와요. **나가는 처리는 항상 그 한 곳에서** 해요. 스스로 나갔든, 끊겼든 모두에게 "나갔어요"가 똑같이 전해져요.

### 3. 끝나는 순서

한 사람이 나갈 때 고루틴 두 개가 남지 않고 모두 끝나야 해요.

1. 연결이 끊기면 `listen`의 반복이 끝나고 `left`로 알려요.
2. `run`이 명단에서 지우고 `out`을 닫아요.
3. `write`의 `range`가 끝나요.

보내는 쪽인 `run`이 채널을 닫는다는 규칙(12장)도 지키고 있어요.

### 4. 받은 글자를 그대로 믿지 않아요

`clean`은 제어 문자를 빼요. 터미널에는 화면을 지우거나 색을 바꾸는 보이지 않는 글자가 있어요. 그대로 전하면 누군가 남의 화면을 망가뜨릴 수 있어요.

### 5. 클라이언트는 이어 주기만 해요

```go
	go func() {
		io.Copy(conn, in)
		conn.(*net.TCPConn).CloseWrite() // 입력이 끝났다(Ctrl+D)고 서버에 알린다
	}()
	_, err = io.Copy(out, conn) // 서버가 끊을 때까지
```

키보드를 연결로, 연결을 화면으로 옮기는 `io.Copy` 두 번이에요. 1단계의 구조와 똑같아요. PTY 자리에 네트워크 연결이 들어간 거예요.

## level4와 비교하기

| 채팅 | `level4` |
|---|---|
| `serve`가 접속을 기다려요 | `runServer`가 접속을 기다려요 |
| `listen`이 한 사람의 글을 읽어요 | `listen`이 창 하나의 키 입력을 읽어요 |
| `run`이 `joined`, `left`, `said`를 처리해요 | `serve`가 `joined`, `left`와 다른 신호들을 처리해요 |
| `members`는 `run`만 만져요 | `client`는 `serve`만 만져요 |
| 여러 명이 함께 있어요 | 창은 한 번에 하나예요 |
| TCP로 글자 한 줄씩 | 유닉스 소켓으로 `gob` 메시지 |

## 테스트

```text
$ go test -v ./25_chat
=== RUN   TestTalk
--- PASS: TestTalk (0.00s)
=== RUN   TestSlowMemberDoesNotBlockOthers
--- PASS: TestSlowMemberDoesNotBlockOthers (0.00s)
PASS
ok  	level0/25_chat	0.5s
```

`TestSlowMemberDoesNotBlockOthers`는 들어와서 아무것도 읽지 않는 사람을 만들어요. 그 사람만 끊기고 나머지는 계속 이야기할 수 있는지 확인해요.

## 더 해보기

**`/who`를 치면 지금 있는 사람의 이름을 나에게만 보여 주세요.** `members`는 `run`만 볼 수 있다는 점을 생각해 보세요.

<details>
<summary>정답</summary>

`said`를 처리하는 부분을 이렇게 바꿔요. 이름을 이어 붙일 `strings`는 이미 가져와 있어요.

```go
		case msg := <-r.said:
			if msg.text == "/who" {
				var names []string
				for m := range members {
					names = append(names, m.name)
				}
				select {
				case msg.from.out <- "* " + strings.Join(names, ", "):
				default: // 밀려 있으면 넘어간다
				}
				continue
			}
			tell(msg.from.name+": "+msg.text, msg.from)
```

</details>

- 대화를 SQLite에 저장하고, 들어오면 최근 10개 보여 주기 (22장)
- 방을 여러 개 만들기. `room`마다 `run`을 하나씩 띄우면 돼요

---

[목차](../README.md)
