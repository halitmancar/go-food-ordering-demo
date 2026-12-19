package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

// Each enum value represents a complete, fixed-argument tool call.
var schema = struct {
	Type string   `json:"type"`
	Enum []string `json:"enum"`
}{"string", []string{"menu", "order", "tip", "cancel", "unknown"}}

type basket struct {
	Active     bool
	TipCredits int
}

func (b basket) plan(raw string) (basket, string, error) {
	var call string
	if json.Unmarshal([]byte(raw), &call) != nil {
		return b, "", fmt.Errorf("invalid JSON")
	}
	for _, name := range schema.Enum {
		if name != call {
			continue
		}
		switch name {
		case "menu":
			return b, "Moon Bakery / Comet bun / 4 credits", nil
		case "order":
			if !b.Active {
				return basket{true, 0}, "Order one Comet bun for 4 credits", nil
			}
		case "tip":
			if b.Active && b.TipCredits == 0 {
				return basket{true, 1}, "Add one credit as a tip", nil
			}
		case "cancel":
			if b.Active {
				return basket{}, "Cancel the order and remove any tip", nil
			}
		}
		return b, "Action unavailable", nil
	}
	return b, "", fmt.Errorf("outside schema")
}

func (b *basket) run(raw string, in *bufio.Scanner) error {
	next, label, err := b.plan(raw)
	if err != nil {
		return err
	}
	fmt.Println(label)
	if next == *b {
		return nil
	}
	code, err := newConfirmationCode()
	if err != nil {
		return err
	}
	fmt.Println("Type CONFIRM", code, "to proceed")
	if in.Scan() && in.Text() == "CONFIRM "+code {
		*b = next
		fmt.Println("Applied")
	} else {
		fmt.Println("Unchanged")
	}
	return in.Err()
}

func route(model, input string) (string, error) {
	payload, err := json.Marshal(map[string]any{"model": model, "stream": false, "format": schema, "prompt": "Choose one tool for Moon Bakery. menu lists food, order buys one Comet bun, tip adds one credit, cancel voids the order. Use unknown for ambiguous or unsupported requests. Request: " + input})
	if err != nil {
		return "", err
	}
	client := http.Client{Timeout: 60 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Post("http://127.0.0.1:11434/api/generate", "application/json", bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return "", fmt.Errorf("local model: %s", res.Status)
	}
	var out struct{ Response string }
	err = json.NewDecoder(res.Body).Decode(&out)
	return out.Response, err
}

func main() {
	var b basket
	in := bufio.NewScanner(os.Stdin)
	for in.Scan() {
		line := strings.TrimSpace(in.Text())
		raw, _ := json.Marshal(line)
		call := string(raw)
		if len(os.Args) == 2 {
			var err error
			call, err = route(os.Args[1], line)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		}
		if err := b.run(call, in); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
		fmt.Printf("Active=%t TipCredits=%d\n", b.Active, b.TipCredits)
	}
}
