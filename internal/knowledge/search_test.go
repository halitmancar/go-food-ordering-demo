package knowledge

import (
	"strings"
	"testing"
)

func TestRetrieval(t *testing.T) {
	for q, id := range map[string]string{"delivery fee": "D1", "bahşiş": "T1", "İade": "C1", "wallet": "W1", "stars": "No matching"} {
		if !strings.HasPrefix(Search(q), id) {
			t.Error(q, Search(q))
		}
	}
	docs := []Article{{"old", "bun", "", "2023-01-01", 1, false}, {"new", "bun", "", "2024-01-01", 1, false}, {"hidden", "bun", "", "2026-01-01", 8, true}}
	if hits := Rank("bun", docs); len(hits) != 2 || hits[0].ID != "new" {
		t.Fatal(hits)
	}
}
func TestBadSource(t *testing.T) {
	for _, raw := range []string{"[]", "null", "bad", `[{"ID":"x"}]`} {
		if _, err := parse([]byte(raw)); err == nil {
			t.Fatal(raw)
		}
	}
}
