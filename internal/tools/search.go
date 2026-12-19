package tools

import (
	"fmt"
	"strconv"
	"strings"
)

var synonyms = map[string][]string{
	"dessert": {"sweet"}, "tatlı": {"sweet"}, "pastries": {"pastry"}, "hamur": {"pastry"},
	"plant-based": {"vegan"}, "bitkisel": {"vegan"}, "beverage": {"drink"}, "içecek": {"drink"},
	"pirinç": {"rice"}, "çorba": {"soup"}, "fırın": {"bakery"}, "soğuk": {"ice"},
}

func termMatches(text, word string) bool {
	word = strings.Trim(word, "?.,!")
	if word != "" && strings.Contains(text, word) {
		return true
	}
	for _, alias := range synonyms[word] {
		if strings.Contains(text, alias) {
			return true
		}
	}
	return false
}
func (s *Session) matches(line string) string {
	var rows []string
	var ids []int
	for _, v := range strings.Fields(line)[1:] {
		id, err := strconv.Atoi(v)
		if err != nil || id < 1 || id > len(menu) {
			return "Invalid match"
		}
		d := menu[id-1]
		ids = append(ids, id-1)
		rows = append(rows, fmt.Sprintf("%d %s / %s / %d credits / %s / available=%t", id, d.Shop, d.Name, d.Price, d.Tags, d.Available))
	}
	s.Result = Outcome{Kind: "catalog", Matches: ids}
	if len(rows) == 0 {
		return "No matches"
	}
	return strings.Join(rows, "\n")
}
