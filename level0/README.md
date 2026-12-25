# level0: Go 기본 문법과 활용

`level1`~`level4`의 코드를 읽고 고치는 데 필요한 Go를 처음부터 정리했어요. 장마다 폴더가 하나씩 있고, 설명(`README.md`)과 바로 실행되는 예제(`main.go`)가 들어 있어요.

```bash
cd ~/Desktop/exGo/level0 && go run ./01_hello
```

`01_hello` 자리에 다른 폴더 이름을 넣으면 그 장의 예제가 실행돼요. 모든 예제는 인터넷 없이 돌아가요.

## 기본 문법

| 장 | 내용 |
|---|---|
| [1. 시작하기](01_hello/README.md) | 파일의 뼈대, 출력, 자주 쓰는 명령 |
| [2. 변수와 타입](02_variables/README.md) | `:=`와 `var`, 기본값, 형 변환, `iota` |
| [3. 조건과 반복](03_control/README.md) | `if`, `switch`, `for` |
| [4. 함수와 클로저](04_functions/README.md) | 값 여러 개 돌려주기, **클로저 개념**, `defer` |
| [5. 슬라이스와 맵](05_slices_maps/README.md) | 값 여러 개 담기, 자른 조각이 원본과 이어지는 이유 |
| [6. 글자와 한글](06_strings/README.md) | `byte`와 `rune`, 한글 길이 |
| [7. 구조체와 포인터](07_structs_pointers/README.md) | 값 묶기, **포인터 개념** |
| [8. 메서드와 인터페이스](08_methods_interfaces/README.md) | **인터페이스 개념**, 임베딩, 타입 확인 |
| [9. 오류 처리](09_errors/README.md) | 감싸기, `errors.Is`와 `As`, `panic` |
| [10. 패키지와 모듈](10_packages/README.md) | 파일 나누기, 공개와 비공개, `go get` |

## 한 걸음 더

| 장 | 내용 |
|---|---|
| [11. 고루틴](11_goroutines/README.md) | **동시에 일하는 개념**, `WaitGroup` |
| [12. 채널과 select](12_channels/README.md) | **채널 개념**, 시간제한, 일꾼 나누기 |
| [13. 잠금](13_mutex/README.md) | **경쟁 상태와 잠금 개념**, 교착 상태, `-race` |
| [14. context](14_context/README.md) | **취소를 전하는 개념**, 시간제한 |
| [15. 제네릭](15_generics/README.md) | **타입을 빈칸으로 두는 개념**, 제약 |
| [16. 테스트](16_testing/README.md) | 표 테스트, 벤치마크 |

## 활용

| 장 | 내용 |
|---|---|
| [17. 파일과 입출력](17_files/README.md) | 읽기, 쓰기, `io.Reader`와 `Writer` |
| [18. JSON](18_json/README.md) | 구조체와 JSON 바꾸기, 설정 파일 |
| [19. 시간](19_time/README.md) | 날짜 모양, 간격, 타이머 |
| [20. 명령줄 도구](20_cli/README.md) | 옵션, 다른 프로그램 실행, Ctrl+C 받기 |
| [21. 웹 서버와 클라이언트](21_http/README.md) | 요청 받기와 보내기, 안전하게 끝내기 |
| [22. SQLite](22_sqlite/README.md) | 저장, 찾기, 트랜잭션 |

## 작은 프로젝트

| 장 | 내용 | 복습하는 장 |
|---|---|---|
| [23. 할 일 목록](23_todo/README.md) | JSON 파일에 저장하는 명령줄 도구 | 7, 9, 16, 18, 20 |
| [24. 사이트 점검기](24_checker/README.md) | 여러 주소를 동시에 확인 | 11, 12, 14, 21 |
| [25. 채팅 서버](25_chat/README.md) | 여러 명이 접속하는 서버 | 11, 12, 13 |

## 어떤 순서로 읽을까요?

처음이라면 1장부터 차례로 읽는 게 가장 좋아요. 우리 프로젝트의 코드를 빨리 읽고 싶다면 이렇게 골라 읽으세요.

| 읽고 싶은 코드 | 먼저 볼 장 |
|---|---|
| [1단계](../level1/README.md) | 1~4, 9, 11 |
| [2단계](../level2/README.md) | 5, 7, 8, 12, 13 |
| [3단계](../level3/README.md) | 6, 19, 22 |
| [4단계](../level4/README.md) | 17, 20, 25 |

장마다 이렇게 보면 돼요.

1. 예제를 먼저 실행해서 결과를 봐요.
2. 설명을 읽으면서 `main.go`를 옆에 띄워 놓아요.
3. 예제의 값을 바꿔서 다시 실행해 봐요.
4. 연습 문제를 풀고 접어 둔 정답과 비교해요.

연습 문제는 새 폴더에서 풀면 편해요. 폴더를 만들어 그 안에 `main.go`를 쓰고 실행하세요.

```bash
mkdir -p ~/Desktop/exGo/level0/practice
```

```bash
cd ~/Desktop/exGo/level0 && go run ./practice
```

## 한꺼번에 확인하기

테스트가 있는 장(16, 23, 24, 25)을 모두 실행해요.

```bash
cd ~/Desktop/exGo/level0 && go test ./...
```

22장은 SQLite를 함께 빌드해서 처음 한 번은 시간이 조금 걸려요.
