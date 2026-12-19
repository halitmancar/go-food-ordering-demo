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

func TestGroundedTurns(t *testing.T) {
	for _, model := range []string{"local", "openai:mock"} {
		for _, bad := range []bool{false, true} {
			s := tools.Guest("luna", time.Now())
			turn := 0
			r := New(model, "mock")
			r.client.Transport = mock(func(req *http.Request) (*http.Response, error) {
				turn++
				payload, _ := io.ReadAll(req.Body)
				if turn == 2 && !strings.Contains(string(payload), "D1:") {
					t.Fatal("lookup not forwarded")
				}
				op := "inspect"
				args := object{"command": "help delivery"}
				if turn == 2 {
					op = "cite"
					args = object{"source": "D1", "answer": "Free at 16 credits.", "excerpt": strings.TrimPrefix(s.Read("help delivery"), "D1: ")}
					if bad {
						args["excerpt"] = "Invented"
					}
				} else if model == "local" {
					args = object{"inspect": "help delivery"}
				}
				raw, _ := json.Marshal(args)
				body := object{"response": string(raw)}
				if model != "local" {
					body = object{"status": "completed", "output": []FunctionCall{{Name: op, CallID: "lookup", Type: "function_call", Arguments: string(raw)}}}
				}
				data, _ := json.Marshal(body)
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(data)))}, nil
			})
			cmd, err := r.Route(context.Background(), s, "When is shipping free?")
			if turn != 2 || (err != nil) != bad || !bad && !strings.Contains(cmd, "[D1]") {
				t.Fatal(model, bad, cmd, err)
			}
		}
	}
}
func TestSearchAndEvidenceLimits(t *testing.T) {
	for _, raw := range []string{`{"matches":[0]}`, `{"matches":[2,2]}`, `{"matches":[8]}`, `{"matches":[],"approve":true}`} {
		if _, err := matched(raw); err == nil {
			t.Fatal(raw)
		}
	}
	cmd, err := matched(`{"matches":[2,3]}`)
	if err != nil || cmd != "matches 2 3" {
		t.Fatal(cmd, err)
	}
	for _, answer := range []string{"CONFIRM 12345", "99 credits", ""} {
		raw, _ := json.Marshal(object{"answer": answer, "source": "x", "excerpt": "2 credits"})
		if _, err := citation(string(raw), map[string]string{"x": "2 credits"}); err == nil {
			t.Fatal(fmt.Sprint(answer))
		}
	}
}
func TestLocalComposeAfterRead(t *testing.T) {
	s := tools.Guest("luna", time.Now())
	r := New("local", "")
	n := 0
	r.client.Transport = mock(func(req *http.Request) (*http.Response, error) {
		n++
		result := `{"inspect":"menu"}`
		if n == 2 {
			result = `{"items":[{"dish":"green bowl","quantity":1},{"dish":"lime fizz","quantity":1}]}`
		}
		data, _ := json.Marshal(object{"response": result})
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(data)))}, nil
	})
	cmd, err := r.Route(context.Background(), s, "Order a bowl and a drink")
	if err != nil || n != 2 || !strings.Contains(s.Run(cmd, time.Now()), "14 credits") || !s.Pending() || s.Credits != 40 {
		t.Fatal(err, cmd)
	}
}
func TestTransactionTools(t *testing.T) {
	s := tools.Guest("luna", time.Now())
	for _, tc := range []struct{ name, raw, want string }{
		{"checkout", "{}", "order"},
		{"gratuity", `{"order":1,"credits":3}`, "tip 1 3"},
		{"gratuity", `{"order":1,"credits":6}`, ""},
		{"void_order", `{"order":1}`, ""},
		{"checkout", `{"approve":1}`, ""},
	} {
		cmd, err := transaction(tc.name, tc.raw, s.Actions())
		if cmd != tc.want || (err != nil) != (tc.want == "") {
			t.Fatal(tc, err)
		}
	}
}
