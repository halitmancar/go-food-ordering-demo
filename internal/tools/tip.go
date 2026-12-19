package tools

import (
	"fmt"
	"time"
)

func (s *Session) tip(id, n int, approved bool, now time.Time) string {
	o := &s.Orders[id-1]
	age := now.Sub(o.Delivered)
	if o.Status != "delivered" || age < 0 || age > 48*time.Hour || n < 1 || n+o.Tip > o.Total/2 || n > s.Credits {
		return "Tip unavailable"
	}
	if !approved {
		return s.propose(fmt.Sprintf("tip %d %d", id, n), fmt.Sprintf("Tip #%d by %d credits (new total %d)", id, n, o.Tip+n), now)
	}
	o.Tip += n
	s.Bonus -= minBonus(s.Bonus, n)
	s.Credits -= n
	return s.describe(id)
}
