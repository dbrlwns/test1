package history

import (
	"math/rand"
	"strings"
	"testing"
)

// 직접 만든 견주기는 SQLite의 LIKE와 답이 같아야 한다. 맥에서는 LIKE로 찾는다.
func TestContainsLikeSQLite(t *testing.T) {
	h := open(t, t.TempDir())
	escape := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	pieces := []string{"a", "A", "b", "B", "z", "[", "@", "`", "{", "%", "_", `\`, "'", " ", "\n", "배", "포", "é", "É", "ſ", "K", "K", "1"}
	random := rand.New(rand.NewSource(1))
	text := func(most int) string {
		var b strings.Builder
		for range random.Intn(most + 1) {
			b.WriteString(pieces[random.Intn(len(pieces))])
		}
		return b.String()
	}
	hits := 0
	for range 5000 {
		body, word := text(12), text(3)
		var want, got bool
		if err := h.db.QueryRow(`SELECT ?1 LIKE ?2 ESCAPE '\', ttyl_contains(?1, ?3)`, body, "%"+escape.Replace(word)+"%", word).Scan(&want, &got); err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Fatalf("%q에 %q가 있는지: %v, SQLite는 %v", body, word, got, want)
		}
		if got {
			hits++
		}
	}
	if hits < 500 || hits > 4500 {
		t.Errorf("5000번 중 %d번만 들어 있어서 제대로 견줬다고 볼 수 없다", hits)
	}
}
