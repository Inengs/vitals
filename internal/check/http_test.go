package check

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func httpTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/ok", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("/missing", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})
	mux.HandleFunc("/redirect", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", "/ok")
		w.WriteHeader(http.StatusFound)
	})
	mux.HandleFunc("/onlyget", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
	return httptest.NewServer(mux)
}

func runHTTP(t *testing.T, cfg map[string]any) Result {
	t.Helper()
	chk, err := Build("http_reachable", cfg)
	if err != nil {
		t.Fatalf("Build(http_reachable, %v): %v", cfg, err)
	}
	return chk.Run(context.Background())
}

func TestHTTPReachableDefault(t *testing.T) {
	srv := httpTestServer(t)
	defer srv.Close()

	if got := runHTTP(t, map[string]any{"url": srv.URL + "/ok"}); got.Status != Pass {
		t.Errorf("200 default: got %v (%s), want Pass", got.Status, got.Message)
	}
	if got := runHTTP(t, map[string]any{"url": srv.URL + "/missing"}); got.Status != Fail {
		t.Errorf("404 default: got %v (%s), want Fail", got.Status, got.Message)
	}
	// A redirect alone does not prove the endpoint is healthy; the default
	// range is 200-299 since redirects are not followed.
	if got := runHTTP(t, map[string]any{"url": srv.URL + "/redirect"}); got.Status != Fail {
		t.Errorf("302 default: got %v (%s), want Fail", got.Status, got.Message)
	}
	if got := runHTTP(t, map[string]any{"url": srv.URL + "/redirect", "expect_status": "200-399"}); got.Status != Pass {
		t.Errorf("302 with expect 200-399: got %v (%s), want Pass", got.Status, got.Message)
	}
}

func TestHTTPReachableHeadFallbackToGet(t *testing.T) {
	srv := httpTestServer(t)
	defer srv.Close()

	if got := runHTTP(t, map[string]any{"url": srv.URL + "/onlyget"}); got.Status != Pass {
		t.Errorf("HEAD 405 with GET 200: got %v (%s), want Pass", got.Status, got.Message)
	}
}

func TestHTTPReachableExpectStatus(t *testing.T) {
	srv := httpTestServer(t)
	defer srv.Close()

	cases := []struct {
		url    string
		expect any
		want   Status
	}{
		{srv.URL + "/missing", 404, Pass},
		{srv.URL + "/missing", "2xx", Fail},
		{srv.URL + "/ok", "2xx", Pass},
		{srv.URL + "/ok", "200-299", Pass},
		{srv.URL + "/ok", 201, Fail},
	}
	for _, tc := range cases {
		got := runHTTP(t, map[string]any{"url": tc.url, "expect_status": tc.expect})
		if got.Status != tc.want {
			t.Errorf("url=%s expect=%v: got %v (%s), want %v", tc.url, tc.expect, got.Status, got.Message, tc.want)
		}
	}
}

func TestHTTPReachableFactoryValidation(t *testing.T) {
	for _, cfg := range []map[string]any{
		{},
		{"url": "://bad"},
		{"url": "ftp://example.com"},
		{"url": "http://example.com", "expect_status": "abc"},
		{"url": "http://example.com", "expect_status": 999},
		{"url": "http://example.com", "expect_status": "300-200"},
		{"url": 42},
	} {
		if _, err := Build("http_reachable", cfg); err == nil {
			t.Errorf("cfg %v: expected factory error", cfg)
		}
	}
}
