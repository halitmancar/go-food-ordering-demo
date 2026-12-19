package knowledge

import (
	"encoding/json"
	"example.com/go-food-ordering-demo/internal/mock"
	"fmt"
	"strings"
	"time"
)

var Library []Article

func parse(data []byte) ([]Article, error) {
	var docs []Article
	if err := json.Unmarshal(data, &docs); err != nil {
		return nil, err
	}
	ids := map[string]bool{}
	for _, d := range docs {
		_, err := time.Parse("2006-01-02", d.Updated)
		if err != nil || ids[d.ID] || d.ID == "" || len(strings.Fields(d.Keywords)) == 0 || strings.TrimSpace(d.Body) == "" || d.Priority < 1 {
			return nil, fmt.Errorf("invalid article %q", d.ID)
		}
		ids[d.ID] = true
	}
	if len(docs) == 0 {
		return nil, fmt.Errorf("empty library")
	}
	return docs, nil
}
func init() {
	source, err := mock.Files.ReadFile("library.json")
	if err != nil {
		panic(err)
	}
	Library, err = parse(source)
	if err != nil {
		panic(err)
	}
}

func Decode(data []byte) ([]Article, error) { return parse(data) }
