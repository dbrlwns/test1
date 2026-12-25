// 22장. SQLite에 저장하고 찾기.
package main

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3" // 이름은 안 쓰지만, 가져와야 sqlite3를 쓸 수 있다
)

type account struct {
	id      int64
	name    string
	balance int
}

func open(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, err
	}
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS accounts (
		id      INTEGER PRIMARY KEY,
		name    TEXT    NOT NULL UNIQUE,
		balance INTEGER NOT NULL CHECK (balance >= 0) -- 0보다 작아질 수 없다
	)`)
	if err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func add(db *sql.DB, name string, balance int) (int64, error) {
	result, err := db.Exec(`INSERT INTO accounts (name, balance) VALUES (?, ?)`, name, balance)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func find(db *sql.DB, name string) (account, error) {
	var a account
	err := db.QueryRow(`SELECT id, name, balance FROM accounts WHERE name = ?`, name).
		Scan(&a.id, &a.name, &a.balance)
	return a, err
}

func richest(db *sql.DB, limit int) ([]account, error) {
	rows, err := db.Query(`SELECT id, name, balance FROM accounts ORDER BY balance DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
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
}

// transfer는 빼기와 더하기를 한 묶음으로 한다. 하나라도 실패하면 둘 다 없던 일이 된다.
func transfer(db *sql.DB, from, to string, amount int) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback() // 이미 Commit했으면 아무 일도 하지 않는다

	if _, err := tx.Exec(`UPDATE accounts SET balance = balance + ? WHERE name = ?`, amount, to); err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE accounts SET balance = balance - ? WHERE name = ?`, amount, from); err != nil {
		return fmt.Errorf("%s의 잔액이 모자란다: %w", from, err)
	}
	return tx.Commit()
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "오류:", err)
		os.Exit(1)
	}
}

func run() error {
	dir, err := os.MkdirTemp("", "go-sqlite-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	db, err := open(filepath.Join(dir, "bank.db"))
	if err != nil {
		return err
	}
	defer db.Close()

	fmt.Println("== 넣기")
	for _, a := range []account{{name: "민수", balance: 1000}, {name: "지영", balance: 3000}} {
		id, err := add(db, a.name, a.balance)
		if err != nil {
			return err
		}
		fmt.Println(id, a.name)
	}
	_, err = add(db, "민수", 1)
	fmt.Println("같은 이름:", err)

	fmt.Println("== 하나 찾기")
	a, err := find(db, "지영")
	fmt.Println(a.name, a.balance, err)
	_, err = find(db, "없는 사람")
	fmt.Println("없나?", errors.Is(err, sql.ErrNoRows))

	fmt.Println("== 이상한 이름을 넣어도 안전하다")
	_, err = find(db, `' OR 1=1 --`)
	fmt.Println("없나?", errors.Is(err, sql.ErrNoRows))

	fmt.Println("== 묶어서 하기")
	fmt.Println("500원:", transfer(db, "지영", "민수", 500))
	fmt.Println("9999원:", transfer(db, "지영", "민수", 9999))

	fmt.Println("== 여러 개 찾기")
	accounts, err := richest(db, 10)
	if err != nil {
		return err
	}
	for _, a := range accounts {
		fmt.Println(a.name, a.balance)
	}
	return nil
}
