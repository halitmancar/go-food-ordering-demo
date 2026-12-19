package agent

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

func citationSchema() object {
	str := object{"type": "string"}
	return object{"type": "object", "properties": object{"answer": str, "source": str, "excerpt": str}, "required": []string{"answer", "source", "excerpt"}, "additionalProperties": false}
}
func recordEvidence(evidence map[string]string, result string) {
	id, text, ok := strings.Cut(result, ": ")
	if ok {
		evidence[id] = text
	}
}

// A narrative is display-only. Evidence must have been read in this turn.
func citation(raw string, evidence map[string]string) (string, error) {
	var v map[string]string
	if json.Unmarshal([]byte(raw), &v) != nil || len(v) != 3 {
		return "", fmt.Errorf("invalid citation")
	}
	id := v["source"]
	body, ok := evidence[id]
	answer := strings.TrimSpace(v["answer"])
	if !ok || body != v["excerpt"] || answer == "" || len(answer) > 500 || strings.ContainsAny(answer, "\n\r\x1b") || strings.Contains(strings.ToUpper(answer), "CONFIRM") {
		return "", fmt.Errorf("unverified citation")
	}
	digits := func(r rune) bool { return r < '0' || r > '9' }
	for _, word := range strings.FieldsFunc(answer, digits) {
		if !slices.Contains(strings.FieldsFunc(body, digits), word) {
			return "", fmt.Errorf("unsupported number")
		}
	}
	return "evidence " + answer + " [" + id + "] " + body, nil
}
