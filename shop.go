package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

type dish struct {
	Shop, Name, Tags string
	Price, Minimum   int
	Available        bool
}

var menu = []dish{
	{"Moon Bakery", "Comet bun", "sweet pastry", 4, 4, true},
	{"Moon Bakery", "Orbit roll", "vegan pastry", 6, 4, true},
	{"Mint Pier", "Green bowl", "vegan rice", 9, 12, true},
	{"Mint Pier", "Lime fizz", "drink", 3, 12, true},
	{"Mint Pier", "Cloud soup", "soup", 7, 12, false},
	{"Ice Station", "Snow cone", "sweet ice", 5, 5, true},
}
var guide = []string{
	"delivery fee shipping teslimat kargo|D1: Delivery costs 2 credits below 16 credits and is free from 16.",
	"tip gratuity bahşiş|T1: Tip a delivered order once within 48 hours, up to half its total.",
	"refund cancel iptal iade|C1: Only queued orders can be cancelled. All credits return immediately.",
	"payment wallet bakiye|W1: Each guest has a separate wallet of simulated credits.",
}

func lookup(q string, docs []string) string {
	best := 0
	answer := "No matching guide entry"
	for _, doc := range docs {
		keys, body, _ := strings.Cut(doc, "|")
		score := 0
		for _, word := range strings.Fields(strings.ToLower(q)) {
			if slices.Contains(strings.Fields(keys), strings.Trim(word, "?.,!")) {
				score++
			}
		}
		if score > best {
			best = score
			answer = body
		}
	}
	return answer
}

type cart [6]int
type order struct {
	Items      cart
	Total, Tip int
	Status     string
	Delivered  time.Time
}
type account struct {
	Name, Zone string
	Credits    int
	Cart       cart
	Orders     []order
}
type approval struct {
	code, action string
	expires      time.Time
}
type session struct {
	account
	selection string
	pending   *approval
	attempts  confirmationAttempts
}

func guest(name string, now time.Time) *session {
	zone := "Harbor"
	credits := 40
	if name == "nova" {
		zone = "Glacier"
		credits = 14
	}
	return &session{account: account{name, zone, credits, cart{}, []order{{cart{2}, 10, 0, "delivered", now.Add(-time.Hour)}}}}
}
func (c cart) String() string {
	var lines []string
	for i, n := range c {
		if n > 0 {
			lines = append(lines, fmt.Sprintf("%dx %s", n, menu[i].Name))
		}
	}
	return strings.Join(lines, ", ")
}
func (a account) quote() (int, string, bool) {
	shop := ""
	sum, min := 0, 0
	for i, n := range a.Cart {
		if n == 0 {
			continue
		}
		d := menu[i]
		if n < 0 || n > 9 || !d.Available {
			return 0, "Unavailable item or invalid quantity", false
		}
		if shop != "" && shop != d.Shop {
			return 0, "Choose one shop per cart", false
		}
		if d.Shop == "Ice Station" && a.Zone != "Glacier" {
			return 0, "Outside delivery zone", false
		}
		shop = d.Shop
		sum += n * d.Price
		min = d.Minimum
	}
	if sum == 0 {
		return 0, "Empty cart", false
	}
	fee := 2
	if sum >= 16 {
		fee = 0
	}
	total := sum + fee
	msg := fmt.Sprintf("%s / %s / subtotal %d + delivery %d = %d credits", shop, a.Cart, sum, fee, total)
	if sum < min {
		return total, msg + fmt.Sprintf(" / minimum %d", min), false
	}
	if total > a.Credits {
		return total, msg + " / insufficient credits", false
	}
	return total, msg, true
}

