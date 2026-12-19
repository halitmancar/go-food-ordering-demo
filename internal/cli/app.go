package cli

import (
	"bufio"
	"context"
	"errors"
	"example.com/go-food-ordering-demo/internal/agent"
	"example.com/go-food-ordering-demo/internal/config"
	"example.com/go-food-ordering-demo/internal/tools"
	"example.com/go-food-ordering-demo/internal/ui"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"
)

func Main(args []string) {
	o, err := config.Parse(args)
	if errors.Is(err, flag.ErrHelp) {
		return
	}
	if err == nil {
		err = run(o, os.Stdin, os.Stdout)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func run(o config.Options, input io.Reader, out io.Writer) error {
	encoder, err := ui.New(o.Schema)
	if err != nil {
		return err
	}
	restore, err := tools.Configure(o.Data)
	if err != nil {
		return err
	}
	defer restore()
	r := agent.New(o.Model, o.Key)
	now := o.Now()
	users := map[string]*tools.Session{"luna": tools.Guest("luna", now), "nova": tools.Guest("nova", now)}
	s := users[o.Name]
	if o.Scenario != "" {
		f, err := os.Open(o.Scenario)
		if err != nil {
			return err
		}
		defer f.Close()
		if err = s.Load(f, now); err != nil {
			return err
		}
	}
	route := func(q string) (string, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		defer cancel()
		return r.Route(ctx, s, q)
	}
	if o.Check {
		cmd, err := route("Show the menu")
		if err != nil {
			return err
		}
		if cmd != "menu" {
			return fmt.Errorf("unexpected model answer")
		}
		_, err = fmt.Fprintln(out, "Model routing OK")
		return err
	}
	single := o.Ask != "" || o.Checkout
	first := o.Ask
	if o.Checkout {
		first = "/order"
	}
	in := bufio.NewScanner(input)
	for {
		var line string
		if first != "" {
			line = first
			first = ""
		} else if in.Scan() {
			line = strings.TrimSpace(in.Text())
		} else {
			return in.Err()
		}
		if line == "quit" {
			return nil
		}
		if line == "" {
			continue
		}
		var msg string
		if name, ok := strings.CutPrefix(line, "guest "); ok {
			s.Reset()
			r.Reset()
			if users[name] == nil {
				s.Result = tools.Outcome{Kind: "error"}
				msg = "Choose luna or nova"
			} else {
				s = users[name]
				line = "/profile"
			}
		}
		if msg == "" {
			_, numberErr := strconv.Atoi(line)
			direct := o.Model == "" || strings.HasPrefix(line, "/") || line == "no" || line == "reject" || strings.HasPrefix(strings.ToUpper(line), "CONFIRM") || s.Selecting() && numberErr == nil
			if !direct {
				cmd, err := route(line)
				if err != nil {
					s.Reset()
					if single {
						return err
					}
					s.Result = tools.Outcome{Kind: "error"}
					msg = "Error: " + err.Error()
				} else {
					if answer, ok := strings.CutPrefix(cmd, "evidence "); ok {
						s.NoteEvidence(o.Now())
						msg = answer
					} else {
						line = cmd
					}
				}
			} else if !strings.HasPrefix(line, "CONFIRM") {
				line = strings.ToLower(strings.TrimPrefix(line, "/"))
			}
			if msg == "" {
				msg = s.Run(line, o.Now())
			}
		}
		if o.JSON {
			phase := "result"
			if s.Pending() {
				phase = "approval"
			} else if s.Selecting() {
				phase = "selection"
			}
			data, err := encoder.Render(phase, s, msg)
			if err != nil {
				return err
			}
			msg = string(data)
		}
		if _, err := fmt.Fprintln(out, msg); err != nil {
			return err
		}
		if single && !s.Pending() && !s.Selecting() {
			return nil
		}
	}
}
