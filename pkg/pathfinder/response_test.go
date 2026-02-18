package pathfinder

import (
	"bytes"
	"net/http"
	"testing"
)

type bufferCloser struct {
	bytes.Buffer
}

func (b *bufferCloser) Close() error { return nil }

func TestResponse_ParseBody(t *testing.T) {
	resp := &Response{Body: []byte("one\ttwo  three\n"), Words: 0}
	if !resp.ParseBody() {
		t.Fatalf("ParseBody() returned false")
	}
	if resp.Words != 3 {
		t.Fatalf("expected 3 words, got %d", resp.Words)
	}
}

func TestResponse_Distance(t *testing.T) {
	runner := &Runner{Config: NewConfig()}
	base := &Response{Body: []byte("aaaa"), Runner: runner}
	resp := &Response{Body: []byte("aaab"), Runner: runner, Baseline: base}
	if got := resp.Distance(); got != 1 {
		t.Fatalf("Distance() = %d, want 1", got)
	}
}

func TestCookieDifference(t *testing.T) {
	a := []string{"a", "b", "c"}
	b := []string{"a", "c"}
	diff := CookieDifference(a, b)
	if len(diff) != 1 || diff[0] != "b" {
		t.Fatalf("CookieDifference() = %v, want [b]", diff)
	}
}

func TestResponse_Compare_WritesReport(t *testing.T) {
	config := NewConfig()
	config.Confidence = 1
	config.Verbose = true
	runner := &Runner{Config: config}
	buf := &bufferCloser{}
	runner.output = buf

	base := &Response{
		Body:       []byte("baseline body"),
		StatusCode: http.StatusOK,
		Headers:    http.Header{"Content-Type": []string{"text/plain"}},
		Cookies:    []string{"session"},
	}

	resp := &Response{
		Body:       []byte("different body"),
		StatusCode: http.StatusForbidden,
		Headers:    http.Header{"Content-Type": []string{"text/html"}},
		Cookies:    []string{"session", "new"},
		Runner:     runner,
		Request:    "https://www.example.com/test",
		Payload:    "Generic path traversal",
		Baseline:   base,
	}

	resp.Compare()

	if buf.Len() == 0 {
		t.Fatalf("expected report to be written")
	}
	if !bytes.Contains(buf.Bytes(), []byte("Payload: Generic path traversal")) {
		t.Fatalf("report missing payload description")
	}
}
