package cli

import (
	"bytes"
	"example.com/go-food-ordering-demo/internal/config"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSchemaAndTypedCards(t *testing.T) {
	o, err := config.Parse([]string{"-schema", "../ui/event.schema.json", "-data", "../mock"})
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err = run(o, strings.NewReader("menu\norders\nbuy midnight cordial\nbuy comet bun\ncart\nno\n"), &out); err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{`"available":false`, `"tip":0`, `"kind":"gate"`, `"action":"order"`, `"quantity":1`, `"wallet":37`} {
		if !strings.Contains(out.String(), part) {
			t.Fatal(part)
		}
	}
	path := filepath.Join(t.TempDir(), "schema.json")
	if err = os.WriteFile(path, []byte("false"), 0600); err != nil {
		t.Fatal(err)
	}
	o.Schema = path
	out.Reset()
	if err = run(o, strings.NewReader("menu\n"), &out); err == nil || out.Len() != 0 {
		t.Fatal("invalid event emitted")
	}
}
