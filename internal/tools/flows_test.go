package tools

import (
	"strings"
	"sync"
	"testing"
	"time"
)

func approve(t *testing.T, s *Session, now time.Time) {
	t.Helper()
	if !s.Pending() {
		t.Fatal("missing approval")
	}
	s.Run("CONFIRM "+s.pending.code, now)
}
func TestRevisionAndConcurrency(t *testing.T) {
	now := time.Now()
	s := Guest("luna", now)
	s.Run("buy pastry", now)
	if !s.Selecting() {
		t.Fatal("missing disambiguation")
	}
	s.Run("orbit roll", now)
	stale := s.pending.code
	s.Run("revise 2 comet bun, 1 orbit roll", now)
	fresh := s.pending.code
	if stale == fresh {
		t.Fatal("code reused")
	}
	s.Run("cart", now)
	if !s.Pending() {
		t.Fatal("read discarded proposal")
	}
	s.Run("CONFIRM "+stale, now)
	if s.Credits != 40 || s.Pending() {
		t.Fatal("stale proposal")
	}
	s.Run("order", now)
	code := s.pending.code
	var wg sync.WaitGroup
	for i := 0; i < 24; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); s.Run("CONFIRM "+code, now) }()
	}
	wg.Wait()
	if len(s.Orders) != 2 || s.Credits != 24 || s.Bonus != 0 {
		t.Fatal(s.account)
	}
	s.Run("cancel 2", now)
	approve(t, s, now)
	if s.Credits != 40 || s.Bonus != 3 {
		t.Fatal("refund split")
	}
}
func TestBoundApproval(t *testing.T) {
	now := time.Now()
	s := Guest("luna", now)
	s.Run("buy comet bun", now)
	s.Cart[0]++
	approve(t, s, now)
	if len(s.Orders) != 1 {
		t.Fatal("changed basket")
	}
	s.Run("order", now)
	s.Credits = 3
	approve(t, s, now)
	if len(s.Orders) != 1 {
		t.Fatal("balance not rechecked")
	}
	s.Run("tip 1 1", now)
	s.Orders[0].Delivered = now.Add(-50 * time.Hour)
	approve(t, s, now)
	if s.Orders[0].Tip != 0 {
		t.Fatal("delivery window")
	}
}
func TestGatesAndTips(t *testing.T) {
	now := time.Now()
	s := Guest("luna", now)
	if !strings.Contains(s.Run("buy midnight cordial", now), "verification") || s.Pending() {
		t.Fatal("age")
	}
	if s.Run("search sweet vegan", now) != "No matches" {
		t.Fatal("mixed dish search")
	}
	for _, cmd := range []string{"tip 1 2", "tip 1 3"} {
		s.Run(cmd, now)
		approve(t, s, now)
	}
	s.Run("tip 1 1", now)
	if s.Pending() || s.Credits != 35 || !strings.Contains(s.Run("tips", now), "tip 5") {
		t.Fatal("cumulative cap")
	}
	for _, raw := range []string{`{"Credits":1,"Bonus":2}`, `{"Basket":[12]}`, `{"unknown":true}`, `{}{}`} {
		if s.Load(strings.NewReader(raw), now) == nil || s.Credits != 35 {
			t.Fatal(raw)
		}
	}
}

func TestClarifyKeepsBasket(t *testing.T) {
	s := Guest("luna", time.Now())
	s.Run("buy 2 pastry, 1 comet bun", time.Now())
	s.Run("menu", time.Now())
	s.Run("orbit roll", time.Now())
	if !s.Pending() || s.Cart != (cart{1, 2}) {
		t.Fatal(s.Cart)
	}
}
