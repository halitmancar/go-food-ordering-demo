package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestTransactions(t *testing.T) {
	now := time.Now()
	s := guest("luna", now)
	s.run("set 1 2", now)
	for _, cmd := range []string{"order", "tip 1 3", "cancel 2"} {
		before := s.account
		before.Orders = append([]order(nil), s.Orders...)
		for _, reply := range []string{"yes", "no", "CONFIRM 00000", "cart"} {
			s.run(cmd, now)
			if s.pending == nil {
				t.Fatal(cmd)
			}
			stale := "CONFIRM " + s.pending.code
			s.run(reply, now)
			s.run(stale, now)
			if !reflect.DeepEqual(before, s.account) {
				t.Fatal(cmd, reply)
			}
		}
		s.run(cmd, now)
		s.run("CONFIRM "+s.pending.code, now.Add(3*time.Minute))
		if !reflect.DeepEqual(before, s.account) {
			t.Fatal("expired")
		}
		s.run(cmd, now)
		code := "CONFIRM " + s.pending.code
		s.run(code, now)
		s.run(code, now)
		if reflect.DeepEqual(before, s.account) {
			t.Fatal(cmd)
		}
	}
	if s.Credits != 37 || len(s.Orders) != 2 || s.Orders[1].Status != "cancelled" || s.Orders[0].Tip != 3 {
		t.Fatal(s.account)
	}
}
func TestEligibility(t *testing.T) {
	now := time.Now()
	s := guest("luna", now)
	for _, cmd := range []string{"set 5 1", "set 6 1", "set 1 10", "cancel 1", "tip 1 6"} {
		s.run(cmd, now)
		if s.pending != nil || s.Cart != (cart{}) {
			t.Fatal(cmd)
		}
	}
	s.run("set 3 1", now)
	s.run("order", now)
	if s.pending != nil {
		t.Fatal("minimum")
	}
	s.run("set 1 1", now)
	if s.Cart[0] != 0 {
		t.Fatal("mixed shops")
	}
	s.run("set 4 1", now)
	s.run("order", now)
	if s.pending == nil {
		t.Fatal("checkout")
	}
	s.run("set 3 2", now)
	if total, _, ok := s.quote(); total != 21 || !ok || s.pending != nil {
		t.Fatal("fee or revision")
	}
	s.run("tip 1 1", now.Add(49*time.Hour))
	if s.pending != nil {
		t.Fatal("expired tip")
	}
	other := guest("nova", now)
	other.run("set 6 3", now)
	other.run("order", now)
	if other.pending != nil || s.Cart == other.Cart {
		t.Fatal("wallet or isolation")
	}
	for q, want := range map[string]string{"help teslimat": "D1", "help cancel": "C1", "search vegan rice": "Green bowl", "menu moon bakery": "Orbit", "repeat 1": "Comet", "show 1": "delivered"} {
		if got := s.run(q, now); !strings.Contains(got, want) {
			t.Fatal(q, got)
		}
	}
}
func TestLockout(t *testing.T) {
	now := time.Now()
	s := guest("luna", now)
	for i := 0; i < 5; i++ {
		s.run("tip", now)
		s.run("CONFIRM wrong", now)
	}
	s.run("tip", now)
	if s.pending != nil {
		t.Fatal("not locked")
	}
	s.run("tip", now.Add(6*time.Minute))
	if s.pending == nil {
		t.Fatal("still locked")
	}
}

type mock func(*http.Request) (*http.Response, error)

func (m mock) RoundTrip(req *http.Request) (*http.Response, error) { return m(req) }
func TestRouting(t *testing.T) {
	for _, model := range []string{"local", "openai:mock"} {
		for _, arg := range []string{`{"command":"order"}`, `{"command":"CONFIRM 11111"}`, `{"command":"order","approved":true}`, `{}`} {
			s := guest("luna", time.Now())
			s.run("repeat 1", time.Now())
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
			r := router{model: model, client: client, key: "mock"}
			cmd, err := r.route(context.Background(), s, "checkout")
			if arg == `{"command":"order"}` {
				if err != nil || cmd != "order" {
					t.Fatal(cmd, err)
				}
				s.run(cmd, time.Now())
				if s.pending == nil || s.Credits != 40 {
					t.Fatal("approval bypass")
				}
			} else if err == nil {
				t.Fatal(fmt.Sprint("accepted ", arg))
			}
		}
	}
}
func TestSelection(t *testing.T) {
	now := time.Now()
	s := guest("luna", now)
	for i := 0; i < 2; i++ {
		s.run("repeat 1", now)
		s.run("order", now)
		s.run("CONFIRM "+s.pending.code, now)
	}
	s.run("cancel", now)
	if s.selection != "cancel" || s.pending != nil {
		t.Fatal("expected selection")
	}
	s.run("2", now)
	if s.pending == nil {
		t.Fatal("expected approval")
	}
	s.run("CONFIRM "+s.pending.code, now)
	if s.Orders[1].Status != "cancelled" || s.Orders[2].Status != "queued" {
		t.Fatal("wrong order")
	}
}
func TestEvent(t *testing.T) {
	for _, e := range []event{{"bad", "nova", "test", 1}, {"result", "nova", "", -1}, {"result", "other", "test", 1}} {
		if _, err := encodeEvent(e); err == nil {
			t.Fatal(e)
		}
	}
	if _, err := encodeEvent(event{"approval", "luna", "test", 0}); err != nil {
		t.Fatal(err)
	}
}
