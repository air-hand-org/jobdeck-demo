package main

import (
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/air-hand-org/jobdeck-demo/internal/transport"
	"github.com/open-feature/go-sdk/openfeature"
)

func TestFlagDemoHidesGreetingWhenFlagdUnavailable(t *testing.T) {
	// Reserve a port without serving flagd RPCs on it.
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()
	host, port, err := net.SplitHostPort(listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("FLAGD_HOST", host)
	t.Setenv("FLAGD_PORT", port)
	mux := transport.NewHTTPHandler()
	t.Cleanup(openfeature.Shutdown)
	if err := configureFlagDemo(mux); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodGet, "/demo/hello", nil)
	if _, pattern := mux.Handler(request); pattern != "/demo/hello" {
		t.Fatalf("configured route matched %q", pattern)
	}
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	if response.Code != http.StatusNotFound {
		t.Fatalf("unavailable flagd route status = %d, want 404", response.Code)
	}
}

func TestFlagDemoOptIn(t *testing.T) {
	for _, tc := range []struct {
		name, host, port string
		wantErr          bool
	}{
		{name: "unset"},
		{name: "host only", host: "localhost", wantErr: true},
		{name: "port only", port: "8013", wantErr: true},
		{name: "invalid port", host: "localhost", port: "65536", wantErr: true},
		{name: "zero port", host: "localhost", port: "0", wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("FLAGD_HOST", tc.host)
			t.Setenv("FLAGD_PORT", tc.port)
			mux := transport.NewHTTPHandler()
			if err := configureFlagDemo(mux); (err != nil) != tc.wantErr {
				t.Fatalf("configuration error = %v, want error: %t", err, tc.wantErr)
			}
			request := httptest.NewRequest(http.MethodGet, "/demo/hello", nil)
			if _, pattern := mux.Handler(request); pattern != "/" {
				t.Fatalf("unconfigured route matched %q, want home fallback", pattern)
			}
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)
			if response.Code != http.StatusNotFound {
				t.Fatalf("unconfigured route status = %d, want 404", response.Code)
			}
		})
	}
}
