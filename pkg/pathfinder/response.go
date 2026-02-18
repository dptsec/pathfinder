package pathfinder

import (
	"fmt"
	"io/ioutil"
	"net/http"
	"strings"

	"github.com/agnivade/levenshtein"
)

type Response struct {
	Body       []byte
	StatusCode int
	Words      int
	Runner     *Runner
	Headers    http.Header
	Cookies    []string
	Request    string
	Payload    string
	Baseline   *Response
}

var defaultHeaders = []string{"Content-Type", "Server", "X-Powered-By", "Location"}

func NewResponse(resp *http.Response, runner *Runner, request, payload string) Response {
	var response Response

	response.Runner = runner
	response.Request = request
	response.StatusCode = resp.StatusCode
	response.Headers = resp.Header
	response.Words = 0
	response.Body, _ = ioutil.ReadAll(resp.Body)
	response.Payload = payload
	for _, c := range resp.Cookies() {
		response.Cookies = append(response.Cookies, c.Name)
	}

	return response
}

func (resp *Response) ParseBody() bool {
	body := string(resp.Body)
	if len(body) <= 0 {
		return false
	}

	resp.Words = len(strings.Fields(body))
	return true
}

func (resp *Response) Distance() int {
	if resp == nil || resp.Baseline == nil {
		return -1
	}

	if len(resp.Body) > 0 && len(resp.Baseline.Body) > 0 {
		return levenshtein.ComputeDistance(string(resp.Body), string(resp.Baseline.Body))
	}

	return -1
}

func CookieDifference(a, b []string) []string {
	mb := make(map[string]struct{}, len(b))
	for _, x := range b {
		mb[x] = struct{}{}
	}
	var diff []string
	for _, x := range a {
		if _, found := mb[x]; !found {
			diff = append(diff, x)
		}
	}
	return diff
}

func (resp *Response) Compare() {
	var msg strings.Builder
	confidence := 0
	base := resp.Baseline

	if base == nil || resp == nil {
		return
	}

	if base.StatusCode != resp.StatusCode {
		msg.WriteString(fmt.Sprintf("[*] StatusCode mismatch:\n\t%d != %d\n", base.StatusCode, resp.StatusCode))
		confidence++
	}

	resp.ParseBody()
	base.ParseBody()

	if distance := resp.Distance(); distance > 0 {
		msg.WriteString(fmt.Sprintf("[*] Levenshtein distance:\n\t%d\n", distance))
		confidence++
	}

	if resp.Words != base.Words {
		msg.WriteString(fmt.Sprintf("[*] Word count:\n\t%d != %d\n", resp.Words, base.Words))
		confidence++
	}

	if len(resp.Body) != len(base.Body) {
		msg.WriteString(fmt.Sprintf("[*] Body length:\n\t%d != %d bytes\n", len(resp.Body), len(base.Body)))
		confidence++
	}

	for _, h := range defaultHeaders {
		baseHeaders := base.Headers.Get(h)
		currHeaders := resp.Headers.Get(h)

		if baseHeaders == "" && currHeaders == "" {
			continue
		}

		if baseHeaders != currHeaders {
			confidence++
			msg.WriteString(fmt.Sprintf("[*] Header mismatch: %s\n\t%s != %s\n", h, baseHeaders, currHeaders))
		}
	}

	baseDiff := CookieDifference(base.Cookies, resp.Cookies)
	currDiff := CookieDifference(resp.Cookies, base.Cookies)
	if len(baseDiff) > 0 {
		msg.WriteString(fmt.Sprintf("[*] Cookie mismatch (missing):\n\t%v\n", baseDiff))
		confidence++
	}
	if len(currDiff) > 0 {
		msg.WriteString(fmt.Sprintf("[*] Cookie mismatch (has new):\n\t%v\n", currDiff))
		confidence++
	}

	summary := msg.String()
	if resp.Runner.Config.Verbose && summary != "" {
		fmt.Printf("%s", summary)
	}

	if confidence >= resp.Runner.Config.Confidence {
		fmt.Printf("[*] Potential hit (%s): %s\n\n", resp.Payload, resp.Request)
		resp.Runner.reportHit(resp.Payload, resp.Request, summary)
	}

	return
}
