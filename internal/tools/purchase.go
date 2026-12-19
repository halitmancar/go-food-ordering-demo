package tools

import "time"

func (s *Session) purchase(approved bool, now time.Time) string {
	s.Result.Kind = "basket"
	total, msg, ok := s.quote()
	if !ok {
		return msg
	}
	if !approved {
		return s.propose("order", "Buy "+msg, now)
	}
	used := minBonus(s.Bonus, total)
	s.Bonus -= used
	s.Credits -= total
	s.Orders = append(s.Orders, order{Placed: now, BonusUsed: used, Items: s.Cart, Total: total, Status: "queued"})
	s.Cart = cart{}
	return s.describe(len(s.Orders))
}
