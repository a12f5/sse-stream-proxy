package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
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

func TestProxyRecordsStream(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		io.WriteString(w, "data: one\n\n")
		io.WriteString(w, ": keepalive\n\n")
		io.WriteString(w, "data: two\n\n")
	}))
	defer upstream.Close()

	target, err := url.Parse(upstream.URL)
	if err != nil {
		t.Fatalf("parse upstream: %v", err)
	}

	rec := NewRecorder()
	front := httptest.NewServer(NewProxy(target, rec, 0))
	defer front.Close()

	resp, err := http.Get(front.URL + "/events")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	body, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	if !strings.Contains(string(body), "data: two") {
		t.Fatalf("body missing second event: %q", body)
	}

	deadline := time.Now().Add(2 * time.Second)
	for {
		snap := rec.Snapshot()
		if s, ok := snap["/events"]; ok && s.Events == 2 {
			if s.Streams != 1 {
				t.Fatalf("streams = %d, want 1", s.Streams)
			}
			if s.Bytes == 0 {
				t.Fatal("bytes not recorded")
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("counters not recorded: %+v", snap)
		}
		time.Sleep(10 * time.Millisecond)
	}
}
