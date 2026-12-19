package agent

import (
	"encoding/json"
	"fmt"
	"slices"
)

// Financial tools only produce proposed terminal actions.
func transactionTools() []object {
	index := object{"type": "integer", "minimum": 1}
	makeTool := func(name, description string, props object, fields []string) object {
		return object{"type": "function", "name": name, "description": description, "strict": true, "parameters": object{"type": "object", "properties": props, "required": fields, "additionalProperties": false}}
	}
	return []object{
		makeTool("checkout", "Propose checkout for the selected guest's current basket.", object{}, []string{}),
		makeTool("gratuity", "Propose extra credits on one delivered order.", object{"order": index, "credits": index}, []string{"order", "credits"}),
		makeTool("void_order", "Propose cancellation for one queued order.", object{"order": index}, []string{"order"}),
	}
}
func transaction(name, raw string, allowed []string) (string, error) {
	var args map[string]int
	if json.Unmarshal([]byte(raw), &args) != nil || args == nil {
		return "", fmt.Errorf("invalid transaction object")
	}
	var cmd string
	switch {
	case name == "checkout" && len(args) == 0:
		cmd = "order"
	case name == "gratuity" && len(args) == 2 && args["order"] > 0 && args["credits"] > 0:
		cmd = fmt.Sprintf("tip %d %d", args["order"], args["credits"])
	case name == "void_order" && len(args) == 1 && args["order"] > 0:
		cmd = fmt.Sprintf("cancel %d", args["order"])
	}
	if cmd == "" || !slices.Contains(allowed, cmd) {
		return "", fmt.Errorf("unavailable transaction")
	}
	return cmd, nil
}
