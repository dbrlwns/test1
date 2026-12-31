package history

import (
	"strings"

	_ "github.com/mattn/go-sqlite3"
)

// driver는 SQLite를 여는 라이브러리의 이름이다. 맥에서는 SQLite의 C 코드를 그대로 컴파일한 것을 쓴다.
const driver = "sqlite3"

// wipe는 지운 내용이 있던 자리를 0으로 덮어쓰게 하는 설정이다. 이것이 없으면 지워도 파일 안에 글자가 남는다.
const wipe = "_secure_delete=on"

func contains(column string) string { return column + ` LIKE ?2 ESCAPE '\'` }

// wanted는 LIKE에 넘길 모양이다. LIKE에서 %와 _는 "아무 글자"라는 뜻이라, 글자 그대로 찾도록 바꾼다.
func wanted(word string) string {
	return "%" + strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(Clean(word)) + "%"
}
