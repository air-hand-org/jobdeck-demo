package transport

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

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
