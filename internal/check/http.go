package check

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// httpCheck verifies an HTTP(S) endpoint answers with an expected status.
type httpCheck struct {
	url        string
	expectMin  int
	expectMax  int
	hasExpect  bool
	expectDesc string
}

func init() {
	RegisterWithFields("http_reachable", []string{"url", "expect_status"}, func(cfg map[string]any) (Check, error) {
		rawURL, err := strField(cfg, "url")
		if err != nil {
			return nil, fmt.Errorf("http_reachable: %w", err)
		}
		if strings.TrimSpace(rawURL) == "" {
			return nil, fmt.Errorf("http_reachable: missing %q", "url")
		}
		parsed, err := url.Parse(rawURL)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
			return nil, fmt.Errorf("http_reachable: invalid url %q", rawURL)
		}

		c := &httpCheck{url: rawURL, expectDesc: "200-299"}
		if raw, present := cfg["expect_status"]; present && raw != nil {
			min, max, err := parseStatusExpectation(raw)
			if err != nil {
				return nil, fmt.Errorf("http_reachable: %w", err)
			}
			c.expectMin, c.expectMax, c.hasExpect = min, max, true
			c.expectDesc = describeStatusRange(min, max)
		}
		return c, nil
	})
}

// parseStatusExpectation accepts an exact status (8080-style int, e.g. 200),
// a numeric range ("200-299"), or a class pattern ("2xx").
func parseStatusExpectation(raw any) (min, max int, err error) {
	valid := func(n int) bool { return n >= 100 && n <= 599 }

	switch v := raw.(type) {
	case int:
		min, max = v, v
	case int64:
		min, max = int(v), int(v)
	case uint64:
		min, max = int(v), int(v)
	case float64:
		if v != float64(int(v)) {
			return 0, 0, fmt.Errorf("expect_status must be an integer")
		}
		min, max = int(v), int(v)
	case string:
		s := strings.TrimSpace(strings.ToLower(v))
		if strings.HasSuffix(s, "xx") && len(s) == 3 {
			digit, convErr := strconv.Atoi(s[:1])
			if convErr != nil {
				return 0, 0, fmt.Errorf("invalid expect_status %q", v)
			}
			min, max = digit*100, digit*100+99
			break
		}
		if lo, hi, found := strings.Cut(s, "-"); found {
			loN, err1 := strconv.Atoi(strings.TrimSpace(lo))
			hiN, err2 := strconv.Atoi(strings.TrimSpace(hi))
			if err1 != nil || err2 != nil {
				return 0, 0, fmt.Errorf("invalid expect_status %q", v)
			}
			min, max = loN, hiN
			break
		}
		n, convErr := strconv.Atoi(s)
		if convErr != nil {
			return 0, 0, fmt.Errorf("invalid expect_status %q", v)
		}
		min, max = n, n
	default:
		return 0, 0, fmt.Errorf("expect_status must be a number or a range such as \"200-299\"")
	}

	if !valid(min) || !valid(max) || min > max {
		return 0, 0, fmt.Errorf("invalid expect_status range %d-%d", min, max)
	}
	return min, max, nil
}

func describeStatusRange(min, max int) string {
	if min == max {
		return strconv.Itoa(min)
	}
	return fmt.Sprintf("%d-%d", min, max)
}

func (h *httpCheck) Run(ctx context.Context) Result {
	min, max := 200, 299
	if h.hasExpect {
		min, max = h.expectMin, h.expectMax
	}

	client := &http.Client{
		// Report the redirect response itself instead of following it.
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	status, err := h.do(ctx, client, http.MethodHead)
	if err == nil && (status == http.StatusMethodNotAllowed || status == http.StatusNotImplemented) {
		status, err = h.do(ctx, client, http.MethodGet)
	}
	if err != nil {
		return Result{
			Name:    h.url,
			Status:  Fail,
			Message: fmt.Sprintf("request failed: %v", err),
		}
	}

	if status >= min && status <= max {
		return Result{
			Name:    h.url,
			Status:  Pass,
			Message: fmt.Sprintf("HTTP %d", status),
		}
	}

	return Result{
		Name:    h.url,
		Status:  Fail,
		Message: fmt.Sprintf("HTTP %d (wanted %s)", status, h.expectDesc),
	}
}

func (h *httpCheck) do(ctx context.Context, client *http.Client, method string) (int, error) {
	req, err := http.NewRequestWithContext(ctx, method, h.url, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("User-Agent", "vitals")

	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	// Drain a bounded amount so the connection can close cleanly.
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<16))

	return resp.StatusCode, nil
}
