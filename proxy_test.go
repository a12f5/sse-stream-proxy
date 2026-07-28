package main

import (
	"io"
	"testing"
)

func TestEventScanner(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want int
	}{
		{"empty", "", 0},
		{"single event", "data: one\n\n", 1},
		{"two events", "data: one\n\ndata: two\n\n", 2},
		{"comment only", ": keepalive\n\n", 0},
		{"multiline data", "data: a\ndata: b\n\n", 1},
		{"crlf endings", "data: one\r\n\r\n", 1},
		{"unterminated tail", "data: one\n", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := &eventScanner{}
			if _, err := io.WriteString(s, tc.in); err != nil {
				t.Fatalf("write: %v", err)
			}
			if got := s.Events(); got != tc.want {
				t.Fatalf("events = %d, want %d", got, tc.want)
			}
		})
	}
}
