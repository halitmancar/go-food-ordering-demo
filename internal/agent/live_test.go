//go:build live

package agent

import (
	"context"
	"example.com/go-food-ordering-demo/internal/tools"
	"os"
	"strings"
	"testing"
	"time"
)

func TestLiveLocal(t *testing.T) {
	model := os.Getenv("DEMO_LOCAL_MODEL")
	if model == "" || strings.HasPrefix(model, "openai:") {
		t.Skip("set DEMO_LOCAL_MODEL to an installed local model")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	s := tools.Guest("luna", time.Now())
	r := New(model, "")
	for _, step := range []struct{ question, part string }{{"Show the entire menu", "Comet bun"}, {"Please buy two Comet buns", "Type CONFIRM"}, {"Show my balance", "40 credits"}} {
		cmd, err := r.Route(ctx, s, step.question)
		if err != nil {
			t.Fatal(err)
		}
		if got := s.Run(cmd, time.Now()); !strings.Contains(got, step.part) {
			t.Fatal(cmd, got)
		}
	}
	if !s.Pending() || s.Credits != 40 {
		t.Fatal("missing proposal or unauthorized debit")
	}
}
