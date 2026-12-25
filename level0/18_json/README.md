# 18장. JSON

프로그램의 값을 글자로 바꿔 저장하거나 주고받는 방법이에요. 설정 파일과 웹에서 가장 많이 써요.

```bash
cd ~/Desktop/exGo/level0 && go run ./18_json
```

## 두 방향

| 방향 | 함수 |
|---|---|
| Go 값 → JSON | `json.Marshal(값)`. 보기 좋게 하려면 `json.MarshalIndent` |
| JSON → Go 값 | `json.Unmarshal(데이터, &변수)`. 변수를 채워야 하니 **주소를** 넘겨요 |

## 이름표 붙이기

```go
type config struct {
	Title  string   `json:"title"`
	Panes  int      `json:"panes"`
	Colors []string `json:"colors"`
	Note   string   `json:"note,omitempty"` // 비어 있으면 뺀다
	secret string   // 소문자라서 나가지 않는다
}
```

필드 뒤의 역따옴표 부분을 **태그**라고 해요. JSON에서 쓸 이름을 정해요.

| 태그 | 뜻 |
|---|---|
| `json:"title"` | JSON에서는 `title`이라고 써요 |
| `json:"note,omitempty"` | 비어 있으면 아예 빼요 |
| `json:"-"` | JSON에 절대 넣지 않아요 |

**필드 이름은 대문자로 시작해야 해요.** `encoding/json`은 다른 패키지라서 소문자 필드를 볼 수 없어요 (10장). 오류도 안 나고 그냥 빠지기 때문에 자주 헷갈려요.

## 읽을 때의 규칙

- 구조체에 없는 이름은 무시해요. 예제의 `모르는것`은 사라져요.
- JSON에 없는 필드는 **건드리지 않아요.** 그래서 기본값을 먼저 채워 두면, 파일에 적힌 것만 덮어써요.

```go
	c := config{Title: "내 터미널", Panes: 2}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return c, nil
	}
```

설정 파일을 읽을 때 쓰기 좋은 모양이에요. 파일이 없으면 기본값으로, 있으면 적힌 것만 바꿔서 시작해요.

## 모양을 모를 때

`map[string]any`에 담으면 어떤 JSON이든 받을 수 있어요. 대신 숫자가 모두 `float64`가 되고, 꺼낼 때마다 타입을 확인해야 해요. 모양을 알면 구조체를 만드는 게 훨씬 편해요.

## 실행 결과

```text
== 구조체 → JSON
{"title":"작업용","panes":3,"colors":["파랑","초록"]}
{
  "title": "작업용",
  "panes": 3,
  "colors": [
    "파랑",
    "초록"
  ]
}
== JSON → 구조체
{Title:집 Panes:4 Colors:[] Note: secret:}
== 모양을 모르는 JSON
20 (float64)
== 설정 파일
내 터미널 2
내 터미널 5
오류: config.json을 읽지 못했다: json: cannot unmarshal string into Go struct field config.panes of type int
```

마지막 세 줄은 설정 파일이 없을 때, `panes`만 적혀 있을 때, 값이 틀렸을 때예요.

## 자주 하는 실수

- **비어 있는 슬라이스가 `null`로 나가요.** 만들지 않은 슬라이스(`nil`)는 `null`이에요. `[]`로 내보내려면 `[]string{}`로 만들어 두세요.
- **JSON에는 주석을 쓸 수 없고, 마지막 쉼표도 안 돼요.**

## 연습 문제

`[{"name": "민수", "score": 90}, {"name": "지영", "score": 95}]`를 읽어서 평균 점수를 출력해 보세요.

<details>
<summary>정답</summary>

```go
package main

import (
	"encoding/json"
	"fmt"
)

type student struct {
	Name  string `json:"name"`
	Score int    `json:"score"`
}

func main() {
	text := `[{"name": "민수", "score": 90}, {"name": "지영", "score": 95}]`
	var students []student
	if err := json.Unmarshal([]byte(text), &students); err != nil {
		fmt.Println("오류:", err)
		return
	}
	total := 0
	for _, s := range students {
		total += s.Score
	}
	fmt.Println(float64(total) / float64(len(students)))
}
```

</details>

## 우리 프로젝트에서는

`level4`의 서버와 클라이언트는 JSON 대신 `gob`을 써요. 둘 다 "Go 값을 바이트로 바꿔 보내기"예요. `gob`은 Go끼리만 쓸 수 있지만 키 입력 같은 바이트를 그대로 담기 좋아요. 다른 언어와 주고받거나 사람이 읽어야 하면 JSON이 나아요.

---

[목차](../README.md) · 다음: [19장. 시간](../19_time/README.md)
