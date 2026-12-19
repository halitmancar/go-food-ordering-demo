package tools

import "time"

// Outcome carries domain identifiers, independent of localized display text.
type Outcome struct {
	Kind         string
	Matches, IDs []int
}
type Details struct {
	ID        int    `json:"id,omitempty"`
	Price     int    `json:"price,omitempty"`
	Total     *int   `json:"total,omitempty"`
	Tip       *int   `json:"tip,omitempty"`
	Quantity  *int   `json:"quantity,omitempty"`
	Available *bool  `json:"available,omitempty"`
	Status    string `json:"status,omitempty"`
	Dish      string `json:"dish,omitempty"`
	Shop      string `json:"shop,omitempty"`
	Expires   string `json:"expires,omitempty"`
	Action    string `json:"action,omitempty"`
	Bonus     int    `json:"bonus"`
	Wallet    int    `json:"wallet"`
}

func (s *Session) Details(i int) *Details {
	d := &Details{Bonus: s.Bonus, Wallet: s.Credits - s.Bonus}
	switch s.Result.Kind {
	case "catalog":
		if i < len(s.Result.Matches) {
			k := s.Result.Matches[i]
			item := menu[k]
			d.ID = k + 1
			d.Dish = item.Name
			d.Shop = item.Shop
			d.Price = item.Price
			d.Available = &item.Available
		}
	case "receipt":
		if i < len(s.Result.IDs) {
			id := s.Result.IDs[i]
			o := s.Orders[id-1]
			d.ID = id
			d.Total = &o.Total
			d.Tip = &o.Tip
			d.Status = o.Status
		}
	case "basket", "approval":
		qty := 0
		for _, n := range s.Cart {
			qty += n
		}
		d.Quantity = &qty
		if s.pending != nil {
			d.Action = s.pending.action
			d.Expires = s.pending.expires.Format(time.RFC3339)
		}
	}
	return d
}
