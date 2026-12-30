package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/air-hand-org/jobdeck-demo/internal/transport"
	flagd "github.com/open-feature/go-sdk-contrib/providers/flagd/pkg"
	"github.com/open-feature/go-sdk/openfeature"
)

// configureFlagDemo registers the experiment only when explicitly enabled.
func configureFlagDemo(mux *http.ServeMux) error {
	host := strings.TrimSpace(os.Getenv("FLAGD_HOST"))
	port := strings.TrimSpace(os.Getenv("FLAGD_PORT"))
	if host == "" && port == "" {
		return nil
	}
	if host == "" || port == "" {
		return fmt.Errorf("FLAGD_HOST and FLAGD_PORT must be supplied together")
	}
	parsedPort, err := strconv.ParseUint(port, 10, 16)
	if err != nil || parsedPort == 0 {
		return fmt.Errorf("FLAGD_PORT must be an integer from 1 through 65535")
	}

	provider, err := flagd.NewProvider(flagd.WithRPCResolver(), flagd.WithHost(host), flagd.WithPort(uint16(parsedPort)), flagd.WithoutCache())
	if err != nil {
		return fmt.Errorf("construct flagd RPC provider: %w", err)
	}
	const domain = "demo-flags"
	if err := openfeature.SetNamedProvider(domain, provider); err != nil {
		return fmt.Errorf("register flagd RPC provider: %w", err)
	}
	client := openfeature.NewClient(domain)
	transport.RegisterDemoHello(mux, func(ctx context.Context) bool {
		ctx, cancel := context.WithTimeout(ctx, 250*time.Millisecond)
		defer cancel()
		enabled, err := client.BooleanValue(ctx, "demo-hello-enabled", false, openfeature.EvaluationContext{})
		if err != nil {
			slog.WarnContext(ctx, "demo flag evaluation failed", "fallback", false)
			return false
		}
		return enabled
	})
	return nil
}
