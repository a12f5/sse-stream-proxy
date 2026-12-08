package main

import (
	"io"
	"testing"
)

func TestEventScannerSplitWrites(t *testing.T) {
	s := &eventScanner{}
	for _, chunk := range []string{"da", "ta: one\n", "\n", "data: two\n\n"} {
		if _, err := io.WriteString(s, chunk); err != nil {
			t.Fatalf("write %q: %v", chunk, err)
		}
	}
	if got := s.Events(); got != 2 {
		t.Fatalf("events = %d, want 2", got)
	}
}
