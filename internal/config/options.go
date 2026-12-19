package config

import (
	"flag"
	"fmt"
	"os"
	"time"
)

type Options struct {
	JSON, Check, Checkout           bool
	Name, Ask, Model, Scenario, Key string
	Now                             func() time.Time
}

func Parse(args []string) (Options, error) {
	var o Options
	f := flag.NewFlagSet("shop", flag.ContinueOnError)
	f.BoolVar(&o.JSON, "json", false, "validated JSON lines")
	f.BoolVar(&o.Check, "check", false, "probe model routing without executing actions")
	f.BoolVar(&o.Checkout, "checkout", false, "request checkout on startup")
	f.StringVar(&o.Name, "guest", "luna", "luna or nova")
	f.StringVar(&o.Ask, "ask", "", "one question or command")
	f.StringVar(&o.Scenario, "scenario", "", "initial mock session JSON")
	clock := f.String("now", "", "RFC3339 session start")
	if err := f.Parse(args); err != nil {
		return o, err
	}
	if f.NArg() > 1 || o.Name != "luna" && o.Name != "nova" || o.Checkout && o.Ask != "" {
		return o, fmt.Errorf("invalid options")
	}
	o.Model = f.Arg(0)
	if o.Check && o.Model == "" {
		return o, fmt.Errorf("specify a model")
	}
	if len(o.Model) > 7 && o.Model[:7] == "openai:" {
		o.Key = os.Getenv("OPENAI_API_KEY")
	}
	o.Now = time.Now
	if *clock != "" {
		anchor, err := time.Parse(time.RFC3339, *clock)
		if err != nil {
			return o, err
		}
		start := time.Now()
		o.Now = func() time.Time { return anchor.Add(time.Since(start)) }
	}
	return o, nil
}
