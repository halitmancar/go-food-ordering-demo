package tools

import (
	"example.com/go-food-ordering-demo/internal/mock"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"
)

func TestExternalData(t *testing.T) {
	files := fstest.MapFS{}
	for _, name := range []string{"baskets", "catalog", "guests", "history", "library"} {
		path := name + ".json"
		raw, err := mock.Files.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		files[path] = &fstest.MapFile{Data: raw}
	}
	if _, err := loadData(files); err != nil {
		t.Fatal(err)
	}
	for path, orig := range files {
		files[path] = &fstest.MapFile{Data: []byte("null")}
		if _, err := loadData(files); err == nil {
			t.Fatal(path)
		}
		files[path] = orig
	}
}
func TestLatestByTime(t *testing.T) {
	now := time.Now()
	s := Guest("luna", now)
	s.Orders = append(s.Orders, s.Orders[0])
	if !strings.Contains(s.Run("latest", now), "shared") {
		t.Fatal("ambiguous timestamp")
	}
	s.Orders[1].Placed = now.Add(-72 * time.Hour)
	if !strings.HasPrefix(s.Run("latest", now), "#1 ") {
		t.Fatal("ignored timestamp")
	}
	if !strings.Contains(s.Run("search bitkisel pirinç", now), "Green bowl") {
		t.Fatal("alias")
	}
}
func TestSettlementIsolation(t *testing.T) {
	now := time.Now()
	s := Guest("luna", now)
	for _, cmd := range []string{"buy comet bun", "cancel 2", "tip 1 2"} {
		s.Run(cmd, now)
		if s.pending == nil {
			t.Fatal(cmd)
		}
		code := "CONFIRM " + s.pending.code
		var wg sync.WaitGroup
		for i := 0; i < 12; i++ {
			wg.Add(1)
			go func() { defer wg.Done(); s.Run(code, now) }()
		}
		wg.Wait()
	}
	if s.Credits != 38 || len(s.Orders) != 2 || s.Orders[0].Tip != 2 || s.Orders[1].Status != "cancelled" {
		t.Fatal(s.account)
	}
	s.Run("tip 1 1", now)
	s.Orders[0].Tip = 3
	approve(t, s, now)
	if s.Credits != 38 {
		t.Fatal("receipt changed")
	}
}

func TestNewestCancellation(t *testing.T) {
	now := time.Now()
	s := Guest("luna", now)
	if err := s.Load(strings.NewReader(`{"Credits":40,"Queued":[[1],[2]]}`), now); err != nil {
		t.Fatal(err)
	}
	s.Run("cancel latest", now)
	if s.Pending() || !s.Selecting() {
		t.Fatal("time tie should require selection")
	}
	s.Run("2", now)
	approve(t, s, now)
	if s.Orders[1].Status != "cancelled" || s.Orders[2].Status != "queued" {
		t.Fatal(s.Orders)
	}
}
