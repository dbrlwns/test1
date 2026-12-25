# 10장. 패키지와 모듈

코드를 나누어 담고, 남이 만든 코드를 가져다 쓰는 방법이에요.

```bash
cd ~/Desktop/exGo/level0 && go run ./10_packages
```

## 파일, 패키지, 모듈

| 단위 | 뜻 | 비유 |
|---|---|---|
| 파일 | `.go` 파일 하나 | 종이 한 장 |
| 패키지 | **폴더 하나.** 같은 폴더의 파일은 모두 한 패키지예요 | 서류철 |
| 모듈 | `go.mod`가 있는 폴더와 그 아래 전부 | 서랍장 |

```
level0/                  모듈 (go.mod가 있다)
  10_packages/
    main.go              package main
    greet/
      greet.go           package greet
      ending.go          package greet
```

`greet.go`는 `ending.go`에 있는 `ending()`을 그냥 불러요. **같은 패키지면 파일이 달라도 한 파일처럼** 써요. 가져오기도 필요 없어요.

## 다른 패키지 가져오기

```go
import (
	"fmt"

	"level0/10_packages/greet"
)
```

경로는 **모듈 이름 + 폴더 경로**예요. 쓸 때는 마지막 이름만 붙여 `greet.Hello`라고 해요.

## 대문자면 공개, 소문자면 비공개

이름의 **첫 글자**로 정해져요. 다른 언어의 `public`, `private`가 없어요.

| 이름 | 밖에서 쓸 수 있나 |
|---|---|
| `greet.Hello` | 네 |
| `greet.DefaultName` | 네 |
| `greet.ending` | 아니요. 빌드할 때 오류가 나요 |

구조체의 필드도 마찬가지예요. 그래서 JSON으로 바꿀 필드는 대문자로 써야 해요 (18장).

밖에서 쓰는 것이 적을수록 나중에 고치기 쉬워요. 처음에는 소문자로 만들고, 필요해지면 대문자로 바꾸세요.

## 남이 만든 패키지 쓰기

```bash
go get github.com/mattn/go-sqlite3
```

내려받고 `go.mod`에 이름과 버전을 적어 줘요. `go.sum`에는 내용이 바뀌지 않았는지 확인할 지문이 들어가요.

| 명령 | 하는 일 |
|---|---|
| `go mod init 이름` | 새 모듈을 시작해요 |
| `go get 주소` | 패키지를 추가하거나 버전을 올려요 |
| `go mod tidy` | 안 쓰는 것을 빼고 빠진 것을 채워요 |

새 프로젝트는 이렇게 시작해요.

```bash
mkdir myapp && cd myapp && go mod init myapp
```

## 실행 결과

```text
민수, 반가워요!
손님, 반가워요!
손님
```

## 자주 하는 실수

- **`go run main.go`는 그 파일 하나만 빌드해요.** 같은 폴더의 다른 파일에 있는 함수를 못 찾아 `undefined` 오류가 나요. `go run .`을 쓰세요.
- **두 패키지가 서로를 가져올 수 없어요.** `import cycle not allowed`가 나오면, 같이 쓰는 부분을 세 번째 패키지로 빼거나 하나로 합치세요.
- **너무 잘게 나누지 마세요.** 작은 프로그램은 `package main` 하나에 파일만 나눠도 충분해요. `level4`도 그렇게 되어 있어요.

## 연습 문제

`greet` 폴더에 `bye.go`를 만들어 `Bye(name string) string`을 추가하고 `main.go`에서 불러 보세요. `bye`로 이름을 바꾸면 어떤 오류가 나는지도 확인해 보세요.

<details>
<summary>정답</summary>

```go
package greet

func Bye(name string) string {
	return name + ", 잘 가요!"
}
```

`main.go`에 `fmt.Println(greet.Bye("민수"))`를 넣으면 돼요. `bye`로 바꾸면 밖에서 쓸 수 없는 이름이라는 오류가 나요.

</details>

## 우리 프로젝트에서는

`level4`는 파일이 여러 개지만 모두 `package main`이에요. `server.go`에서 `app.go`의 `newApp`을 바로 부를 수 있는 이유예요.

---

[목차](../README.md) · 다음: [11장. 고루틴](../11_goroutines/README.md)
