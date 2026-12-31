package history

import (
	sqldriver "database/sql/driver"
	"strings"

	"modernc.org/sqlite"
)

// driver는 SQLite를 여는 라이브러리의 이름이다. 윈도우에서는 SQLite를 Go로 옮긴 것을 쓴다. C 컴파일러가 없어도
// 빌드할 수 있다. 파일의 형식과 여는 설정은 맥의 것과 거의 같고, 조금 느리다.
const driver = "sqlite"

// wipe는 지운 내용이 있던 자리를 0으로 덮어쓰게 하는 설정이다. 이것이 없으면 지워도 파일 안에 글자가 남는다.
// 맥에서 쓰는 이름(_secure_delete)은 이 라이브러리가 모르고, 모른다고 알려 주지도 않는다.
const wipe = "_pragma=secure_delete(1)"

// 이 라이브러리의 LIKE는 한 글자씩 봐서 느리다. Go로 견주면 기록 235MB에서 0.92초 걸리던 것이 0.61초가 된다.
func contains(column string) string { return "exgo_contains(" + column + ", ?2)" }

func wanted(word string) string { return Clean(word) }

func init() {
	sqlite.MustRegisterDeterministicScalarFunction("exgo_contains", 2, func(_ *sqlite.FunctionContext, values []sqldriver.Value) (sqldriver.Value, error) {
		text, _ := values[0].(string)
		word, _ := values[1].(string)
		return containsFold(text, word), nil
	})
}

// containsFold는 text에 word가 들어 있는지 알려 준다. SQLite의 LIKE처럼 영어의 대소문자만 가리지 않는다.
func containsFold(text, word string) bool {
	if !strings.ContainsFunc(word, func(r rune) bool { return r < 128 && lower(byte(r)) != upper(byte(r)) }) {
		return strings.Contains(text, word) // 영어가 없으면 그대로 찾는 것이 가장 빠르다
	}
	// 첫 글자의 두 모양을 차례로, 있는 곳까지 건너뛰며 찾는다.
	for _, first := range []byte{lower(word[0]), upper(word[0])} {
		for rest := text; ; {
			i := strings.IndexByte(rest, first)
			if i < 0 || len(rest)-i < len(word) {
				break
			}
			if same(rest[i:i+len(word)], word) {
				return true
			}
			rest = rest[i+1:]
		}
	}
	return false
}

func same(a, b string) bool {
	for i := range len(b) {
		if lower(a[i]) != lower(b[i]) {
			return false
		}
	}
	return true
}

func lower(c byte) byte {
	if 'A' <= c && c <= 'Z' {
		c += 'a' - 'A'
	}
	return c
}

func upper(c byte) byte {
	if 'a' <= c && c <= 'z' {
		c -= 'a' - 'A'
	}
	return c
}
