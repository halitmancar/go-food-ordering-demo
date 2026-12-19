package agent

import (
	"context"
	"encoding/json"
	"example.com/go-food-ordering-demo/internal/tools"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"
)

type providerConfig struct{ APIKey string }
type object = map[string]any
type Router struct {
	model   string
	client  *http.Client
	key     string
	history []string
}

func (r *Router) Route(ctx context.Context, s *tools.Session, input string) (string, error) {
	if strings.TrimSpace(input) == "" {
		return "", fmt.Errorf("empty request")
	}
	choices := s.Actions()
	schema := object{"type": "object", "properties": object{"command": object{"type": "string", "enum": choices}}, "required": []string{"command"}, "additionalProperties": false}
	prompt := fmt.Sprintf("Choose one operation. set ITEM QUANTITY replaces a cart quantity. repeat ID replaces cart. order proposes checkout. tip ORDER AMOUNT and cancel ORDER require separate approval. Use compose for multiple items when available. Use buy for a named dish. For policies inspect help first, then cite the full excerpt and source ID with a short answer. Use match for semantic search. Use outside for unrelated requests. Never approve. Use unknown if unclear. Handle Turkish and English. Menu:\n%s\nProfile: %s\nCart: %s\nOrders: %s\nPrevious requests and commands: %q\nRequest: %q", s.Read("menu"), s.Read("profile"), s.Read("cart"), s.Read("orders"), r.history, input)
	var raw string
	if model, cloud := strings.CutPrefix(r.model, "openai:"); cloud {
		if r.key == "" || model == "" {
			return "", fmt.Errorf("missing model or OPENAI_API_KEY")
		}
		api := NewOpenAI(providerConfig{r.key}, r.client)
		var err error
		raw, err = loop(ctx, api, model, prompt, s, schema)

		if err != nil {
			return "", err
		}
	} else {
		var err error
		raw, err = r.local(ctx, prompt, s, schema, choices)
		if err != nil {
			return "", err
		}
	}
	cmd := raw
	r.history = append(r.history, input+" -> "+cmd)
	if len(r.history) > 6 {
		r.history = r.history[1:]
	}
	return cmd, nil
}

func New(model, key string) *Router {
	return &Router{model: model, key: key, client: &http.Client{Timeout: 60 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}
func (r *Router) Reset() { r.history = nil }

func loop(ctx context.Context, api *OpenAI, model, prompt string, s *tools.Session, schema object) (string, error) {
	var reads []string
	for _, cmd := range s.Actions() {
		if tools.ReadOnly(cmd) {
			reads = append(reads, cmd)
		}
	}
	lookup := object{"type": "object", "properties": object{"command": object{"type": "string", "enum": reads}}, "required": []string{"command"}, "additionalProperties": false}
	evidence := map[string]string{}
	defs := []object{composeTool(), {"type": "function", "name": "match", "description": "Select dish IDs by meaning from the catalog for a search request.", "strict": true, "parameters": matchSchema()}, {"type": "function", "name": "cite", "description": "Answer a guide question after inspect using the source ID and exact excerpt.", "strict": true, "parameters": citationSchema()},
		{"type": "function", "name": "inspect", "description": "Read shop or policy details before deciding. Use dispatch to finish.", "strict": true, "parameters": lookup},
		{"type": "function", "name": "dispatch", "description": "Choose the final command for the terminal.", "strict": true, "parameters": schema},
	}
	defs = append(defs, transactionTools()...)
	input := []any{object{"role": "user", "content": prompt}}
	for turn := 0; turn < 5; turn++ {
		result, err := api.Respond(ctx, object{"model": model, "store": false, "input": input, "parallel_tool_calls": false, "tool_choice": "required", "tools": defs})
		if err != nil {
			return "", err
		}
		calls, err := result.FunctionCalls()
		if err != nil || len(calls) != 1 {
			return "", fmt.Errorf("expected one tool call")
		}
		call := calls[0]
		switch call.Name {
		case "checkout", "gratuity", "void_order":
			return transaction(call.Name, call.Arguments, s.Actions())
		}
		if call.Name == "match" {
			return matched(call.Arguments)
		}
		if call.Name == "cite" {
			return citation(call.Arguments, evidence)
		}
		if call.Name == "compose" {
			return compose(call.Arguments)
		}
		if call.Name == "dispatch" {
			return verified(call.Arguments, s.Actions())
		}
		var args map[string]string
		if call.Name != "inspect" || call.CallID == "" || json.Unmarshal([]byte(call.Arguments), &args) != nil || len(args) != 1 || !slices.Contains(reads, args["command"]) {
			return "", fmt.Errorf("invalid inspection")
		}
		for _, item := range result.Output {
			input = append(input, item)
		}
		resultText := s.Read(args["command"])
		if strings.HasPrefix(args["command"], "help ") {
			recordEvidence(evidence, resultText)
		}
		input = append(input, object{"type": "function_call_output", "call_id": call.CallID, "output": resultText})
	}
	return "", fmt.Errorf("tool turn limit reached")
}
