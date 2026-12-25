# 24장. 작은 프로젝트: 사이트 점검기

여러 사이트가 살아 있는지 동시에 확인하는 도구예요. 고루틴(11장), 채널(12장), context(14장), 웹(21장)을 함께 써요.

```bash
cd ~/Desktop/exGo/level0 && go run ./24_checker
```

주소를 주지 않으면 프로그램 안에 연습용 서버를 띄워 확인해요. 그래서 인터넷이 없어도 돼요. 진짜 사이트를 확인하려면 주소를 적으세요.

```bash
cd ~/Desktop/exGo/level0 && go run ./24_checker -limit 3s go.dev example.com
```

## 실행 결과

```text
주소가 없어서 연습용 사이트를 확인해요
빠른 사이트: 정상 (200)
고장 난 사이트: 문제 있음 (500)
답이 없는 사이트: 시간 초과
꺼진 사이트: 접속 실패
```

## 왜 동시에 하나요?

사이트 100개를 하나씩 확인하는데 하나가 1초씩 걸리면 100초예요. 대부분은 답을 **기다리는** 시간이니 겹치면 돼요. 그렇다고 100개를 한꺼번에 보내면 내 컴퓨터도, 상대도 힘들어요. 그래서 **일꾼 수를 정해요.**

## 구조

| 파일 | 맡은 일 |
|---|---|
| `main.go` | 옵션을 읽고 결과를 출력해요. 연습용 서버도 여기 있어요 |
| `check.go` | 하나를 확인하는 `check`와, 나눠서 확인하는 `checkAll` |
| `check_test.go` | 결과, 일꾼 수, 취소를 확인해요 |

## 동작

```
             ┌→ 일꾼 1 → check(0번) → results[0]
jobs: 0 1 2 3┼→ 일꾼 2 → check(1번) → results[1]
             └→ 일꾼 3 → check(2번) → results[2]
                먼저 끝난 일꾼이 3번을 가져간다
```

## 코드 흐름

### 1. 하나를 확인해요

```go
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
```

받은 `ctx`에서 시간제한이 걸린 자식을 만들어요. 이제 요청은 두 가지 이유로 멈출 수 있어요.

| 이유 | `ctx`의 오류 | 표시 |
|---|---|---|
| 이 사이트가 `limit`을 넘겼다 | `DeadlineExceeded` | 시간 초과 |
| 사용자가 Ctrl+C를 눌렀다 | `Canceled` | 취소 |

부모가 취소되면 자식도 모두 취소되니, Ctrl+C 한 번에 전부 멈춰요.

### 2. 일꾼에게 나눠 줘요

```go
	for range workers {
		wg.Go(func() {
			for i := range jobs {
				results[i] = check(ctx, targets[i], limit)
			}
		})
	}
```

채널로 사이트가 아니라 **번호**를 보내요. 번호가 있으면 결과를 어디에 적을지 알 수 있어요. 일꾼마다 다른 자리에 쓰니 잠금이 필요 없고, 먼저 끝난 순서와 상관없이 결과는 처음 순서대로 나와요.

### 3. 결과를 글자로 바꿔요

`result`에 `String` 메서드가 있어서(8장) `fmt.Println(r)`만 하면 알맞은 말이 나와요. 오류는 `errors.Is`로 구분해요. `http`가 여러 겹으로 감싸도 안에 있는 원인을 찾아 줘요 (9장).

## 테스트

```text
$ go test -v ./24_checker
=== RUN   TestPracticeSites
--- PASS: TestPracticeSites (0.00s)
=== RUN   TestWorkersLimit
--- PASS: TestWorkersLimit (0.00s)
=== RUN   TestCancelStopsEverything
--- PASS: TestCancelStopsEverything (0.00s)
PASS
ok  	level0/24_checker	0.5s
```

진짜 사이트를 쓰면 그 사이트가 느려질 때마다 테스트가 실패해요. `httptest`로 만든 연습용 서버는 언제나 똑같이 움직여요.

`TestWorkersLimit`은 요청이 정말 세 개까지만 나가는지 서버 쪽에서 세어 봐요.

## 더 해보기

**답이 오는 데 걸린 시간도 보여 주세요.** `result`에 `took time.Duration`을 추가하고 `check`에서 재면 돼요.

<details>
<summary>정답</summary>

`check`의 처음과 끝을 이렇게 바꿔요. `result`에는 `took time.Duration` 필드를 추가해요.

```go
	started := time.Now()
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return result{target: t, err: err}
	}
	response.Body.Close()
	return result{target: t, status: response.StatusCode, took: time.Since(started)}
```

`String`의 마지막 줄에서 `r.took.Round(time.Millisecond)`를 함께 출력하면 돼요.

</details>

- `-every 10s`를 받아 되풀이해서 확인하기 (19장의 `Ticker`)
- 결과를 SQLite에 저장해서 언제 멈췄는지 보기 (22장)

---

[목차](../README.md) · 다음: [25장. 작은 프로젝트: 채팅 서버](../25_chat/README.md)
