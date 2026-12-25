package transport

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDemoHelloReflectsEveryEvaluation(t *testing.T) {
	mux := NewHTTPHandler()
	enabled := false
	RegisterDemoHello(mux, func(context.Context) bool { return enabled })
	for _, tc := range []struct {
		method  string
		enabled bool
		status  int
	}{
		{http.MethodGet, false, http.StatusNotFound},
		{http.MethodGet, true, http.StatusOK},
		{http.MethodPost, true, http.StatusNotFound},
		{http.MethodGet, false, http.StatusNotFound},
	} {
		enabled = tc.enabled
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, httptest.NewRequest(tc.method, "/demo/hello", nil))
		if response.Code != tc.status || response.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("%s (enabled=%t): status %d, cache control %q", tc.method, enabled, response.Code, response.Header().Get("Cache-Control"))
		}
		if tc.status == http.StatusOK && response.Body.String() != "Hello from Jobdeck Demo!\n" {
			t.Fatalf("unexpected greeting: %q", response.Body.String())
		}
	}
}

func TestUnregisteredPathsReturnNotFound(t *testing.T) {
	mux := NewHTTPHandler()
	for _, path := range []string{"/unknown", "/demo/hello", "/healthz/extra"} {
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		if response.Code != http.StatusNotFound {
			t.Errorf("%s: got %d, want 404", path, response.Code)
		}
	}
}

func TestHomeListsSupportedRoutes(t *testing.T) {
	mux := NewHTTPHandler()
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/", nil))
	if response.Code != http.StatusOK || !strings.HasPrefix(response.Header().Get("Content-Type"), "text/html") {
		t.Errorf("home response: status %d, content type %q", response.Code, response.Header().Get("Content-Type"))
	}
	for _, path := range []string{"/healthz", "/200", "/403", "/404", "/504", "/sleep/60"} {
		_, pattern := mux.Handler(httptest.NewRequest(http.MethodGet, path, nil))
		if pattern != path {
			t.Errorf("route %s matched %q", path, pattern)
		}
		if !strings.Contains(response.Body.String(), `href="`+path+`"`) {
			t.Errorf("missing home link to %s", path)
		}
	}
}
