package knowledge

import (
	"slices"
	"sort"
	"strings"
	"time"
)

type Article struct {
	ID, Keywords, Body, Updated string
	Priority                    int
	Archived                    bool
}

func Rank(query string, docs []Article) []Article {
	type hit struct {
		doc   Article
		score int
	}
	var hits []hit
	for _, d := range docs {
		if d.Archived {
			continue
		}
		if _, err := time.Parse("2006-01-02", d.Updated); err != nil {
			continue
		}
		score := 0
		for _, word := range strings.Fields(strings.ToLower(query)) {
			if slices.Contains(strings.Fields(d.Keywords), strings.Trim(word, "?.,!")) {
				score++
			}
		}
		if score > 0 {
			hits = append(hits, hit{d, score})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool {
		a, b := hits[i], hits[j]
		if a.score != b.score {
			return a.score > b.score
		}
		if a.doc.Priority != b.doc.Priority {
			return a.doc.Priority > b.doc.Priority
		}
		return a.doc.Updated > b.doc.Updated
	})
	var result []Article
	for _, h := range hits {
		result = append(result, h.doc)
	}
	return result
}
func Search(q string) string {
	hits := Rank(q, Library)
	if len(hits) == 0 {
		return "No matching guide entry"
	}
	return hits[0].ID + ": " + hits[0].Body
}
