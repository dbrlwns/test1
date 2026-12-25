# 23장. 작은 프로젝트: 할 일 목록

지금까지 배운 것으로 진짜 쓸 수 있는 도구를 만들어요. 구조체와 포인터(7장), 오류(9장), 테스트(16장), JSON(18장), 명령줄(20장)이 모두 나와요.

```bash
cd ~/Desktop/exGo/level0 && go run ./23_todo add 우유 사기
```

목록은 명령을 실행한 폴더의 `todo.json`에 저장돼요. 다른 곳에 두려면 `-file`로 정하세요.

## 써 보기

```text
$ go run ./23_todo add 우유 사기
추가: 1. 우유 사기
$ go run ./23_todo add 책 읽기
추가: 2. 책 읽기
$ go run ./23_todo done 1
[x] 1. 우유 사기
[ ] 2. 책 읽기
$ go run ./23_todo rm 1
[ ] 2. 책 읽기
$ go run ./23_todo done 9
오류: 9번: 그런 번호가 없어요
exit status 1
```

## 구조

| 파일 | 맡은 일 |
|---|---|
| `main.go` | 명령을 알아듣고 결과를 보여 줘요 |
| `store.go` | 목록을 바꾸고 파일에 저장해요 |
| `todo_test.go` | 명령을 차례로 실행해 확인해요 |

"어떻게 보여 줄지"와 "어떻게 저장할지"를 나눴어요. 나중에 JSON을 SQLite로 바꿔도 `store.go`만 고치면 돼요.

## 동작

모든 명령이 같은 길을 지나가요.

```
todo.json ──읽기──→ 목록 ──바꾸기──→ 목록 ──저장──→ todo.json
           load           add/finish/remove    save
```

프로그램은 명령 하나를 처리하고 바로 끝나요. 기억은 전부 파일에 있어요.

## 코드 흐름

### 1. main은 최소한만 해요

```go
func run(args []string, path string, out io.Writer) error {
```

`main`은 옵션을 읽어 `run`에 넘기고, 오류를 출력하는 일만 해요. `run`은 **필요한 것을 모두 인자로 받아요.** 무엇을 입력했는지, 어디에 저장할지, 어디에 출력할지요. 그래서 테스트에서 가짜 값을 넣을 수 있어요.

### 2. 슬라이스에 이름을 붙이고 메서드를 달아요

```go
type list []todo
```

구조체가 아니어도 이름을 붙이면 메서드를 달 수 있어요. `todos.add(...)`처럼 읽기 좋아져요.

`add`와 `remove`가 포인터 `*list`로 받는 이유는 **길이가 바뀌기 때문**이에요. 5장에서 본 것처럼 `append`는 새 슬라이스를 돌려주니, 원본 자리에 다시 넣어야 해요.

### 3. 함수를 골라서 실행해요

```go
		change := todos.finish
		if command == "rm" {
			change = todos.remove
		}
		if err := change(id); err != nil {
			return err
		}
```

`done`과 `rm`은 번호를 받아 무언가를 하는 점이 같아요. 메서드도 값처럼 변수에 담을 수 있어서(4장), 무엇을 할지만 골라 두고 나머지는 한 번만 썼어요.

### 4. 안전하게 저장해요

`save`는 원래 파일에 바로 쓰지 않아요.

1. 옆에 임시 파일을 만들어 다 써요.
2. 이름을 `todo.json`으로 바꿔요. 이건 한순간에 끝나요.

쓰다가 컴퓨터가 꺼져도 원래 파일은 멀쩡해요. 바로 덮어쓰면 반쯤 쓰인 파일이 남을 수 있어요.

파일 내용이 망가져 있으면 **저장하지 않고 오류를 내요.** 빈 목록으로 보고 저장해 버리면 남아 있던 내용까지 사라지니까요.

## 테스트

```text
$ go test -v ./23_todo
=== RUN   TestCommands
--- PASS: TestCommands (0.00s)
=== RUN   TestMistakes
--- PASS: TestMistakes (0.00s)
=== RUN   TestBrokenFileIsKept
--- PASS: TestBrokenFileIsKept (0.00s)
PASS
ok  	level0/23_todo	0.5s
```

`TestCommands`는 진짜로 쓰듯이 명령을 차례로 실행해요. `t.TempDir()`을 쓰기 때문에 내 `todo.json`은 건드리지 않아요.

## 더 해보기

**끝낸 일을 모두 지우는 `clear` 명령을 추가해 보세요.** `store.go`에 메서드를 만들고, `main.go`의 `switch`와 사용법에 넣고, 테스트에 한 줄을 추가하면 돼요.

<details>
<summary>정답</summary>

`store.go`에 넣을 메서드예요.

```go
func (l *list) clearDone() {
	*l = slices.DeleteFunc(*l, func(t todo) bool { return t.Done })
}
```

`main.go`의 `switch`에 넣을 부분이에요.

```go
	case "clear":
		todos.clearDone()
		show(out, todos)
```

</details>

- 마감 날짜를 넣고 가까운 순서로 정렬하기 (19장, `slices.SortFunc`)
- JSON 대신 SQLite에 저장하기 (22장)

---

[목차](../README.md) · 다음: [24장. 작은 프로젝트: 사이트 점검기](../24_checker/README.md)
