package service

import "testing"

func TestCapitalizeEmptyString(t *testing.T) {
	if got := Capitalize(""); got != "" {
		t.Fatalf("got %q", got)
	}
}
