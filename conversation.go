package main

import "strings"

const (
	CHOOSING = iota
	TYPING_REPLY
	TYPING_CHOICE
)

type UserState struct {
	Step   int
	Data   map[string]string
	Choice string
}

func NewUserState() *UserState {
	return &UserState{
		Step: CHOOSING,
		Data: make(map[string]string),
	}
}

func FactsToString(data map[string]string) string {
	var b strings.Builder
	b.WriteString("\n")
	for k, v := range data {
		b.WriteString(k)
		b.WriteString(" - ")
		b.WriteString(v)
		b.WriteString("\n")
	}
	return b.String()
}
