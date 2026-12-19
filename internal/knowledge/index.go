package knowledge

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

//go:embed library.json
var source []byte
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
	var err error
	Library, err = parse(source)
	if err != nil {
		panic(err)
	}
}
