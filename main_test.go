package main

import "testing"

func TestBindingValidatesCodeAndDate(t *testing.T) {
	greeter := Greeter{}

	if err := greeter.AddWatch("123"); err == nil {
		t.Fatal("AddWatch succeeded, want invalid code error")
	}
	if err := greeter.RemoveWatch("123"); err == nil {
		t.Fatal("RemoveWatch succeeded, want invalid code error")
	}
	if _, err := greeter.GetBars("123", "2026-01-01", "2026-01-31"); err == nil {
		t.Fatal("GetBars succeeded, want invalid code error")
	}
	if _, err := greeter.GetBars("000001", "bad", "2026-01-31"); err == nil {
		t.Fatal("GetBars succeeded, want invalid date error")
	}
}
