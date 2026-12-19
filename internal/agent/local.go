package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"example.com/go-food-ordering-demo/internal/tools"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
)

func (r *Router) generate(ctx context.Context, prompt string, schema object) (string, error) {
	body, err := json.Marshal(object{"model": r.model, "stream": false, "format": schema, "prompt": prompt})
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, "POST", "http://127.0.0.1:11434/api/generate", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := r.client.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return "", fmt.Errorf("local model HTTP %d", res.StatusCode)
	}
	var out struct{ Response string }
	data, err := io.ReadAll(io.LimitReader(res.Body, 1<<20+1))
	if err != nil || len(data) > 1<<20 || json.Unmarshal(data, &out) != nil {
		return "", fmt.Errorf("invalid local response")
	}

	return out.Response, nil
}

func (r *Router) local(ctx context.Context, prompt string, s *tools.Session, schema object, choices []string) (string, error) {
	var reads []string
	for _, c := range choices {
		if tools.ReadOnly(c) {
			reads = append(reads, c)
		}
	}
	inspect := object{"type": "object", "properties": object{"inspect": object{"enum": reads, "type": "string"}}, "required": []string{"inspect"}, "additionalProperties": false}
	format := object{"oneOf": []any{schema, inspect, composeTool()["parameters"], matchSchema(), citationSchema()}}
	prompt += "\nReturn a command to finish, inspect for a lookup, items for a proposed basket, matches for search or a cited answer after inspecting help. Never invent a source."
	evidence := map[string]string{}
	for i := 0; i < 5; i++ {
		raw, err := r.generate(ctx, prompt, format)
		if err != nil {
			return "", err
		}
		var obj map[string]json.RawMessage
		if json.Unmarshal([]byte(raw), &obj) != nil {
			return "", fmt.Errorf("invalid model output")
		}
		if obj["answer"] != nil {
			return citation(raw, evidence)
		}
		if len(obj) != 1 {
			return "", fmt.Errorf("expected one operation")
		}
		if obj["matches"] != nil {
			return matched(raw)
		}
		if obj["items"] != nil {
			return compose(raw)
		}
		if obj["inspect"] == nil {
			return verified(raw, choices)
		}
		var cmd string
		if json.Unmarshal(obj["inspect"], &cmd) != nil || !tools.ReadOnly(cmd) || !slices.Contains(reads, cmd) {
			return "", fmt.Errorf("invalid inspection")
		}
		result := s.Read(cmd)
		if strings.HasPrefix(cmd, "help ") {
			recordEvidence(evidence, result)
		}
		prompt += fmt.Sprintf("\nLookup %q returned %q", cmd, result)
	}
	return "", fmt.Errorf("tool turn limit reached")
}
