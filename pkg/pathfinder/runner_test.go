package pathfinder

import (
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

type recordedRequest struct {
	Path   string
	Header http.Header
	Body   string
}

func TestRunnerFetchCustomHeadersAndBody(t *testing.T) {
	var (
		mu       sync.Mutex
		requests []recordedRequest
	)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_ = r.Body.Close()
		mu.Lock()
		requests = append(requests, recordedRequest{Path: r.URL.Path, Header: r.Header.Clone(), Body: string(body)})
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	defer server.Close()

	config := NewConfig()
	config.Timeout = 2
	config.Method = "POST"
	config.UserAgent = "runner-test"
	config.Headers.Set("X-Test", "runner")
	config.Body = "payload-body"

	runner, err := NewRunner(config)
	if err != nil {
		t.Fatalf("NewRunner() error = %v", err)
	}
	defer func() { _ = runner.Close() }()

	if _, err := runner.Fetch(server.URL+"/target", "payload-desc"); err != nil {
		t.Fatalf("Fetch() error = %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(requests) != 2 {
		t.Fatalf("expected 2 requests (baseline + payload), got %d", len(requests))
	}

	hit := requests[1]
	if hit.Header.Get("X-Test") != "runner" {
		t.Fatalf("custom header not forwarded")
	}
	if hit.Header.Get("User-Agent") != "runner-test" {
		t.Fatalf("user-agent not forwarded")
	}
	if hit.Body != "payload-body" {
		t.Fatalf("expected body %q, got %q", "payload-body", hit.Body)
	}
}
