package main

import "testing"

func TestFactsToString(t *testing.T) {
	data := map[string]string{
		"age":   "18",
		"color": "blue",
	}

	res := FactsToString(data)

	if res == "" {
		t.Fatal("empty result")
	}
}

func TestNewUserState(t *testing.T) {
	u := NewUserState()

	if u.Step != CHOOSING {
		t.Fatal("invalid initial step")
	}

	if len(u.Data) != 0 {
		t.Fatal("expected empty user data")
	}
}
