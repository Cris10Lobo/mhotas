//go:build windows

package main

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os/exec"
	"strconv"
	"sync"
	"time"

	"github.com/skip2/go-qrcode"
	"github.com/wailsapp/wails/v3/pkg/application"

	"mhotas/internal/config"
	"mhotas/internal/control/vjoy"
	"mhotas/internal/engine"
	"mhotas/internal/logtail"
)

// Service is bound to the frontend: its exported methods are what the
// window's JavaScript calls.
type Service struct {
	app        *application.App
	dir        string
	configPath string
	log        *slog.Logger
	tail       *logtail.LogTail

	// restartMu makes each stop, config save and start one step, so two
	// clicks can't interleave and the old server's CONFIG_SET saves are
	// finished before the config is rewritten.
	restartMu sync.Mutex

	mu     sync.Mutex
	eng    *engine.Engine
	input  string
	err    string
	cancel context.CancelFunc
	done   chan struct{}
}

type Status struct {
	SetupDone      bool
	Input          string
	SimReady       bool
	PhoneConnected bool
	PhoneName      string
	PhoneSeenAgo   int // seconds; -1 if no phone has connected yet
	SignedThrottle bool
	Error          string
}

type ConnectInfo struct {
	Addr     string
	AltAddrs []string
	QR       string // PNG data URL
	Error    string
}

type Binding = vjoy.Binding

type Autostart struct{ Windows, MSFS, MSFSFound bool }

func (s *Service) Status() Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	st := Status{SetupDone: s.input != "", Input: s.input, Error: s.err, PhoneSeenAgo: -1}
	if s.eng == nil {
		return st
	}
	st.SimReady = s.eng.Backend.Ready()
	ps := s.eng.Server.Status()
	st.PhoneConnected, st.PhoneName, st.SignedThrottle = ps.DeviceConnected, ps.DeviceName, ps.SignedThrottle
	if !ps.LastPhoneSeen.IsZero() {
		st.PhoneSeenAgo = int(time.Since(ps.LastPhoneSeen).Seconds())
	}
	return st
}

func (s *Service) ConnectInfo() ConnectInfo {
	cfg, err := config.Load(s.configPath)
	if err != nil {
		return ConnectInfo{Error: err.Error()}
	}
	ip, alts, err := engine.LANAddrs()
	if err != nil {
		return ConnectInfo{Error: err.Error()}
	}
	info := ConnectInfo{Addr: net.JoinHostPort(ip, strconv.Itoa(cfg.ListenPort))}
	for _, a := range alts {
		info.AltAddrs = append(info.AltAddrs, net.JoinHostPort(a, strconv.Itoa(cfg.ListenPort)))
	}
	png, err := qrcode.Encode(info.Addr, qrcode.Medium, 512)
	if err != nil {
		info.Error = err.Error()
		return info
	}
	info.QR = "data:image/png;base64," + base64.StdEncoding.EncodeToString(png)
	return info
}

func (s *Service) Logs() []string { return s.tail.Lines() }

func (s *Service) VJoyBindings() []Binding { return vjoy.Bindings() }

// SetInput saves the write path and restarts the server on it; the first
// call finishes setup.
func (s *Service) SetInput(input string) error {
	if input != "vjoy" && input != "simconnect" {
		return fmt.Errorf("unknown input %q", input)
	}
	s.restartMu.Lock()
	defer s.restartMu.Unlock()
	s.stop()
	defer s.start()
	cfg, err := config.Load(s.configPath)
	if err != nil {
		return err
	}
	cfg.Input = input
	return config.Save(s.configPath, cfg)
}

// Restart retries after a failed start, e.g. once vJoy is installed.
func (s *Service) Restart() {
	s.restartMu.Lock()
	defer s.restartMu.Unlock()
	s.stop()
	s.start()
}

func (s *Service) Autostart() Autostart { return autostartState() }

func (s *Service) SetAutostart(a Autostart) error {
	return errors.Join(setWindowsAutostart(a.Windows), setMSFSAutostart(a.MSFS))
}

func (s *Service) OpenDataFolder() error { return exec.Command("explorer", s.dir).Start() }

func (s *Service) OpenURL(url string) error { return s.app.Browser.OpenURL(url) }

// start runs the server on the saved input; a failure (vJoy missing, port
// taken) is kept for the window to show rather than ending the app.
func (s *Service) start() {
	s.mu.Lock()
	defer s.mu.Unlock()
	cfg, err := config.Load(s.configPath)
	if err != nil {
		s.err = err.Error()
		return
	}
	s.input, s.err = cfg.Input, ""
	if cfg.Input == "" {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	eng, err := engine.Start(ctx, "simconnect", cfg.Input, cfg, s.configPath, s.log)
	if err != nil {
		cancel()
		s.err = err.Error()
		s.log.Error("server failed to start", "err", err)
		return
	}
	s.log.Info("mhotas listening", "addr", eng.Server.Addr(), "input", cfg.Input)
	done := make(chan struct{})
	go func() {
		defer close(done)
		if err := eng.Server.Run(ctx); err != nil {
			s.log.Error("server stopped", "err", err)
		}
	}()
	s.eng, s.cancel, s.done = eng, cancel, done
}

func (s *Service) stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.eng == nil {
		return
	}
	s.cancel()
	<-s.done // the UDP port must be free before a restart binds it again
	s.eng.Close()
	s.eng = nil
}
