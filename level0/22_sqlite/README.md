# 22장. SQLite

데이터베이스에 저장하고 찾는 방법이에요. SQLite는 파일 하나가 데이터베이스라서 연습하기 좋아요.

```bash
cd ~/Desktop/exGo/level0 && go run ./22_sqlite
```

처음 한 번은 SQLite를 함께 빌드하느라 조금 걸려요.

## 파일에 직접 쓰면 안 되나요?

JSON 파일로도 저장할 수 있어요. 하지만 하나를 고치려면 전부 읽고 전부 다시 써야 해요. 데이터베이스는 이런 걸 대신 해 줘요.

- 필요한 것만 빠르게 찾아요
- 쓰다가 꺼져도 파일이 망가지지 않아요
- 규칙을 어긴 값은 받지 않아요

## SQL 다섯 가지

| SQL | 뜻 |
|---|---|
| `CREATE TABLE` | 표를 만들어요 |
| `INSERT` | 한 줄을 넣어요 |
| `SELECT ... WHERE ...` | 조건에 맞는 줄을 찾아요 |
| `UPDATE` | 고쳐요 |
| `DELETE` | 지워요. `WHERE`를 빼먹으면 **전부** 지워져요 |

Go에서는 하려는 일에 따라 함수를 골라요.

| 함수 | 언제 |
|---|---|
| `db.Exec` | 결과로 줄을 받지 않을 때. 넣기, 고치기, 지우기 |
| `db.QueryRow` | 한 줄만 받을 때. 없으면 `sql.ErrNoRows` |
| `db.Query` | 여러 줄을 받을 때 |

## 여러 줄 읽기

```go
	defer rows.Close()
	var accounts []account
	for rows.Next() {
		var a account
		if err := rows.Scan(&a.id, &a.name, &a.balance); err != nil {
			return nil, err
		}
		accounts = append(accounts, a)
	}
	return accounts, rows.Err()
```

`Next`로 한 줄씩 넘기고, `Scan`으로 변수에 담아요. 채워야 하니 주소를 넘겨요. 순서는 `SELECT`에 적은 순서와 같아야 해요. 끝나면 `rows.Err()`로 중간에 끊긴 건 아닌지 확인해요.

## 값은 꼭 `?`로 넣어요

```go
	// 절대 이렇게 하지 마세요
	db.Query("SELECT * FROM accounts WHERE name = '" + name + "'")
```

사용자가 이름 칸에 `' OR 1=1 --`를 쓰면, SQL이 "이름이 비었거나 1=1인 것"으로 바뀌어 **모두가** 나와요. 이걸 **SQL 삽입 공격**이라고 해요.

`?`를 쓰면 SQL과 값을 따로 보내요. 무슨 글자가 와도 그냥 이름으로만 다뤄요. 예제에서 확인할 수 있어요.

## 트랜잭션: 전부 아니면 전무

계좌 이체는 "빼기"와 "더하기" 두 단계예요. 하나만 되고 멈추면 돈이 생기거나 사라져요. 트랜잭션은 여러 단계를 한 묶음으로 만들어요.

```go
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback() // 이미 Commit했으면 아무 일도 하지 않는다
```

| 단계 | 뜻 |
|---|---|
| `Begin` | 묶음을 시작해요 |
| `Commit` | 전부 확정해요 |
| `Rollback` | 전부 없던 일로 해요 |

9,999원을 보내면 민수에게 먼저 더해지지만, 지영의 잔액이 0보다 작아져서 실패해요. 그러면 더한 것까지 취소돼요. 결과에서 민수가 그대로 1500원인 걸 확인하세요.

## 실행 결과

```text
== 넣기
1 민수
2 지영
같은 이름: UNIQUE constraint failed: accounts.name
== 하나 찾기
지영 3000 <nil>
없나? true
== 이상한 이름을 넣어도 안전하다
없나? true
== 묶어서 하기
500원: <nil>
9999원: 지영의 잔액이 모자란다: CHECK constraint failed: balance >= 0
== 여러 개 찾기
지영 2500
민수 1500
```

## 자주 하는 실수

- **`sql.Open`이 성공했다고 연결된 건 아니에요.** 실제 연결은 처음 쓸 때 해요. 바로 확인하려면 `db.Ping()`을 부르세요.
- **`db`를 요청마다 열고 닫아요.** `*sql.DB`는 연결 여러 개를 관리하는 것이라 프로그램에서 하나만 만들어 계속 써요. 여러 고루틴이 함께 써도 안전해요.
- **트랜잭션 안에서 `tx` 대신 `db`를 써요.** 묶음 밖에서 실행되거나, 서로 기다리다 멈춰요.

## 연습 문제

예제에 `remove(db *sql.DB, name string) (int64, error)`를 추가해 보세요. 이름으로 지우고, 지운 줄 수를 돌려줘야 해요. `result.RowsAffected()`를 쓰면 돼요.

<details>
<summary>정답</summary>

```go
func remove(db *sql.DB, name string) (int64, error) {
	result, err := db.Exec(`DELETE FROM accounts WHERE name = ?`, name)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}
```

없는 이름을 지우면 오류가 아니라 0이 나와요.

</details>

## 우리 프로젝트에서는

[level3/history.go](../../level3/history.go)가 여기서 배운 그대로예요. `CREATE TABLE IF NOT EXISTS`로 표를 만들고, `INSERT`로 명령을 저장하고, `LIKE`로 글자가 들어 있는 기록을 찾아요. 값은 모두 `?`로 넣어요.

---

[목차](../README.md) · 다음: [23장. 작은 프로젝트: 할 일 목록](../23_todo/README.md)
