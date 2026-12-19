package tools

import (
	"encoding/json"
	"fmt"
	"io"
	"time"
)

type Scenario struct {
	Queued            [][]int
	Credits           int
	Bonus             int
	Verified          bool
	DeliveredHoursAgo int
	Basket            []int
}

func (s *Session) Load(r io.Reader, now time.Time) error {
	var v Scenario
	d := json.NewDecoder(r)
	d.DisallowUnknownFields()
	if err := d.Decode(&v); err != nil {
		return err
	}
	if d.Decode(new(any)) != io.EOF || v.Credits < 0 || v.Credits > 10000 || v.Bonus < 0 || v.Bonus > v.Credits || v.DeliveredHoursAgo < 0 || v.DeliveredHoursAgo > 8760 || len(v.Basket) > len(menu) {
		return fmt.Errorf("invalid scenario")
	}
	a := Guest(s.Name, now)
	a.Credits = v.Credits
	a.Bonus = v.Bonus
	a.Verified = v.Verified
	a.Orders[0].Delivered = now.Add(-time.Duration(v.DeliveredHoursAgo) * time.Hour)
	a.Orders[0].Placed = a.Orders[0].Delivered.Add(-20 * time.Minute)
	a.Cart = cart{}
	copy(a.Cart[:], v.Basket)
	if total, msg, _ := a.quote(); total == 0 && a.Cart != (cart{}) {
		return fmt.Errorf("invalid basket: %s", msg)
	}
	for _, items := range v.Queued {
		if len(items) > len(menu) {
			return fmt.Errorf("invalid queued basket")
		}
		before := a.Cart
		a.Cart = cart{}
		copy(a.Cart[:], items)
		total, msg, ok := a.quote()
		if !ok {
			return fmt.Errorf("invalid queued order: %s", msg)
		}
		used := min(a.Bonus, total)
		a.Bonus -= used
		a.Credits -= total
		a.Orders = append(a.Orders, order{Placed: now, Items: a.Cart, Total: total, BonusUsed: used, Status: "queued"})
		a.Cart = before
	}
	s.account = a.account
	s.Verified = a.Verified
	s.Bonus = a.Bonus
	s.Reset()
	return nil
}
