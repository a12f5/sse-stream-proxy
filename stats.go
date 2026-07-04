package main

import (
	"encoding/json"
	"net/http"
	"sync"
	"time"
)

// StreamStats is the per-path aggregate exposed by the /stats endpoint.
type StreamStats struct {
	Streams    int   `json:"streams"`
	Events     int   `json:"events"`
	Bytes      int64 `json:"bytes"`
	DurationMS int64 `json:"duration_ms"`
}

// Recorder aggregates counters per request path and serves them as JSON.
type Recorder struct {
	mu      sync.Mutex
	streams map[string]*StreamStats
}

// NewRecorder returns an empty recorder ready for use.
func NewRecorder() *Recorder {
	return &Recorder{streams: make(map[string]*StreamStats)}
}

// Observe folds one finished stream into the counters for path.
func (r *Recorder) Observe(path string, events int, bytes int64, dur time.Duration) {
	if path == "" {
		path = "/"
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	s, ok := r.streams[path]
	if !ok {
		s = &StreamStats{}
		r.streams[path] = s
	}
	s.Streams++
	s.Events += events
	s.Bytes += bytes
	s.DurationMS += dur.Milliseconds()
}

// Snapshot returns a copy of the current counters.
func (r *Recorder) Snapshot() map[string]StreamStats {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make(map[string]StreamStats, len(r.streams))
	for path, s := range r.streams {
		out[path] = *s
	}
	return out
}

// ServeHTTP writes the counters as indented JSON.
func (r *Recorder) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(r.Snapshot()); err != nil {
		http.Error(w, "encode failed", http.StatusInternalServerError)
	}
}
