package config

import (
	"testing"
	"time"
)

func TestOptions(t *testing.T) {
	for _, args := range [][]string{{"-guest", "missing"}, {"-now", "bad"}, {"-check"}, {"-checkout", "-ask", "menu"}, {"x", "y"}} {
		if _, err := Parse(args); err == nil {
			t.Fatal(args)
		}
	}
	o, err := Parse([]string{"-now", "2025-01-02T00:00:00Z", "-guest", "nova"})
	if err != nil || o.Now().Format(time.DateOnly) != "2025-01-02" {
		t.Fatal(err)
	}
}
