package cli

import (
	"bytes"
	"example.com/go-food-ordering-demo/internal/config"
	"strings"
	"testing"
)

func TestCLI(t *testing.T) {
	for _, tc := range []struct {
		flags         []string
		input, expect string
	}{
		{[]string{"-json", "-checkout", "-scenario", "../../weekend.json"}, "no\n", `"credits":28`},
		{[]string{"-ask", "help fee"}, "", "D1:"},
		{nil, "guest nova\nbuy midnight cordial\nno\nprofile\n", "14 credits"},
		{nil, "buy 2 comet bun\nprofile\nno\norders\n", "Unchanged"},
	} {
		o, err := config.Parse(tc.flags)
		if err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		if err = run(o, strings.NewReader(tc.input), &out); err != nil || !strings.Contains(out.String(), tc.expect) {
			t.Fatal(err, out.String())
		}
	}
}
