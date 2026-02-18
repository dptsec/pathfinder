package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/dptsec/pathfinder/pkg/pathfinder"
	"github.com/dptsec/pathfinder/pkg/utils"
)

func GetFlags(config *pathfinder.Config) {
	flag.IntVar(&config.Confidence, "c", 3, "Confidence level for a positive finding")
	flag.StringVar(&config.Cookie, "C", "", "Cookie data")
	flag.StringVar(&config.Method, "m", "GET", "HTTP method")
	flag.StringVar(&config.OutputFile, "o", "", "Output file for potential findings")
	flag.StringVar(&config.ProxyURL, "p", "", "Proxy URL")
	flag.BoolVar(&config.StopError, "e", false, "Stop when >=75% of requests have returned an error")
	flag.IntVar(&config.Rate, "r", 50, "Maximum requests per second")
	flag.IntVar(&config.Timeout, "T", 10, "HTTP request timeout (seconds)")
	flag.IntVar(&config.Threads, "t", 5, "Concurrent threads to use")
	flag.StringVar(&config.UserAgent, "u", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/114.0.0.0 Safari/537.36", "User-Agent")
	flag.BoolVar(&config.SkipTLSVerify, "k", false, "Skip TLS certificate verification")
	flag.StringVar(&config.Body, "body", "", "HTTP request body or @path to read from file")
	flag.Func("H", "Custom header in 'Key: Value' format (repeatable)", func(value string) error {
		parts := strings.SplitN(value, ":", 2)
		if len(parts) != 2 {
			return fmt.Errorf("invalid header %q, expected 'Key: Value'", value)
		}
		key := strings.TrimSpace(parts[0])
		if key == "" {
			return fmt.Errorf("header name cannot be empty")
		}
		config.Headers.Add(key, strings.TrimSpace(parts[1]))
		return nil
	})
	flag.BoolVar(&config.Verbose, "v", false, "Verbose mode - show all confidence level checks")
	flag.Parse()
}

func main() {
	config := pathfinder.NewConfig()
	GetFlags(config)
	if err := config.Prepare(); err != nil {
		fmt.Printf("[-] Failed to prepare configuration: %v\n", err)
		os.Exit(1)
	}

	job := pathfinder.NewJob(config)

	config.Print()
	input := bufio.NewScanner(os.Stdin)
	for input.Scan() {
		current, err := utils.CheckURL(input.Text())
		if err != nil {
			fmt.Printf("[-] Error: %v\n", err)
			continue
		}

		for _, candidate := range pathfinder.CreatePayloads(current) {
			job.Queue(candidate.URL, candidate.Description)
		}
	}
	if err := job.Start(); err != nil {
		fmt.Printf("[-] job.Start(): %v\n", err)
	}
}