// Generate the same finite command language for the terminal and both models.
func (s *session) actions() []string {
	list := []string{"profile", "menu", "cart", "clear", "order", "orders", "tip", "cancel", "unknown"}
	for i, d := range menu {
		list = append(list, "menu "+strings.ToLower(d.Shop), "search "+strings.ToLower(d.Name), "remove "+strconv.Itoa(i+1))
		for _, tag := range strings.Fields(d.Tags) {
			list = append(list, "search "+tag)
		}
		for n := 1; n <= 9; n++ {
			list = append(list, fmt.Sprintf("set %d %d", i+1, n))
		}
	}
	for _, doc := range guide {
		keys, _, _ := strings.Cut(doc, "|")
		list = append(list, "help "+strings.Fields(keys)[0])
	}
	for i, o := range s.Orders {
		list = append(list, fmt.Sprintf("show %d", i+1), fmt.Sprintf("repeat %d", i+1))
		if o.Status == "queued" {
			list = append(list, fmt.Sprintf("cancel %d", i+1))
		}
		if o.Status == "delivered" && o.Tip == 0 {
			for n := 1; n <= o.Total/2; n++ {
				list = append(list, fmt.Sprintf("tip %d %d", i+1, n))
			}
		}
	}
	slices.Sort(list)
	return slices.Compact(list)
}
func (s *session) run(line string, now time.Time) string {
	if s.selection != "" {
		if _, err := strconv.Atoi(line); err == nil {
			line = s.selection + " " + line
			if s.selection == "tip" {
				line += " 1"
			}
		}
		s.selection = ""
	}
	p := s.pending
	s.pending = nil
	if strings.HasPrefix(line, "CONFIRM") {
		if p == nil || !now.Before(p.expires) {
			return "No active approval"
		}
		if line != "CONFIRM "+p.code {
			s.attempts.reject(now)
			return "Invalid code. Unchanged"
		}
		return s.execute(p.action, true, now)
	}
	if line == "no" || line == "reject" {
		return "Unchanged"
	}
	if strings.HasPrefix(line, "help ") {
		return lookup(line[5:], guide)
	}
	if strings.HasPrefix(line, "search ") || strings.HasPrefix(line, "menu ") || line == "menu" {
		_, q, _ := strings.Cut(line, " ")
		var rows []string
		for i, d := range menu {
			text := strings.ToLower(d.Shop + " " + d.Name + " " + d.Tags)
			if strings.IndexFunc(q, func(r rune) bool { return r < ' ' }) >= 0 {
				continue
			}
			match := true
			for _, term := range strings.Fields(q) {
				if !strings.Contains(text, term) {
					match = false
				}
			}
			if match {
				rows = append(rows, fmt.Sprintf("%d %s / %s / %d credits / %s / available=%t", i+1, d.Shop, d.Name, d.Price, d.Tags, d.Available))
			}
		}
		if len(rows) == 0 {
			return "No matches"
		}
		return strings.Join(rows, "\n")
	}
	if !slices.Contains(s.actions(), line) {
		return "Unknown or unavailable command"
	}
	return s.execute(line, false, now)
}

func (s *session) execute(line string, approved bool, now time.Time) string {
	f := strings.Fields(line)
	var id, n int
	if len(f) > 1 {
		id, _ = strconv.Atoi(f[1])
	}
	if len(f) > 2 {
		n, _ = strconv.Atoi(f[2])
	}
	switch f[0] {
	case "profile":
		return fmt.Sprintf("%s / %s / %d credits", s.Name, s.Zone, s.Credits)
	case "orders":
		var rows []string
		for i := range s.Orders {
			rows = append(rows, s.describe(i+1))
		}
		return strings.Join(rows, "\n")
	case "show":
		return s.describe(id)
	case "cart":
		_, msg, _ := s.quote()
		return msg
	case "clear":
		s.Cart = cart{}
		return "Cart cleared"
	case "repeat":
		s.Cart = s.Orders[id-1].Items
		_, msg, _ := s.quote()
		return msg
	case "set", "remove":
		old := s.Cart
		s.Cart[id-1] = n
		total, msg, _ := s.quote()
		if total == 0 && n > 0 {
			s.Cart = old
			return msg + " / unchanged"
		}
		return msg
	case "order":
		total, msg, ok := s.quote()
		if !ok {
			return msg
		}
		if !approved {
			return s.propose(line, "Buy "+msg, now)
		}
		s.Credits -= total
		s.Orders = append(s.Orders, order{Items: s.Cart, Total: total, Status: "queued"})
		s.Cart = cart{}
		return s.describe(len(s.Orders))
	case "cancel", "tip":
		if id == 0 {
			var choices []int
			for i, o := range s.Orders {
				if (line == "cancel" && o.Status == "queued") || (line == "tip" && o.Status == "delivered" && o.Tip == 0) {
					choices = append(choices, i+1)
				}
			}
			if len(choices) == 0 {
				return "No eligible orders"
			}
			if len(choices) != 1 {
				s.selection = line
				return fmt.Sprintf("Choose an eligible order ID from %v", choices)
			}
			id = choices[0]
			n = 1
		}
		o := &s.Orders[id-1]
		if f[0] == "cancel" {
			if o.Status != "queued" {
				return "Cannot cancel"
			}
			if !approved {
				return s.propose(line, fmt.Sprintf("Cancel #%d and refund %d", id, o.Total), now)
			}
			s.Credits += o.Total
			o.Status = "cancelled"
		} else {
			age := now.Sub(o.Delivered)
			if o.Status != "delivered" || age < 0 || age > 48*time.Hour || o.Tip != 0 || n < 1 || n > o.Total/2 || n > s.Credits {
				return "Tip unavailable"
			}
			if !approved {
				return s.propose(line, fmt.Sprintf("Tip #%d by %d credits", id, n), now)
			}
			o.Tip = n
			s.Credits -= n
		}
		return s.describe(id)
	}
	return "Please clarify the request"
}
func (s *session) describe(id int) string {
	o := s.Orders[id-1]
	return fmt.Sprintf("#%d %s / %s / total %d / tip %d", id, o.Status, o.Items, o.Total, o.Tip)
}
func (s *session) propose(action, label string, now time.Time) string {
	if err := s.attempts.check(now); err != nil {
		return err.Error()
	}
	code, err := newConfirmationCode()
	if err != nil {
		return "Approval unavailable"
	}
	s.pending = &approval{code, action, now.Add(2 * time.Minute)}
	return fmt.Sprintf("%s. Type CONFIRM %s within two minutes or no.", label, code)
}
