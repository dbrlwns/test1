# 21장. 웹 서버와 클라이언트

웹 요청을 받는 서버와 보내는 클라이언트를 만들어요. 다른 프레임워크 없이 Go에 들어 있는 `net/http`만 써요.

```bash
cd ~/Desktop/exGo/level0 && go run ./21_http
```

서버를 켜고 직접 요청을 보내 본 뒤 꺼요. 브라우저로 보고 싶으면 `-serve`를 붙이세요.

```bash
cd ~/Desktop/exGo/level0 && go run ./21_http -serve
```

내 컴퓨터(`127.0.0.1`)에서만 접속할 수 있어요.

## 요청과 응답

```
클라이언트                              서버
  GET /hello/민수   ─────────────→   맞는 함수를 찾아 실행
  200 안녕하세요... ←─────────────   상태 코드와 내용을 돌려줌
```

| 요청의 종류 | 뜻 |
|---|---|
| `GET` | 보여 줘 |
| `POST` | 새로 만들어 줘 |
| `PUT`, `PATCH` | 고쳐 줘 |
| `DELETE` | 지워 줘 |

| 상태 코드 | 뜻 |
|---|---|
| 200, 201 | 성공, 새로 만들었음 |
| 400 | 요청이 잘못됐음 |
| 404 | 그런 주소가 없음 |
| 500 | 서버가 잘못했음 |

## 서버

```go
	mux.HandleFunc("GET /hello/{name}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "안녕하세요, %s님\n", r.PathValue("name"))
	})
```

"이 주소로 요청이 오면 이 함수를 실행해 줘"라고 등록해요. `{name}` 자리에 온 글자는 `r.PathValue("name")`으로 꺼내요.

| 인자 | 뜻 |
|---|---|
| `r *http.Request` | 들어온 요청. 주소, 내용, 보낸 정보 |
| `w http.ResponseWriter` | 돌려줄 곳. `io.Writer`라서 `Fprintf`로 쓸 수 있어요 (8장) |

### 요청마다 고루틴이 하나씩 생겨요

여러 명이 동시에 접속해도 서로 기다리지 않아요. 대신 **함께 쓰는 값은 잠가야 해요** (13장). 그래서 `board`에 `Mutex`가 있어요.

여기 등록한 함수들은 바깥의 `b`를 쓰는 클로저예요 (4장). 전역 변수 없이 같은 게시판을 함께 써요.

### 끝낼 때는 하던 일을 마치고

`server.Shutdown`은 새 요청을 받지 않으면서, 처리 중인 요청이 끝나기를 기다려요. 그냥 꺼 버리면 받는 중이던 사람은 오류를 봐요.

## 클라이언트

```go
	response, err := client.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
```

- **`Body`는 꼭 닫아요.** 안 닫으면 연결이 쌓여요.
- **시간제한을 꼭 걸어요.** `http.Get`은 상대가 답하지 않으면 끝없이 기다려요.
- **404나 500은 `err`가 아니에요.** 답은 잘 받은 거니까요. `response.StatusCode`를 따로 확인하세요.

## 실행 결과

```text
GET /hello/민수 → 200 안녕하세요, 민수님
POST /notes → 201 {"id":1,"text":"우유 사기"}
POST /notes → 400 text를 적어 주세요
GET /notes → 200 [{"id":1,"text":"우유 사기"}]
GET /없는주소 → 404 404 page not found
```

## 자주 하는 실수

- **`http.Error` 다음에 `return`을 빼먹어요.** 오류를 보내고도 아래 코드가 계속 실행돼요.
- **받은 값을 그대로 믿어요.** 크기를 제한하고(`MaxBytesReader`), 비어 있는지 확인하세요.
- **HTML을 `Fprintf`로 만들어요.** 사용자가 쓴 글자에 태그가 섞이면 그대로 실행될 수 있어요. HTML은 `html/template`으로 만드세요.

## 연습 문제

`GET /time`에 지금 시각을 `15:04:05` 모양으로 돌려주는 주소를 추가하고, `-serve`로 켜서 브라우저로 확인해 보세요.

<details>
<summary>정답</summary>

`newHandler` 안에 넣으면 돼요. `time`은 이미 가져와 있어요.

```go
	mux.HandleFunc("GET /time", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, time.Now().Format("15:04:05"))
	})
```

</details>

## 우리 프로젝트에서는

웹은 쓰지 않지만 구조가 닮았어요. [level4/server.go](../../level4/server.go)도 접속을 기다리다가, 접속마다 고루틴을 하나 띄워 요청을 받아요. 인터넷 주소 대신 유닉스 소켓을, HTTP 대신 `gob`을 쓰는 점이 달라요.

---

[목차](../README.md) · 다음: [22장. SQLite](../22_sqlite/README.md)
