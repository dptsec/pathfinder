package pathfinder

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

type Runner struct {
	Config    *Config
	Client    *http.Client
	Baselines map[string]*Response
	baseline  sync.RWMutex
	output    io.WriteCloser
	outputMu  sync.Mutex
	hits      int
	hitsMu    sync.Mutex
}

func NewRunner(config *Config) (*Runner, error) {
	var runner Runner
	proxyURL := http.ProxyFromEnvironment

	runner.Config = config
	runner.Baselines = make(map[string]*Response)
	timeout := time.Duration(config.Timeout) * time.Second
	if len(config.ProxyURL) > 0 {
		proxy, err := url.Parse(config.ProxyURL)
		if err == nil {
			proxyURL = http.ProxyURL(proxy)
		}
	}

	trunner := &http.Client{
		Timeout:       timeout,
		CheckRedirect: nil,
		Transport: &http.Transport{
			Proxy:               proxyURL,
			MaxConnsPerHost:     500,
			MaxIdleConns:        1000,
			MaxIdleConnsPerHost: 500,
			ForceAttemptHTTP2:   false,
			DialContext: (&net.Dialer{
				Timeout: timeout,
			}).DialContext,
			TLSHandshakeTimeout: timeout,
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: config.SkipTLSVerify,
				MinVersion:         tls.VersionTLS10,
				Renegotiation:      tls.RenegotiateOnceAsClient,
			},
		}}
	runner.Client = trunner

	if config.OutputFile != "" {
		file, err := os.OpenFile(config.OutputFile, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
		if err != nil {
			return nil, err
		}
		runner.output = file
	}

	return &runner, nil
}

func (runner *Runner) Close() error {
	if runner.output != nil {
		return runner.output.Close()
	}
	return nil
}

func (runner *Runner) doRequest(URL string) (*http.Response, context.CancelFunc, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(runner.Config.Timeout)*time.Second)

	var body io.Reader
	if len(runner.Config.Body) > 0 {
		body = strings.NewReader(runner.Config.Body)
	}

	req, err := http.NewRequestWithContext(ctx, runner.Config.Method, URL, body)
	if err != nil {
		cancel()
		return nil, nil, err
	}

	if len(runner.Config.Cookie) > 0 {
		req.Header.Set("Cookie", runner.Config.Cookie)
	}

	req.Header.Set("User-Agent", runner.Config.UserAgent)
	for key, values := range runner.Config.Headers {
		req.Header.Del(key)
		for _, value := range values {
			req.Header.Add(key, value)
		}
	}

	r, err := runner.Client.Do(req)
	if err != nil {
		cancel()
		return nil, nil, err
	}

	return r, cancel, nil
}

func (runner *Runner) baselineKey(rawURL string) (string, string, error) {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return "", "", err
	}
	key := fmt.Sprintf("%s://%s", parsed.Scheme, parsed.Host)
	host := key + "/"
	return key, host, nil
}

func (runner *Runner) ensureBaseline(URL string) (*Response, error) {
	key, host, err := runner.baselineKey(URL)
	if err != nil {
		return nil, err
	}

	runner.baseline.RLock()
	if base, ok := runner.Baselines[key]; ok {
		runner.baseline.RUnlock()
		return base, nil
	}
	runner.baseline.RUnlock()

	resp, cancel, err := runner.doRequest(host)
	if err != nil {
		return nil, err
	}
	defer cancel()
	defer resp.Body.Close()
	baseline := NewResponse(resp, runner, host, "baseline")
	baseline.ParseBody()

	runner.baseline.Lock()
	defer runner.baseline.Unlock()
	if existing, ok := runner.Baselines[key]; ok {
		return existing, nil
	}
	runner.Baselines[key] = &baseline
	return &baseline, nil
}

func (runner *Runner) Fetch(URL, payload string) (*Response, error) {
	base, err := runner.ensureBaseline(URL)
	if err != nil {
		return nil, err
	}

	resp, cancel, err := runner.doRequest(URL)
	if err != nil {
		return nil, err
	}
	defer cancel()
	defer resp.Body.Close()

	response := NewResponse(resp, runner, URL, payload)
	response.Baseline = base
	return &response, nil
}

func (runner *Runner) reportHit(payload, request, details string) {
	runner.recordHit()
	if runner.output == nil {
		return
	}
	runner.outputMu.Lock()
	defer runner.outputMu.Unlock()
	report := fmt.Sprintf("Payload: %s\nTarget: %s\n%s\n", payload, request, details)
	_, _ = runner.output.Write([]byte(report))
}

func (runner *Runner) recordHit() {
	runner.hitsMu.Lock()
	defer runner.hitsMu.Unlock()
	runner.hits++
}

func (runner *Runner) HitCount() int {
	runner.hitsMu.Lock()
	defer runner.hitsMu.Unlock()
	return runner.hits
}
