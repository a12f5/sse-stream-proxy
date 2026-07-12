package main

import (
	"bytes"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// proxy forwards event streams from one upstream and records per-path counters.
type proxy struct {
	target *url.URL
	rec    *Recorder
	client *http.Client
}

// NewProxy returns a handler that streams the upstream response to the client.
func NewProxy(target *url.URL, rec *Recorder, timeout time.Duration) http.Handler {
	return &proxy{target: target, rec: rec, client: &http.Client{Timeout: timeout}}
}

var hopHeaders = []string{"Connection", "Keep-Alive", "Transfer-Encoding", "Upgrade", "Te", "Trailer"}

func (p *proxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	out := *p.target
	out.Path = joinPath(p.target.Path, r.URL.Path)
	out.RawQuery = r.URL.RawQuery

	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, out.String(), nil)
	if err != nil {
		http.Error(w, "bad upstream request", http.StatusBadGateway)
		return
	}
	for _, name := range []string{"Accept", "Last-Event-ID", "Cache-Control"} {
		if v := r.Header.Get(name); v != "" {
			req.Header.Set(name, v)
		}
	}
	if req.Header.Get("Accept") == "" {
		req.Header.Set("Accept", "text/event-stream")
	}

	started := time.Now()
	resp, err := p.client.Do(req)
	if err != nil {
		http.Error(w, "upstream unreachable", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	for _, name := range hopHeaders {
		resp.Header.Del(name)
	}
	for name, values := range resp.Header {
		for _, v := range values {
			w.Header().Add(name, v)
		}
	}
	w.WriteHeader(resp.StatusCode)

	flusher, _ := w.(http.Flusher)
	scanner := &eventScanner{}
	buf := make([]byte, 4096)
	var written int64
	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			scanner.Write(buf[:n])
			if _, err := w.Write(buf[:n]); err != nil {
				break
			}
			written += int64(n)
			if flusher != nil {
				flusher.Flush()
			}
		}
		if readErr != nil {
			break
		}
	}
	p.rec.Observe(r.URL.Path, scanner.Events(), written, time.Since(started))
}

func joinPath(base, path string) string {
	if base == "" || base == "/" {
		return path
	}
	return strings.TrimSuffix(base, "/") + "/" + strings.TrimPrefix(path, "/")
}

// eventScanner counts SSE events by tracking data lines and blank separators.
type eventScanner struct {
	buf     []byte
	pending bool
	events  int
}

// Write consumes a chunk of stream bytes and returns its length.
func (s *eventScanner) Write(p []byte) (int, error) {
	s.buf = append(s.buf, p...)
	for {
		i := bytes.IndexByte(s.buf, '\n')
		if i < 0 {
			break
		}
		line := bytes.TrimRight(s.buf[:i], "\r")
		s.buf = s.buf[i+1:]
		switch {
		case len(line) == 0:
			if s.pending {
				s.events++
				s.pending = false
			}
		case bytes.HasPrefix(line, []byte("data:")):
			s.pending = true
		}
	}
	return len(p), nil
}

// Events returns the number of completed events seen so far.
func (s *eventScanner) Events() int { return s.events }
