package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

type providerConfig struct{ APIKey string }
type object = map[string]any
type router struct {
	model   string
	client  *http.Client
	key     string
	history []string
}

func (r *router) route(ctx context.Context, s *session, input string) (string, error) {
	choices := s.actions()
	schema := object{"type": "object", "properties": object{"command": object{"type": "string", "enum": choices}}, "required": []string{"command"}, "additionalProperties": false}
	prompt := fmt.Sprintf("Choose one operation. set ITEM QUANTITY replaces a cart quantity. repeat ID replaces cart. order proposes checkout. tip ORDER AMOUNT and cancel ORDER require separate approval. Never approve. Use unknown if unclear. Handle Turkish and English. Menu:\n%s\nProfile: %s\nCart: %s\nOrders: %s\nPrevious requests and commands: %q\nRequest: %q", s.run("menu", time.Now()), s.execute("profile", false, time.Now()), s.execute("cart", false, time.Now()), s.execute("orders", false, time.Now()), r.history, input)
	var raw string
	if model, cloud := strings.CutPrefix(r.model, "openai:"); cloud {
		if r.key == "" || model == "" {
			return "", fmt.Errorf("missing model or OPENAI_API_KEY")
		}
		api := NewOpenAI(providerConfig{r.key}, r.client)
		result, err := api.Respond(ctx, object{"model": model, "store": false, "input": prompt, "parallel_tool_calls": false, "tool_choice": "required", "tools": []object{{"type": "function", "name": "dispatch", "strict": true, "parameters": schema}}})
		if err != nil {
			return "", err
		}
		calls, err := result.FunctionCalls()
		if err != nil || len(calls) != 1 || calls[0].Name != "dispatch" {
			return "", fmt.Errorf("expected one dispatch call")
		}
		raw = calls[0].Arguments
	} else {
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
		raw = out.Response
	}
	var args map[string]string
	if json.Unmarshal([]byte(raw), &args) != nil || len(args) != 1 || !slices.Contains(choices, args["command"]) {
		return "", fmt.Errorf("invalid tool arguments")
	}
	cmd := args["command"]
	r.history = append(r.history, input+" -> "+cmd)
	if len(r.history) > 6 {
		r.history = r.history[1:]
	}
	return cmd, nil
}

func main() {
	model := ""
	structured := flag.Bool("json", false, "emit JSON lines")
	flag.Parse()
	if flag.NArg() > 0 {
		model = flag.Arg(0)
	}
	r := router{model: model, client: &http.Client{Timeout: 60 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
	if strings.HasPrefix(model, "openai:") {
		r.key = os.Getenv("OPENAI_API_KEY")
	}
	users := map[string]*session{"luna": guest("luna", time.Now()), "nova": guest("nova", time.Now())}
	s := users["luna"]
	in := bufio.NewScanner(os.Stdin)
	for in.Scan() {
		line := strings.TrimSpace(in.Text())
		if line == "quit" {
			return
		}
		if name, ok := strings.CutPrefix(line, "guest "); ok {
			s.pending = nil
			s.selection = ""
			if users[name] == nil {
				emit(*structured, s, "Choose luna or nova")
				continue
			}
			s = users[name]
			r.history = nil
			line = "/profile"
		}
		if strings.HasPrefix(strings.ToUpper(line), "CONFIRM") || line == "no" || line == "reject" {
			emit(*structured, s, s.run(line, time.Now()))
			continue
		}
		s.pending = nil
		_, numberErr := strconv.Atoi(line)
		if model != "" && !(s.selection != "" && numberErr == nil) && !strings.HasPrefix(line, "/") {
			cmd, err := r.route(context.Background(), s, line)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				continue
			}
			line = cmd
			if !*structured {
				fmt.Println("Tool:", line)
			}
		} else {
			line = strings.ToLower(strings.TrimPrefix(line, "/"))
		}
		emit(*structured, s, s.run(line, time.Now()))
	}
	if err := in.Err(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func emit(structured bool, s *session, msg string) {
	if !structured {
		fmt.Println(msg)
		return
	}
	phase := "result"
	if s.pending != nil {
		phase = "approval"
	} else if s.selection != "" {
		phase = "selection"
	}
	data, err := encodeEvent(event{phase, s.Name, msg, s.Credits})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}
	fmt.Println(string(data))
}

type event struct {
	Phase   string `json:"phase"`
	Guest   string `json:"guest"`
	Message string `json:"message"`
	Credits int    `json:"credits"`
}

func encodeEvent(e event) ([]byte, error) {
	if !slices.Contains([]string{"result", "approval", "selection"}, e.Phase) || (e.Guest != "luna" && e.Guest != "nova") || e.Message == "" || e.Credits < 0 {
		return nil, fmt.Errorf("invalid event")
	}
	return json.Marshal(e)
}
