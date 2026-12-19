package agent

import (
	"encoding/json"
	"example.com/go-food-ordering-demo/internal/tools"
	"fmt"
	"strconv"
	"strings"
)

func matchSchema() object {
	return object{"type": "object", "properties": object{"matches": object{"type": "array", "items": object{"type": "integer", "minimum": 1, "maximum": len(tools.DishNames())}}}, "required": []string{"matches"}, "additionalProperties": false}
}
func matched(raw string) (string, error) {
	var v map[string][]int
	if json.Unmarshal([]byte(raw), &v) != nil || len(v) != 1 || v["matches"] == nil {
		return "", fmt.Errorf("invalid search selection")
	}
	ids := []string{"matches"}
	seen := map[int]bool{}
	for _, id := range v["matches"] {
		if id < 1 || id > len(tools.DishNames()) || seen[id] {
			return "", fmt.Errorf("invalid dish ID")
		}
		seen[id] = true
		ids = append(ids, strconv.Itoa(id))
	}
	return strings.Join(ids, " "), nil
}
