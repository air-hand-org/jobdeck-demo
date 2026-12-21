// Package transport provides the demo HTTP handlers.
package transport

import (
	"context"
	"net/http"
	"time"
)

const demoHelloPath = "/demo/hello"

// RegisterDemoHello adds a greeting gated by the local flag evaluation.
func RegisterDemoHello(mux *http.ServeMux, enabled func(context.Context) bool) {
	mux.HandleFunc(demoHelloPath, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if r.Method != http.MethodGet || !enabled(r.Context()) {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte("Hello from Jobdeck Demo!\n"))
	})
}

// NewHTTPHandler returns the demo HTTP handler multiplexer.
func NewHTTPHandler() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/", homeHandler)
	mux.HandleFunc("/healthz", healthzHandler)

	mux.HandleFunc("/200", okHandler)
	mux.HandleFunc("/403", forbiddenHandler)
	mux.HandleFunc("/404", notFoundHandler)
	mux.HandleFunc("/504", gatewayTimeoutHandler)
	mux.HandleFunc("/sleep/60", sleep60secHandler)
	return mux
}

func healthzHandler(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok\n"))
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == demoHelloPath {
		w.Header().Set("Cache-Control", "no-store")
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(`<!doctype html>
<html lang="en">
<head><meta charset="utf-8"><title>Jobdeck Demo App</title></head>
<body>
<h1>Jobdeck Demo App</h1>
<p>Use these paths to try HTTP requests from Jobdeck.</p>
<ul>
  <li><a href="/healthz">/healthz</a> — health check (200 OK)</li>
  <li><a href="/200">/200</a> — 200 OK</li>
  <li><a href="/403">/403</a> — 403 Forbidden</li>
  <li><a href="/404">/404</a> — 404 Not Found</li>
  <li><a href="/504">/504</a> — 504 Gateway Timeout</li>
  <li><a href="/sleep/60">/sleep/60</a> — waits 60 seconds before responding</li>
</ul>
</body>
</html>
`))
}

func okHandler(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok\n"))
}

func notFoundHandler(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusNotFound)
	_, _ = w.Write([]byte("not found\n"))
}

func forbiddenHandler(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusForbidden)
	_, _ = w.Write([]byte("forbidden\n"))
}

func gatewayTimeoutHandler(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusGatewayTimeout)
	_, _ = w.Write([]byte("gateway timeout\n"))
}

func sleep60secHandler(w http.ResponseWriter, _ *http.Request) {
	time.Sleep(60 * time.Second)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("sleep 60"))
}
