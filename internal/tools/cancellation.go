package tools

import (
	"fmt"
	"time"
)

func (s *Session) cancel(id int, approved bool, now time.Time) string {
	o := &s.Orders[id-1]

	if o.Status != "queued" {
		return "Cannot cancel"
	}
	if !approved {
		return s.propose(fmt.Sprintf("cancel %d", id), fmt.Sprintf("Cancel #%d and refund %d", id, o.Total), now)
	}
	s.Bonus += o.BonusUsed
	s.Credits += o.Total
	o.Status = "cancelled"
	return s.describe(id)
}
