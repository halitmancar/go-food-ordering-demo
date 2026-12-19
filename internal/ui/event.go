package ui

import (
	_ "embed"
	"encoding/json"
	"github.com/santhosh-tekuri/jsonschema/v5"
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
	Kind string `json:"kind"`
	Text string `json:"text"`
}
type envelope struct {
	event
	Audit []string `json:"audit"`
	Cards []card   `json:"cards"`
}

func encodeEvent(e event) ([]byte, error) { return Encode(e.Phase, e.Guest, e.Message, e.Credits, nil) }
func Encode(phase, name, msg string, credits int, audit []string) ([]byte, error) {
	v := envelope{event: event{phase, name, msg, credits}, Audit: append([]string{}, audit...)}
	for _, line := range strings.Split(msg, "\n") {
		kind := "note"
		switch {
		case strings.Contains(line, "Type CONFIRM"):
			kind = "approval"
		case phase == "selection":
			kind = "selection"
		case strings.Contains(line, "verification"):
			kind = "gate"
		case strings.Contains(line, "available="):
			kind = "catalog"
		case strings.HasPrefix(line, "#"):
			kind = "receipt"
		case strings.Contains(line, "subtotal"):
			kind = "basket"
		case strings.HasPrefix(line, "Invalid") || strings.HasPrefix(line, "Unknown") || strings.HasPrefix(line, "Error"):
			kind = "error"
		}
		v.Cards = append(v.Cards, card{kind, line})
	}
	data, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var doc any
	if err = json.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	if err = compiled.Validate(doc); err != nil {
		return nil, err
	}
	return data, nil
}
