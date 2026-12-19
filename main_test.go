package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestApproval(t *testing.T) {
	var b basket
	for _, name := range []string{"order", "tip", "cancel"} {
		raw := fmt.Sprintf("%q", name)
		before := b
		for _, answer := range []string{"", "yes", "CONFIRM 00000"} {
			if err := b.run(raw, bufio.NewScanner(strings.NewReader(answer))); err != nil || b != before {
				t.Fatal(name, answer, err)
			}
		}
		r, w, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		original := os.Stdout
		os.Stdout = w
		input, reply, _ := os.Pipe()
		go func() {
			defer reply.Close()
			lines := bufio.NewScanner(r)
			for lines.Scan() {
				fields := strings.Fields(lines.Text())
				if len(fields) >= 3 && fields[0] == "Type" {
					fmt.Fprintln(reply, "CONFIRM", fields[2])
					return
				}
			}
		}()
		err = b.run(raw, bufio.NewScanner(input))
		os.Stdout = original
		w.Close()
		r.Close()
		input.Close()
		if err != nil || b == before {
			t.Fatal(name, err)
		}
	}
	if b != (basket{}) {
		t.Fatal(b)
	}
}
func TestSchema(t *testing.T) {
	for _, raw := range []string{`"pay"`, `{"confirm":true}`, `"order" "tip"`, "null"} {
		if _, _, err := (basket{}).plan(raw); err == nil {
			t.Fatal(raw)
		}
	}
}
