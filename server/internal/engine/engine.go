// Package engine starts the server pipeline (backend, transport, telemetry)
// shared by the CLI and the desktop app.
package engine

import (
	"context"
	"fmt"
	"log/slog"

	"mhotas/internal/config"
	"mhotas/internal/control"
	"mhotas/internal/telemetry"
	"mhotas/internal/transport"
)

type Engine struct {
	Server  *transport.Server
	Backend control.Output
}

// startTelemetryFunc is nil for backends without a SimConnect read path.
type startTelemetryFunc func(sink telemetry.Sink)

// Start opens the backend and the UDP listener; ctx bounds the backend and
// telemetry, and the caller runs e.Server.Run and calls Close.
func Start(ctx context.Context, backendName, input string, cfg config.Config, configPath string, log *slog.Logger) (*Engine, error) {
	backend, startTelemetry, err := newBackend(ctx, backendName, input, log, cfg)
	if err != nil {
		return nil, err
	}
	srv, err := transport.New(cfg, backend, log, configPath)
	if err != nil {
		backend.Close()
		return nil, fmt.Errorf("starting transport: %w", err)
	}
	if startTelemetry != nil {
		startTelemetry(srv)
	}
	return &Engine{Server: srv, Backend: backend}, nil
}

func (e *Engine) Close() error { return e.Backend.Close() }
