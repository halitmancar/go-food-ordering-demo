package tools

import (
	"encoding/json"
	"example.com/go-food-ordering-demo/internal/knowledge"
	"example.com/go-food-ordering-demo/internal/mock"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"
	"sync"
	"time"
)

type profile struct {
	Name, Zone     string
	Credits, Bonus int
	Verified       bool
}
type record struct {
	Guest           string
	Items           []int
	Total, HoursAgo int
}
type dataset struct {
	dishes   []dish
	profiles []profile
	baskets  map[string][]int
	history  []record
	articles []knowledge.Article
}

var defaults dataset
var menu []dish
var configuration sync.Mutex

func loadData(files fs.FS) (dataset, error) {
	var d dataset
	for file, dst := range map[string]any{"catalog": &d.dishes, "guests": &d.profiles, "history": &d.history, "baskets": &d.baskets} {
		raw, err := fs.ReadFile(files, file+".json")
		if err != nil {
			return d, err
		}
		if err = json.Unmarshal(raw, dst); err != nil {
			return d, fmt.Errorf("%s: %w", file, err)
		}
	}
	raw, err := fs.ReadFile(files, "library.json")
	if err != nil {
		return d, err
	}
	d.articles, err = knowledge.Decode(raw)
	if err != nil {
		return d, err
	}
	if len(d.dishes) != len(cart{}) || len(d.profiles) != 2 || len(d.baskets) != 2 {
		return d, fmt.Errorf("unexpected dataset size")
	}
	seen := map[string]bool{}
	for _, v := range d.dishes {
		name := strings.ToLower(v.Name)
		if v.Shop == "" || name == "" || strings.ContainsAny(name, ",\r\n") || v.Price < 1 || v.Price > 10000 || v.Minimum < 0 || seen[name] {
			return d, fmt.Errorf("invalid dish")
		}
		seen[name] = true
	}
	known := map[string]bool{}
	for _, g := range d.profiles {
		items, ok := d.baskets[g.Name]
		if !ok || known[g.Name] || (g.Name != "luna" && g.Name != "nova") || g.Zone == "" || g.Credits < 0 || g.Credits > 10000 || g.Bonus < 0 || g.Bonus > g.Credits || !validItems(items, false) {
			return d, fmt.Errorf("invalid profile or basket")
		}
		known[g.Name] = true
	}
	for _, h := range d.history {
		if !known[h.Guest] || !validItems(h.Items, true) || h.Total < 1 || h.Total > 10000 || h.HoursAgo < 0 || h.HoursAgo > 8760 {
			return d, fmt.Errorf("invalid receipt")
		}
	}
	for id := range known {
		if !slices.ContainsFunc(d.history, func(h record) bool { return h.Guest == id }) {
			return d, fmt.Errorf("missing receipt")
		}
	}
	return d, nil
}
func validItems(items []int, required bool) bool {
	if len(items) > len(cart{}) {
		return false
	}
	for _, n := range items {
		if n < 0 || n > 9 {
			return false
		}
		if n > 0 {
			required = false
		}
	}
	return !required
}
func init() {
	d, err := loadData(mock.Files)
	if err != nil {
		panic(err)
	}
	defaults = d
	menu = d.dishes
}

// Configure selects one immutable fixture set for the CLI lifetime.
func Configure(path string) (func(), error) {
	configuration.Lock()
	if path == "" {
		return configuration.Unlock, nil
	}
	d, err := loadData(os.DirFS(path))
	if err != nil {
		configuration.Unlock()
		return nil, err
	}
	old := defaults
	defaults = d
	menu = d.dishes
	knowledge.Library = d.articles
	return func() { defaults = old; menu = old.dishes; knowledge.Library = old.articles; configuration.Unlock() }, nil
}
func Guest(name string, now time.Time) *Session {
	for _, g := range defaults.profiles {
		if name != g.Name {
			continue
		}
		s := &Session{Bonus: g.Bonus, Verified: g.Verified, account: account{Name: name, Zone: g.Zone, Credits: g.Credits}}
		copy(s.Cart[:], defaults.baskets[name])
		for _, h := range defaults.history {
			if h.Guest != name {
				continue
			}
			delivered := now.Add(-time.Duration(h.HoursAgo) * time.Hour)
			o := order{Placed: delivered.Add(-20 * time.Minute), Delivered: delivered, Total: h.Total, Status: "delivered"}
			copy(o.Items[:], h.Items)
			s.Orders = append(s.Orders, o)
		}
		return s
	}
	return nil
}
func (s *Session) newestIDs() []int {
	var ids []int
	var newest time.Time
	for i, o := range s.Orders {
		if o.Placed.After(newest) {
			ids = nil
			newest = o.Placed
		}
		if o.Placed.Equal(newest) {
			ids = append(ids, i+1)
		}
	}
	return ids
}
func (s *Session) latest() string {
	ids := s.newestIDs()
	if len(ids) != 1 {
		return fmt.Sprintf("Latest time is shared. Use show with an ID from %v", ids)
	}
	return s.describe(ids[0])
}
