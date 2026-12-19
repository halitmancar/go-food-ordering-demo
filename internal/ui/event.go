package ui

import (
	_ "embed"
	"encoding/json"
	"example.com/go-food-ordering-demo/internal/tools"
	"fmt"
	"github.com/santhosh-tekuri/jsonschema/v5"
	"io"
	"os"
	"strings"
)

type event struct {
	Phase   string `json:"phase"`
	Guest   string `json:"guest"`
	Message string `json:"message"`
	Credits int    `json:"credits"`
}

//go:embed event.schema.json
var contract string
var compiled = jsonschema.MustCompileString("event.json", contract)

type card struct {
	Details *tools.Details `json:"details,omitempty"`
	Kind    string         `json:"kind"`
	Text    string         `json:"text"`
}
type envelope struct {
	event
	Audit []string `json:"audit"`
	Cards []card   `json:"cards"`
}

func encodeEvent(e event) ([]byte, error) { return Encode(e.Phase, e.Guest, e.Message, e.Credits, nil) }
func Encode(phase, name, msg string, credits int, audit []string) ([]byte, error) {
	return (&Encoder{compiled}).render(phase, name, msg, credits, audit, "note", nil)
}

type Encoder struct{ schema *jsonschema.Schema }

func New(path string) (*Encoder, error) {
	if path == "" {
		return &Encoder{compiled}, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	c := jsonschema.NewCompiler()
	c.LoadURL = func(string) (io.ReadCloser, error) { return nil, fmt.Errorf("external schema references disabled") }
	if err = c.AddResource("event.json", strings.NewReader(string(data))); err != nil {
		return nil, err
	}
	schema, err := c.Compile("event.json")
	if err != nil {
		return nil, err
	}
	return &Encoder{schema}, nil
}
func (e *Encoder) Render(phase string, s *tools.Session, msg string) ([]byte, error) {
	return e.render(phase, s.Name, msg, s.Credits, s.Audit, s.Result.Kind, s)
}
func (e *Encoder) render(phase, name, msg string, credits int, audit []string, kind string, s *tools.Session) ([]byte, error) {
	v := envelope{event: event{phase, name, msg, credits}, Audit: append([]string{}, audit...)}
	for i, line := range strings.Split(msg, "\n") {
		c := card{Kind: kind, Text: line}
		if s != nil {
			c.Details = s.Details(i)
		}
		v.Cards = append(v.Cards, c)
	}
	data, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var doc any
	if err = json.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	if err = e.schema.Validate(doc); err != nil {
		return nil, err
	}
	return data, nil
}
