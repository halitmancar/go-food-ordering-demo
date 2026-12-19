package ui

import "testing"

func TestEvent(t *testing.T) {
	for _, e := range []event{{"bad", "nova", "test", 1}, {"result", "nova", "", -1}, {"result", "other", "test", 1}} {
		if _, err := encodeEvent(e); err == nil {
			t.Fatal(e)
		}
	}
	if _, err := encodeEvent(event{"approval", "luna", "test", 0}); err != nil {
		t.Fatal(err)
	}
}
func TestCards(t *testing.T) {
	for _, msg := range []string{"Age verification required", "Invalid code", "subtotal 1", "#1 delivered", "Type CONFIRM", "available=false"} {
		if _, err := Encode("result", "luna", msg, 0, []string{"menu"}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := Encode("result", "luna", "note", 1, make([]string, 9)); err == nil {
		t.Fatal("schema did not reject audit length")
	}
}
