# 14장. context

하던 일을 그만두게 하거나 시간제한을 거는 방법이에요. 웹 서버와 DB를 쓸 때 꼭 만나요.

```bash
cd ~/Desktop/exGo/level0 && go run ./14_context
```

## 왜 필요한가요?

고루틴은 **밖에서 강제로 끌 수 없어요.** 스스로 끝내야 해요. 그런데 이런 일은 자주 생겨요.

- 사용자가 창을 닫았는데 서버는 결과를 계속 만들고 있다
- 상대가 답을 안 줘서 영원히 기다린다

그래서 "이제 그만해도 돼"라고 알려 줄 방법이 필요해요.

## context란?

> **context = 일을 시킬 때 함께 건네는 무전기**

일을 맡기면서 무전기도 하나 줘요. "그만"이라는 연락이 오면 일꾼이 정리하고 돌아와요. 일을 또 다른 사람에게 나눠 시킬 때도 무전기를 이어서 건네요.

```go
func download(ctx context.Context, name string, need time.Duration) error {
	select {
	case <-time.After(need):
		fmt.Println(name, "받음")
		return nil
	case <-ctx.Done():
		return fmt.Errorf("%s 중단: %w", name, ctx.Err())
	}
}
```

`ctx.Done()`은 그만하라는 연락이 오면 닫히는 채널이에요. 12장의 `select`로 "일이 끝나기"와 "그만하라는 연락"을 함께 기다려요.

**연락만 갈 뿐, 듣지 않으면 멈추지 않아요.** 일하는 쪽이 `ctx.Done()`이나 `ctx.Err()`을 확인해야 해요.

## 만드는 방법

| 함수 | 언제 그만하라고 하나 |
|---|---|
| `context.Background()` | 절대 안 해요. 가장 바깥의 시작점이에요 |
| `context.WithCancel(부모)` | `cancel()`을 부를 때 |
| `context.WithTimeout(부모, 시간)` | 시간이 지나거나 `cancel()`을 부를 때 |

```go
	ctx, cancel := context.WithTimeout(context.Background(), 3*moment)
	defer cancel()
```

`cancel`은 일이 잘 끝났어도 꼭 불러요. 안 그러면 타이머 같은 것이 시간이 다 될 때까지 남아요. 만든 다음 줄에 바로 `defer cancel()`을 쓰는 습관을 들이세요.

왜 끝났는지는 `ctx.Err()`이 알려 줘요.

| 값 | 뜻 |
|---|---|
| `nil` | 아직 계속해도 돼요 |
| `context.DeadlineExceeded` | 시간이 다 됐어요 |
| `context.Canceled` | 누가 취소했어요 |

## 부모와 자식

새 context는 항상 부모에게서 만들어요. 그래서 나무 모양이 돼요.

```
요청 하나 (취소!)
├── DB 조회        → 함께 취소
└── 이미지 받기    → 함께 취소
    ├── 조각 1     → 함께 취소
    └── 조각 2     → 함께 취소
```

부모를 취소하면 자식도 모두 취소돼요. 자식을 취소해도 부모는 그대로예요. 요청 하나를 취소하면 거기서 시작한 일이 전부 멈추니, 하나씩 챙길 필요가 없어요.

## 쓰는 규칙

- 함수의 **첫 번째 인자**로 받고 이름은 `ctx`로 해요.
- 구조체에 넣어 두지 말고 함수마다 넘겨요.
- `nil`을 넘기지 마세요. 뭘 넣을지 모르겠으면 `context.TODO()`를 써요.

## 실행 결과

```text
== 시간제한
작은 파일 받음
큰 파일 중단: context deadline exceeded
시간 초과인가? true
== 직접 취소
영상 중단: context canceled
취소인가? true
== 부모를 취소하면 자식도
조각 1 중단: context canceled
조각 2 중단: context canceled
조각 3 중단: context canceled
== 반복문 멈추기
셀 만큼 셌나? true
```

## 자주 하는 실수

**`ctx`를 받기만 하고 쓰지 않아요.** 안에서 부르는 함수에도 `ctx`를 넘겨야 연락이 끝까지 가요. 표준 라이브러리에는 `ctx`를 받는 함수가 따로 있어요. `http.NewRequestWithContext`, `db.QueryContext`, `exec.CommandContext` 같은 것들이에요.

## 연습 문제

0.05초마다 `똑딱`을 출력하는 고루틴을 만들고, 0.12초 뒤에 context로 멈춰 보세요. 똑딱이 두 번 나오면 성공이에요.

<details>
<summary>정답</summary>

```go
package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Millisecond)
	defer cancel()

	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			fmt.Println("똑딱")
		case <-ctx.Done():
			fmt.Println("멈춤:", ctx.Err())
			return
		}
	}
}
```

`main`에서 바로 돌렸어요. 고루틴으로 빼면 끝날 때까지 기다리는 코드(11장)가 더 필요해요.

</details>

## 우리 프로젝트에서는

`level1`~`level4`는 context를 쓰지 않아요. 대신 [level4/server.go](../../level4/server.go)가 `stopped`와 `a.done` 채널로 끝낼 때를 알아요. 원리는 같아요. context는 이런 채널을 표준으로 만들어 둔 것이라고 보면 돼요.

---

[목차](../README.md) · 다음: [15장. 제네릭](../15_generics/README.md)
