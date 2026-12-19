package tools

import (
	"example.com/go-food-ordering-demo/internal/knowledge"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

type dish struct {
	Shop, Name, Tags      string
	Price, Minimum        int
	Available, Restricted bool
	Zone                  string
}

type cart [7]int
type order struct {
	Placed     time.Time
	BonusUsed  int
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
	owner          string
	balance, bonus int
	target         int
	receipt        order
	snapshot       cart
	code, action   string
	expires        time.Time
}
type Session struct {
	Result   Outcome
	mu       sync.Mutex
	Bonus    int
	Verified bool
	Audit    []string
	account
	selection           string
	draft               []string
	ambiguous, quantity int
	options             []int
	pending             *approval
	attempts            confirmationAttempts
}

// Generate the same finite command language for the terminal and both models.
func (s *Session) Actions() []string {
	list := []string{"profile", "menu", "cart", "clear", "order", "orders", "tip", "cancel", "tips", "latest", "cancel latest", "outside", "unknown"}
	for i, d := range menu {
		list = append(list, "menu "+strings.ToLower(d.Shop), "search "+strings.ToLower(d.Name), "remove "+strconv.Itoa(i+1))
		for _, tag := range strings.Fields(d.Tags) {
			list = append(list, "search "+tag, "buy "+tag)
		}
		for n := 1; n <= 9; n++ {
			list = append(list, fmt.Sprintf("set %d %d", i+1, n), fmt.Sprintf("buy %d %s", n, strings.ToLower(d.Name)))
		}
	}
	for _, doc := range knowledge.Library {
		if !doc.Archived {
			list = append(list, "help "+strings.Fields(doc.Keywords)[0])
		}
	}
	for i, o := range s.Orders {
		list = append(list, fmt.Sprintf("show %d", i+1), fmt.Sprintf("repeat %d", i+1))
		if o.Status == "queued" {
			list = append(list, fmt.Sprintf("cancel %d", i+1))
		}
		if o.Status == "delivered" && o.Tip < o.Total/2 {
			for n := 1; n <= o.Total/2-o.Tip; n++ {
				list = append(list, fmt.Sprintf("tip %d %d", i+1, n))
			}
		}
	}
	slices.Sort(list)
	return slices.Compact(list)
}
func (s *Session) Run(line string, now time.Time) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Result = Outcome{Kind: "error"}
	line = strings.TrimSpace(line)
	if line == "" {
		return "Enter a command"
	}
	verb := strings.Fields(line)[0]
	if strings.HasPrefix(verb, "CONFIRM") {
		verb = "approval"
	}
	if !ReadOnly(line) && !slices.Contains([]string{"buy", "order", "set", "repeat", "tip", "cancel", "approval", "remove", "clear", "revise"}, verb) {
		verb = "other"
	}
	s.Audit = append(s.Audit, verb)
	if len(s.Audit) > 8 {
		s.Audit = s.Audit[1:]
	}
	if s.selection != "" && !ReadOnly(line) {
		if s.selection == "buy" {
			for _, i := range s.options {
				if line == strings.ToLower(menu[i].Name) {
					s.draft[s.ambiguous] = fmt.Sprintf("%d %s", s.quantity, line)
					line = "buy " + strings.Join(s.draft, ",")
					break
				}
			}
		} else if _, err := strconv.Atoi(line); err == nil {
			line = s.selection + " " + line
			if s.selection == "tip" {
				line += " 1"
			}
		}
		s.selection = ""
	}
	p := s.pending
	if !ReadOnly(line) || (p != nil && !now.Before(p.expires)) {
		s.pending = nil
	}
	if strings.HasPrefix(line, "CONFIRM") {
		if p == nil || !now.Before(p.expires) {
			return "No active approval"
		}
		if line != "CONFIRM "+p.code {
			s.attempts.reject(now)
			return "Invalid code. Unchanged"
		}
		if !slices.Contains(s.Actions(), p.action) || p.snapshot != s.Cart || p.owner != s.Name || p.balance != s.Credits || p.bonus != s.Bonus || p.target != 0 && (p.target > len(s.Orders) || p.receipt != s.Orders[p.target-1]) {
			return "Proposal changed"
		}
		s.Result.Kind = "error"
		return s.execute(p.action, true, now)
	}
	if line == "no" || line == "reject" {
		s.Result.Kind = "note"
		return "Unchanged"
	}
	if strings.HasPrefix(line, "buy ") || strings.HasPrefix(line, "revise ") {
		s.Result.Kind = "basket"
		return s.named(line, now)
	}

	if strings.HasPrefix(line, "help ") {
		s.Result.Kind = "note"
		return knowledge.Search(line[5:])
	}
	if line == "matches" {
		s.Result.Kind = "note"
		return "No matches"
	}
	if strings.HasPrefix(line, "matches ") {
		return s.matches(line)
	}
	if strings.HasPrefix(line, "search ") || strings.HasPrefix(line, "menu ") || line == "menu" {
		_, q, _ := strings.Cut(line, " ")
		s.Result.Kind = "catalog"
		var rows []string
		for i, d := range menu {
			text := strings.ToLower(d.Shop + " " + d.Name + " " + d.Tags)
			if strings.IndexFunc(q, func(r rune) bool { return r < ' ' }) >= 0 {
				continue
			}
			match := true
			for _, term := range strings.Fields(q) {
				if !termMatches(text, term) {
					match = false
				}
			}
			if match {
				s.Result.Matches = append(s.Result.Matches, i)
				rows = append(rows, fmt.Sprintf("%d %s / %s / %d credits / %s / available=%t", i+1, d.Shop, d.Name, d.Price, d.Tags, d.Available))
			}
		}
		if len(rows) == 0 {
			s.Result.Kind = "note"
			return "No matches"
		}
		return strings.Join(rows, "\n")
	}
	if !slices.Contains(s.Actions(), line) {
		return "Unknown or unavailable command"
	}
	return s.execute(line, false, now)
}

