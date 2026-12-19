package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSettings(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings")
	t.Setenv("OPENAI_API_KEY", "")
	if err := os.WriteFile(path, []byte("# mock\nOPENAI_MODEL=sample\nOPENAI_API_KEY='mock'"), 0600); err != nil {
		t.Fatal(err)
	}
	o, err := Parse([]string{"-env", path})
	if err != nil || o.Model != "openai:sample" || o.Key != "mock" {
		t.Fatal("file settings")
	}
	t.Setenv("OPENAI_API_KEY", "override")
	o, err = Parse([]string{"-env", path, "openai:other"})
	if err != nil || o.Model != "openai:other" || o.Key != "override" {
		t.Fatal("environment precedence")
	}
	if _, err = Parse([]string{"-chat", "-checkout"}); err == nil {
		t.Fatal("modes")
	}
}
