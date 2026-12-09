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

	cancel        context.CancelFunc
	telemetryDone <-chan struct{} // nil without a telemetry worker
}

// startTelemetryFunc is nil for backends without a SimConnect read path. It
// returns a channel closed when the worker exits, nil if it never started.
type startTelemetryFunc func(sink telemetry.Sink) <-chan struct{}

// Start opens the backend and the UDP listener; ctx bounds the backend and
// telemetry, and the caller runs e.Server.Run and calls Close.
func Start(ctx context.Context, backendName, input string, cfg config.Config, configPath string, log *slog.Logger) (*Engine, error) {
	// A typo must not quietly pick SimConnect: newBackend treats anything
	// but "vjoy" as SimConnect.
	if backendName == "simconnect" && input != "vjoy" && input != "simconnect" {
		return nil, fmt.Errorf("unknown input %q (want vjoy or simconnect)", input)
	}
	ctx, cancel := context.WithCancel(ctx)
	backend, startTelemetry, err := newBackend(ctx, backendName, input, log, cfg)
	if err != nil {
		cancel()
		return nil, err
	}
	srv, err := transport.New(cfg, backend, log, configPath)
	if err != nil {
		cancel()
		backend.Close()
		return nil, fmt.Errorf("starting transport: %w", err)
	}
	e := &Engine{Server: srv, Backend: backend, cancel: cancel}
	if startTelemetry != nil {
		e.telemetryDone = startTelemetry(srv)
	}
	return e, nil
}

// Close stops telemetry and waits for it, applies the axis failsafe, then
// closes the backend: the telemetry worker can write the vJoy throttle, a
// restart re-acquires the same device, and the sim shouldn't keep the last
// deflection while nothing is driving it. Call it after Server.Run returns.
func (e *Engine) Close() error {
	e.cancel()
	if e.telemetryDone != nil {
		<-e.telemetryDone
	}
	e.Server.Failsafe()
	return e.Backend.Close()
}