func (s *Session) execute(line string, approved bool, now time.Time) string {
	f := strings.Fields(line)
	var id, n int
	if len(f) > 1 {
		id, _ = strconv.Atoi(f[1])
	}
	if len(f) > 2 {
		n, _ = strconv.Atoi(f[2])
	}
	s.Result.Kind = "note"
	switch f[0] {
	case "outside":
		return "I can help with food orders and the shop guide."
	case "latest":
		return s.latest()
	case "tips":
		s.Result.Kind = "receipt"
		var tips []string
		for i, o := range s.Orders {
			if o.Tip > 0 {
				tips = append(tips, s.describe(i+1))
			}
		}
		if len(tips) == 0 {
			return "No tips"
		}
		return strings.Join(tips, "\n")
	case "profile":
		return fmt.Sprintf("%s / %s / %d credits", s.Name, s.Zone, s.Credits) + " / " + s.Summary()
	case "orders":
		s.Result.Kind = "receipt"
		var rows []string
		for i := range s.Orders {
			rows = append(rows, s.describe(i+1))
		}
		return strings.Join(rows, "\n")
	case "show":
		return s.describe(id)
	case "cart":
		s.Result.Kind = "basket"
		_, msg, _ := s.quote()
		return msg
	case "clear":
		s.Cart = cart{}
		return "Cart cleared"
	case "repeat":
		s.Result.Kind = "basket"
		s.Cart = s.Orders[id-1].Items
		_, msg, _ := s.quote()
		return msg
	case "set", "remove":
		s.Result.Kind = "basket"
		old := s.Cart
		s.Cart[id-1] = n
		total, msg, _ := s.quote()
		if total == 0 && n > 0 {
			s.Cart = old
			return msg + " / unchanged"
		}
		return msg
	case "order":
		return s.purchase(approved, now)
	case "cancel", "tip":
		if line == "cancel latest" {
			ids := s.newestIDs()
			if len(ids) != 1 {
				s.Result.Kind = "selection"
				s.selection = "cancel"
				return fmt.Sprintf("Choose the order to cancel from %v", ids)
			}
			id = ids[0]
		}
		if id == 0 {
			var choices []int
			for i, o := range s.Orders {
				if (line == "cancel" && o.Status == "queued") || (line == "tip" && o.Status == "delivered" && o.Tip < o.Total/2 && !now.Before(o.Delivered) && now.Sub(o.Delivered) <= 48*time.Hour) {
					choices = append(choices, i+1)
				}
			}
			if len(choices) == 0 {
				return "No eligible orders"
			}
			if len(choices) != 1 {
				s.Result.Kind = "selection"
				s.selection = line
				return fmt.Sprintf("Choose an eligible order ID from %v", choices)
			}
			id = choices[0]
			n = 1
		}
		if f[0] == "cancel" {
			return s.cancel(id, approved, now)
		}
		return s.tip(id, n, approved, now)
	}
	return "Please clarify the request"
}
func (s *Session) describe(id int) string {
	s.Result.Kind = "receipt"
	s.Result.IDs = append(s.Result.IDs, id)
	o := s.Orders[id-1]
	return fmt.Sprintf("#%d %s / %s / total %d / tip %d", id, o.Status, o.Items, o.Total, o.Tip)
}
func (s *Session) propose(action, label string, now time.Time) string {
	if err := s.attempts.check(now); err != nil {
		return err.Error()
	}
	code, err := newConfirmationCode()
	if err != nil {
		return "Approval unavailable"
	}
	s.Result.Kind = "approval"
	p := &approval{snapshot: s.Cart, code: code, action: action, expires: now.Add(2 * time.Minute), owner: s.Name, balance: s.Credits, bonus: s.Bonus}
	if fields := strings.Fields(action); len(fields) > 1 {
		p.target, _ = strconv.Atoi(fields[1])
		p.receipt = s.Orders[p.target-1]
	}
	s.pending = p
	return fmt.Sprintf("%s. Type CONFIRM %s within two minutes or no.", label, code)
}
