# 16장. 테스트

코드가 맞는지 코드로 확인하는 방법이에요. Go에는 테스트 도구가 처음부터 들어 있어요.

```bash
cd ~/Desktop/exGo/level0 && go test ./16_testing
```

## 왜 하나요?

손으로 실행해 보는 건 그때 한 번뿐이에요. 테스트로 적어 두면 코드를 고칠 때마다 **몇 초 만에 전부 다시** 확인해요. 그래서 마음 놓고 고칠 수 있어요.

여기서 테스트하는 `split`은 `level2`에서 창을 칸으로 나누는 함수예요. 80열을 둘로 나누면 구분선 한 열을 뺀 79열이 40과 39로 나뉘어요.

## 규칙

| 규칙 | 예 |
|---|---|
| 파일 이름은 `_test.go`로 끝나요 | `split_test.go` |
| 함수 이름은 `Test`로 시작해요 | `TestSplit` |
| `t *testing.T`를 받아요 | `func TestSplit(t *testing.T)` |

`_test.go` 파일은 `go build`에 들어가지 않아요.

## 기본 모양

```go
func TestSplitTwo(t *testing.T) {
	got := split(80, 2)
	want := []int{40, 39}
	if !slices.Equal(got, want) {
		t.Errorf("split(80, 2) = %v, 기대한 값 %v", got, want)
	}
}
```

실행하고, 기대한 값과 비교하고, 다르면 `t.Errorf`로 알려요. 넣은 값, 나온 값, 기대한 값을 모두 적어 두면 실패했을 때 바로 이해돼요.

| 함수 | 하는 일 |
|---|---|
| `t.Errorf` | 실패로 적고 **계속해요** |
| `t.Fatalf` | 실패로 적고 **그 테스트를 바로 끝내요.** 더 해 봐야 소용없을 때 써요 |
| `t.TempDir()` | 테스트가 끝나면 지워지는 임시 폴더를 줘요 |

## 표 테스트

확인할 경우가 여러 개면 표로 적어요. Go에서 가장 흔한 모양이에요.

```go
		{"한 칸이면 전부", 80, 1, []int{80}},
		{"남는 열은 앞 칸에", 80, 2, []int{40, 39}},
		{"딱 나누어떨어짐", 81, 2, []int{40, 40}},
```

경우를 추가하려면 한 줄만 쓰면 돼요. `t.Run`에 이름을 붙이면 어느 줄에서 실패했는지 보여요.

어떤 경우를 적을지 모르겠으면 **끝에 있는 값**부터 적으세요. 0, 1, 빈 것, 가장 작은 것, 딱 떨어지는 것과 안 떨어지는 것이요.

## 항상 지켜져야 하는 규칙 확인하기

`TestSplitFillsWindow`는 답을 하나씩 적지 않아요. "칸과 구분선을 모두 더하면 창 너비와 같다"는 규칙을 너비 5부터 300까지 확인해요. 생각하지 못한 경우를 찾아 주는 방법이에요.

## 실행 결과

```text
$ go test -v ./16_testing
=== RUN   TestSplitTwo
--- PASS: TestSplitTwo (0.00s)
=== RUN   TestSplit
=== RUN   TestSplit/한_칸이면_전부
=== RUN   TestSplit/남는_열은_앞_칸에
=== RUN   TestSplit/딱_나누어떨어짐
=== RUN   TestSplit/세_칸
=== RUN   TestSplit/가장_좁은_창
--- PASS: TestSplit (0.00s)
    --- PASS: TestSplit/한_칸이면_전부 (0.00s)
    --- PASS: TestSplit/남는_열은_앞_칸에 (0.00s)
    --- PASS: TestSplit/딱_나누어떨어짐 (0.00s)
    --- PASS: TestSplit/세_칸 (0.00s)
    --- PASS: TestSplit/가장_좁은_창 (0.00s)
=== RUN   TestSplitFillsWindow
--- PASS: TestSplitFillsWindow (0.00s)
=== RUN   Example_split
--- PASS: Example_split (0.00s)
PASS
ok  	level0/16_testing	0.5s
```

실패하면 이렇게 나와요. `split`이 남는 열을 버리도록 일부러 고장 냈을 때예요.

```text
--- FAIL: TestSplitTwo (0.00s)
    split_test.go:14: split(80, 2) = [39 39], 기대한 값 [40 39]
--- FAIL: TestSplit (0.00s)
    --- FAIL: TestSplit/남는_열은_앞_칸에 (0.00s)
        split_test.go:35: split(80, 2) = [39 39], 기대한 값 [40 39]
--- FAIL: TestSplitFillsWindow (0.00s)
    split_test.go:49: 너비 6인데 칸과 구분선을 더하면 5
--- FAIL: Example_split (0.00s)
got:
[2 2 2]
want:
[3 3 2]
FAIL
FAIL	level0/16_testing	0.5s
FAIL
```

## 자주 쓰는 명령

| 명령 | 하는 일 |
|---|---|
| `go test ./...` | 아래 폴더의 테스트를 모두 실행해요 |
| `go test -v ./16_testing` | 하나하나 보여 줘요 |
| `go test -run TestSplitTwo ./16_testing` | 이름이 맞는 것만 실행해요 |
| `go test -run 'TestSplit/세_칸' ./16_testing` | 표의 한 줄만 실행해요. 이름의 빈칸은 `_`로 써요 |
| `go test -race ./...` | 13장의 경쟁 상태도 찾아요 |
| `go test -cover ./16_testing` | 코드의 몇 퍼센트가 실행됐는지 봐요 |
| `go test -bench . ./16_testing` | 얼마나 빠른지 재요 |

`ok` 뒤에 `(cached)`가 붙으면 코드가 그대로라서 지난 결과를 다시 보여 준 거예요.

## 자주 하는 실수

- **테스트가 틀릴 수 있는지 확인하지 않아요.** 코드를 일부러 고장 내서 정말 실패하는지 한 번은 보세요. 항상 통과하는 테스트는 쓸모가 없어요.
- **화면에 출력하는 함수는 테스트하기 어려워요.** 결과를 돌려주게 만들거나, 8장처럼 `io.Writer`를 받게 하세요.

## 연습 문제

문자열이 거꾸로 읽어도 같은지 알려 주는 `isPalindrome`을 만들고 표 테스트를 써 보세요. 빈 문자열과 `"토마토"`를 꼭 넣으세요.

<details>
<summary>정답</summary>

```go
package main

import (
	"slices"
	"testing"
)

func isPalindrome(s string) bool {
	runes := []rune(s)
	reversed := slices.Clone(runes)
	slices.Reverse(reversed)
	return slices.Equal(runes, reversed)
}

func TestIsPalindrome(t *testing.T) {
	tests := []struct {
		text string
		want bool
	}{
		{"", true},
		{"가", true},
		{"토마토", true},
		{"토마", false},
	}
	for _, tt := range tests {
		if got := isPalindrome(tt.text); got != tt.want {
			t.Errorf("isPalindrome(%q) = %v", tt.text, got)
		}
	}
}
```

</details>

## 우리 프로젝트에서는

`level1`~`level4`에는 아직 테스트가 없어요. `split_test.go`를 `level2` 폴더에 복사하고 `go test .`를 실행하면 진짜 `split`을 바로 테스트할 수 있어요.

---

[목차](../README.md) · 다음: [17장. 파일과 입출력](../17_files/README.md)
