package config

import "testing"

func TestString(t *testing.T) {
	t.Setenv("VCRM_TEST", "")
	if got := String("VCRM_TEST", "d"); got != "d" {
		t.Fatalf("empty: got %q", got)
	}
	t.Setenv("VCRM_TEST", "v")
	if got := String("VCRM_TEST", "d"); got != "v" {
		t.Fatalf("set: got %q", got)
	}
}
