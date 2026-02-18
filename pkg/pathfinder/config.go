package pathfinder

import (
	"fmt"
	"net/http"
	"os"
	"strings"
)

type Config struct {
	Confidence    int
	Cookie        string
	Method        string
	OutputFile    string
	ProxyURL      string
	Rate          int
	StopError     bool
	Timeout       int
	Threads       int
	UserAgent     string
	SkipTLSVerify bool
	Verbose       bool
	Headers       http.Header
	Body          string
}

func NewConfig() *Config {
	config := Config{
		Headers: make(http.Header),
	}

	return &config
}

func (c *Config) Print() {
	fmt.Printf("[*] Configuration:\n")
	fmt.Printf("- Confidence cut-off:\t%d\n", c.Confidence)
	fmt.Printf("- Request method:\t%s\n", c.Method)
	fmt.Printf("- Proxy URL:\t\t%s\n", c.ProxyURL)
	fmt.Printf("- Rate-limiting:\t%d requests/second\n", c.Rate)
	fmt.Printf("- Request timeout:\t%d seconds\n", c.Timeout)
	fmt.Printf("- Total threads:\t%d\n", c.Threads)
	fmt.Printf("- HTTP User-Agent:\t%s\n", c.UserAgent)
	fmt.Printf("- Skip TLS verify:\t%v\n", c.SkipTLSVerify)
	fmt.Printf("- Custom headers:\t%d\n", len(c.Headers))
	fmt.Printf("- Body enabled:\t%v\n", len(c.Body) > 0)
	fmt.Printf("- Stop on errors:\t%v\n\n", c.StopError)
}

func (c *Config) Prepare() error {
	if c.Headers == nil {
		c.Headers = make(http.Header)
	}

	if strings.HasPrefix(c.Body, "@") {
		path := strings.TrimPrefix(c.Body, "@")
		contents, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		c.Body = string(contents)
	}

	return nil
}
