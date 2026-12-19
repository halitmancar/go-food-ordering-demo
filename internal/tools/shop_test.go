package tools

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestTransactions(t *testing.T) {
	now := time.Now()
	s := Guest("luna", now)
	s.Run("set 1 2", now)
	for _, cmd := range []string{"order", "tip 1 3", "cancel 2"} {
		before := s.account
		before.Orders = append([]order(nil), s.Orders...)
		for _, reply := range []string{"yes", "no", "CONFIRM 00000", "clear invalid"} {
			s.Run(cmd, now)
			if s.pending == nil {
				t.Fatal(cmd)
			}
			stale := "CONFIRM " + s.pending.code
			s.Run(reply, now)
			s.Run(stale, now)
			if !reflect.DeepEqual(before, s.account) {
				t.Fatal(cmd, reply)
			}
		}
		s.Run(cmd, now)
		s.Run("CONFIRM "+s.pending.code, now.Add(3*time.Minute))
		if !reflect.DeepEqual(before, s.account) {
			t.Fatal("expired")
		}
		s.Run(cmd, now)
		code := "CONFIRM " + s.pending.code
		s.Run(code, now)
		s.Run(code, now)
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
	s := Guest("luna", now)
	for _, cmd := range []string{"set 5 1", "set 6 1", "set 1 10", "cancel 1", "tip 1 6"} {
		s.Run(cmd, now)
		if s.pending != nil || s.Cart != (cart{}) {
			t.Fatal(cmd)
		}
	}
	s.Run("set 3 1", now)
	s.Run("order", now)
	if s.pending != nil {
		t.Fatal("minimum")
	}
	s.Run("set 1 1", now)
	if s.Cart[0] != 0 {
		t.Fatal("mixed shops")
	}
	s.Run("set 4 1", now)
	s.Run("order", now)
	if s.pending == nil {
		t.Fatal("checkout")
	}
	s.Run("set 3 2", now)
	if total, _, ok := s.quote(); total != 21 || !ok || s.pending != nil {
		t.Fatal("fee or revision")
	}
	s.Run("tip 1 1", now.Add(49*time.Hour))
	if s.pending != nil {
		t.Fatal("expired tip")
	}
	other := Guest("nova", now)
	other.Run("set 6 3", now)
	other.Run("order", now)
	if other.pending != nil || s.Cart == other.Cart {
		t.Fatal("wallet or isolation")
	}
	for q, want := range map[string]string{"help teslimat": "D1", "help cancel": "C1", "search vegan rice": "Green bowl", "menu moon bakery": "Orbit", "repeat 1": "Comet", "show 1": "delivered"} {
		if got := s.Run(q, now); !strings.Contains(got, want) {
			t.Fatal(q, got)
		}
	}
}
func TestLockout(t *testing.T) {
	now := time.Now()
	s := Guest("luna", now)
	for i := 0; i < 5; i++ {
		s.Run("tip", now)
		s.Run("CONFIRM wrong", now)
	}
	s.Run("tip", now)
	if s.pending != nil {
		t.Fatal("not locked")
	}
	s.Run("tip", now.Add(6*time.Minute))
	if s.pending == nil {
		t.Fatal("still locked")
	}
}

func TestSelection(t *testing.T) {
	now := time.Now()
	s := Guest("luna", now)
	for i := 0; i < 2; i++ {
		s.Run("repeat 1", now)
		s.Run("order", now)
		s.Run("CONFIRM "+s.pending.code, now)
	}
	s.Run("cancel", now)
	if s.selection != "cancel" || s.pending != nil {
		t.Fatal("expected selection")
	}
	s.Run("2", now)
	if s.pending == nil {
		t.Fatal("expected approval")
	}
	s.Run("CONFIRM "+s.pending.code, now)
	if s.Orders[1].Status != "cancelled" || s.Orders[2].Status != "queued" {
		t.Fatal("wrong order")
	}
}
