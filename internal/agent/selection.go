package agent

import (
	"encoding/json"
	"example.com/go-food-ordering-demo/internal/tools"
	"fmt"
	"io"
	"slices"
	"strings"
)

func verified(raw string, choices []string) (string, error) {
	var args map[string]string
	if json.Unmarshal([]byte(raw), &args) != nil || len(args) != 1 || !slices.Contains(choices, args["command"]) {
		return "", fmt.Errorf("invalid tool arguments")
	}
	return args["command"], nil
}
func composeTool() object {
	item := object{"type": "object", "properties": object{
		"dish":     object{"type": "string", "enum": tools.DishNames()},
		"quantity": object{"type": "integer", "minimum": 1, "maximum": 9},
	}, "additionalProperties": false, "required": []string{"dish", "quantity"}}
	schema := object{"type": "object", "properties": object{"items": object{"type": "array", "items": item, "minItems": 1, "maxItems": 7}}, "required": []string{"items"}, "additionalProperties": false}
	return object{"type": "function", "name": "compose", "strict": true, "description": "Propose a replacement basket for approval. Include all requested items.", "parameters": schema}
}
func compose(raw string) (string, error) {
	var args struct {
		Items []struct {
			Dish     string
			Quantity int
		}
	}
	decoder := json.NewDecoder(strings.NewReader(raw))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&args) != nil || decoder.Decode(new(any)) != io.EOF || len(args.Items) < 1 || len(args.Items) > 7 {
		return "", fmt.Errorf("invalid selection")
	}
	names := tools.DishNames()
	seen := map[string]bool{}
	var parts []string
	for _, item := range args.Items {
		if seen[item.Dish] || !slices.Contains(names, item.Dish) || item.Quantity < 1 || item.Quantity > 9 {
			return "", fmt.Errorf("invalid dish or quantity")
		}
		seen[item.Dish] = true
		parts = append(parts, fmt.Sprintf("%d %s", item.Quantity, item.Dish))
	}
	return "buy " + strings.Join(parts, ", "), nil
}
