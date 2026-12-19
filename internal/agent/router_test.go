package agent

import (
	"context"
	"encoding/json"
	"example.com/go-food-ordering-demo/internal/tools"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type mock func(*http.Request) (*http.Response, error)

func (m mock) RoundTrip(req *http.Request) (*http.Response, error) { return m(req) }
func TestRouting(t *testing.T) {
	for _, model := range []string{"local", "openai:mock"} {
		for _, arg := range []string{`{"command":"order"}`, `{"command":"CONFIRM 11111"}`, `{"command":"order","approved":true}`, `{}`} {
			s := tools.Guest("luna", time.Now())
			s.Run("repeat 1", time.Now())
			client := &http.Client{Transport: mock(func(req *http.Request) (*http.Response, error) {
				var payload object
				if json.NewDecoder(req.Body).Decode(&payload) != nil {
					t.Fatal("bad request")
				}
				body := object{"response": arg}
				if model != "local" {
					if payload["tools"] == nil {
						t.Fatal("missing tools")
					}
					body = object{"status": "completed", "output": []FunctionCall{{Name: "dispatch", Type: "function_call", Arguments: arg}}}
				} else if payload["format"] == nil {
					t.Fatal("missing schema")
				}
				data, _ := json.Marshal(body)
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(data)))}, nil
			})}
			r := Router{model: model, client: client, key: "mock"}
			cmd, err := r.Route(context.Background(), s, "checkout")
			if arg == `{"command":"order"}` {
				if err != nil || cmd != "order" {
					t.Fatal(cmd, err)
				}
				s.Run(cmd, time.Now())
				if !s.Pending() || s.Credits != 40 {
					t.Fatal("approval bypass")
				}
			} else if err == nil {
				t.Fatal(fmt.Sprint("accepted ", arg))
			}
		}
	}
}
func TestInspectionLoop(t *testing.T) {
	for _, mode := range []string{"ok", "write", "loop", "multiple"} {
		turns := 0
		client := &http.Client{Transport: mock(func(req *http.Request) (*http.Response, error) {
			turns++
			var payload object
			if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
				t.Fatal(err)
			}
			call := FunctionCall{Name: "inspect", CallID: "demo", Type: "function_call", Arguments: `{"command":"help delivery"}`}
			if mode == "write" {
				call.Arguments = `{"command":"clear"}`
			}
			if mode == "ok" && turns == 2 {
				if !strings.Contains(fmt.Sprint(payload["input"]), "D1:") {
					t.Fatal("missing tool result")
				}
				call.Name = "dispatch"
			}
			calls := []FunctionCall{call}
			if mode == "multiple" {
				calls = append(calls, call)
			}
			data, _ := json.Marshal(object{"status": "completed", "output": calls})
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(data)))}, nil
		})}
		r := Router{model: "openai:mock", key: "mock", client: client}
		s := tools.Guest("nova", time.Now())
		if _, err := r.Route(context.Background(), s, " "); err == nil || turns != 0 {
			t.Fatal("empty prompt")
		}
		cmd, err := r.Route(context.Background(), s, "delivery price?")
		if mode == "ok" {
			if err != nil || cmd != "help delivery" || turns != 2 {
				t.Fatal(cmd, err)
			}
		} else if err == nil || turns > 5 {
			t.Fatal(mode, turns)
		}
	}
}
func TestCompose(t *testing.T) {
	for _, raw := range []string{`{"items":[]}`, `{"items":[{"dish":"comet bun","quantity":0}]}`, `{"items":[{"dish":"comet bun","quantity":1}],"confirm":true}`} {
		if _, err := compose(raw); err == nil {
			t.Fatal(raw)
		}
	}
	cmd, err := compose(`{"items":[{"dish":"green bowl","quantity":1},{"dish":"lime fizz","quantity":1}]}`)
	now := time.Now()
	s := tools.Guest("luna", now)
	if err != nil || !strings.Contains(s.Run(cmd, now), "14 credits") || !s.Pending() || s.Credits != 40 {
		t.Fatal(cmd, err)
	}
}
