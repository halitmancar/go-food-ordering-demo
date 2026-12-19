package tools

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

func minBonus(balance, amount int) int { return min(balance, amount) }
func (s *Session) Pending() bool       { return s.pending != nil }
func (s *Session) Selecting() bool     { return s.selection != "" }
func (s *Session) Reset()              { s.pending = nil; s.selection = "" }

func ReadOnly(cmd string) bool {
	verb, _, _ := strings.Cut(cmd, " ")
	return slices.Contains([]string{"matches", "menu", "search", "help", "profile", "cart", "show", "orders", "latest", "tips"}, verb)
}

// Model lookups run on a private snapshot so they cannot replace a proposal.
func (s *Session) Read(cmd string) string {
	if !ReadOnly(cmd) {
		return "Unsupported lookup"
	}
	s.mu.Lock()
	view := Session{account: s.account, Bonus: s.Bonus, Verified: s.Verified}
	view.Orders = slices.Clone(s.Orders)
	s.mu.Unlock()
	return view.Run(cmd, time.Now())
}

func (s *Session) named(line string, now time.Time) string {
	_, raw, _ := strings.Cut(line, " ")
	var next cart
	parts := strings.Split(raw, ",")
	for pos, part := range parts {
		fields := strings.Fields(part)
		if len(fields) == 0 {
			return "Specify an item"
		}
		qty, err := strconv.Atoi(fields[0])
		if err != nil {
			qty = 1
		} else {
			fields = fields[1:]
		}
		if qty < 1 || qty > 9 || len(fields) == 0 {
			return "Specify a dish and quantity from 1 to 9"
		}
		query := strings.Join(fields, " ")
		var matches []int
		for i, d := range menu {
			if strings.Contains(strings.ToLower(d.Shop+" "+d.Name+" "+d.Tags), query) {
				matches = append(matches, i)
			}
		}
		if len(matches) != 1 {
			if len(matches) == 0 {
				return "No matching dish"
			}
			var names []string
			for _, i := range matches {
				names = append(names, menu[i].Name)
			}
			s.Result.Kind = "selection"
			s.selection = "buy"
			s.draft = parts
			s.ambiguous = pos
			s.quantity = qty
			s.options = matches
			return "Choose a dish by name: " + strings.Join(names, ", ")
		}
		next[matches[0]] += qty
	}
	old := s.Cart
	s.Cart = next
	total, msg, ok := s.quote()
	if !ok {
		if total == 0 {
			s.Cart = old
		}
		return msg
	}
	return s.propose("order", "Buy "+msg, now)
}

func (s *Session) Summary() string {
	return fmt.Sprintf("%d bonus + %d wallet", s.Bonus, s.Credits-s.Bonus)
}

func (s *Session) NoteEvidence(now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.pending != nil && !now.Before(s.pending.expires) {
		s.pending = nil
	}
	s.Result = Outcome{Kind: "note"}
	s.Audit = append(s.Audit, "cite")
	if len(s.Audit) > 8 {
		s.Audit = s.Audit[1:]
	}
}
