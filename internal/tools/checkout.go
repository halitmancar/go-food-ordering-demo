package tools

import (
	"fmt"
	"strings"
)

func (c cart) String() string {
	var lines []string
	for i, n := range c {
		if n > 0 {
			lines = append(lines, fmt.Sprintf("%dx %s", n, menu[i].Name))
		}
	}
	return strings.Join(lines, ", ")
}
func (a *Session) quote() (int, string, bool) {
	shop := ""
	sum, min := 0, 0
	for i, n := range a.Cart {
		if n == 0 {
			continue
		}
		d := menu[i]
		if d.Restricted && !a.Verified {
			a.Result.Kind = "gate"
			return 0, "Age verification required", false
		}
		if n < 0 || n > 9 || !d.Available {
			return 0, "Unavailable item or invalid quantity", false
		}
		if shop != "" && shop != d.Shop {
			return 0, "Choose one shop per cart", false
		}
		if d.Zone != "" && a.Zone != d.Zone {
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
	return total, msg + fmt.Sprintf(" / bonus %d + wallet %d", minBonus(a.Bonus, total), total-minBonus(a.Bonus, total)), true
}

func DishNames() []string {
	var names []string
	for _, d := range menu {
		names = append(names, strings.ToLower(d.Name))
	}
	return names
}
