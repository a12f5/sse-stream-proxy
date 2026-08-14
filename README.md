# sse-stream-proxy

A small reverse proxy for server-sent event feeds. It forwards an upstream
text/event-stream to any number of clients, flushes every chunk as it arrives,
and keeps counters so you can tell when a stream goes quiet.

Long-lived responses are easy to buffer or time out by accident. When the
upstream is fed by a webhook relay or a git hook, a stalled stream is hard to
spot, so this proxy keeps per-path totals for events, bytes, and duration.

## What it does

- forwards GET requests to the upstream and copies the stream headers
- flushes after every read so clients see events immediately
- counts events as blank-line separated blocks with at least one data: line
- ignores comment lines such as : keepalive
- records streams, events, bytes, and duration per request path
- serves the counters as JSON on /stats

## Usage

    go build -o sseproxy .
    ./sseproxy --listen :8080 --upstream http://localhost:9000

Point a client at the proxy and watch the counters:

    curl -N http://localhost:8080/events
    curl -s http://localhost:8080/stats

```json
{
  "/events": {
    "streams": 2,
    "events": 41,
    "bytes": 5330,
    "duration_ms": 12004
  }
}
```

From source:

    git clone https://github.com/a12f5/sse-stream-proxy
    cd sse-stream-proxy && go run . --listen :8080

## Caveats

- one upstream base URL per process; path and query pass through
- duration is the time the stream stayed open, not per event
- counters live in memory and reset on restart

## Tests

    go test ./...
