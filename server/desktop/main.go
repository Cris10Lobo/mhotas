//go:build windows

// Command mhotas-desktop is the installable Windows tray app: the same server
// as the CLI, behind a window with a setup wizard, the pairing QR code and
// live status. Closing the window keeps it running in the tray.
//
// resource_windows_amd64.syso carries the exe's icon and manifest; regenerate
// it after changing build/icon.ico or build/app.manifest with `wails3 generate
// syso -icon build/icon.ico -manifest build/app.manifest -out resource_windows_amd64.syso`.
package main

import (
	"embed"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"mhotas/internal/logtail"
)

//go:embed frontend
var frontend embed.FS

//go:embed build/icon.png
var icon []byte

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "mhotas:", err)
		os.Exit(1)
	}
}

func run() error {
	minimized := flag.Bool("minimized", false, "start hidden in the tray (used by autostart)")
	autostart := flag.String("autostart", "", "set startup entries for this user, then exit: off, windows or msfs")
	flag.Parse()

	if *autostart != "" {
		return applyAutostart(*autostart)
	}

	dir := filepath.Join(os.Getenv("APPDATA"), "mhotas")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	configPath, err := seedConfig(dir)
	if err != nil {
		return err
	}
	logFile, err := openLog(filepath.Join(dir, "mhotas.log"))
	if err != nil {
		return err
	}
	defer logFile.Close()
	tail := logtail.New(500)
	log := slog.New(slog.NewMultiHandler(slog.NewTextHandler(logFile, nil), tail))
	applyInstallChoice(dir, log.Warn)

	svc := &Service{dir: dir, configPath: configPath, log: log, tail: tail}
	assets, _ := fs.Sub(frontend, "frontend")

	var win *application.WebviewWindow
	app := application.New(application.Options{
		Name:     "mHOTAS",
		Icon:     icon,
		Services: []application.Service{application.NewService(svc)},
		Assets:   application.AssetOptions{Handler: application.BundledAssetFileServer(assets)},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: "com.mhotas.desktop",
			// Autostart can fire twice (login, then MSFS); only a user's
			// launch should pop the window.
			OnSecondInstanceLaunch: func(d application.SecondInstanceData) {
				if !slices.Contains(d.Args, "--minimized") && !slices.Contains(d.Args, "-minimized") {
					win.Show()
					win.Focus()
				}
			},
		},
	})
	svc.app = app

	win = app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:     "mHOTAS",
		Width:     880,
		Height:    640,
		MinWidth:  720,
		MinHeight: 520,
		URL:       "/",
		Hidden:    *minimized,
	})
	win.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		win.Hide()
		e.Cancel()
	})

	tray := app.SystemTray.New()
	tray.SetIcon(icon)
	tray.SetTooltip("mHOTAS")
	menu := app.NewMenu()
	menu.Add("Open mHOTAS").OnClick(func(*application.Context) { win.Show(); win.Focus() })
	menu.AddSeparator()
	menu.Add("Quit").OnClick(func(*application.Context) { app.Quit() })
	tray.SetMenu(menu)
	tray.OnClick(func() { win.Show(); win.Focus() })

	go func() {
		for range time.Tick(time.Second) {
			tray.SetTooltip(svc.Status().Tooltip())
		}
	}()

	svc.start()
	defer svc.stop()
	return app.Run()
}

// openLog appends rather than truncates: a second launch opens the log before
// Wails sends it to the running instance and exits, and must not wipe that
// instance's log. Past 5 MB it starts over, keeping one previous file.
func openLog(path string) (*os.File, error) {
	if st, err := os.Stat(path); err == nil && st.Size() > 5<<20 {
		os.Rename(path, path+".old") // fails while the running instance has it open; fine
	}
	return os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
}

// seedConfig copies the config.json installed next to the exe into the
// user's data folder on first run: Program Files isn't writable, and the
// phone's calibration changes are saved to this file.
func seedConfig(dir string) (string, error) {
	path := filepath.Join(dir, "config.json")
	if _, err := os.Stat(path); err == nil {
		return path, nil
	}
	exe, err := os.Executable()
	if err != nil {
		return path, nil
	}
	src, err := os.Open(filepath.Join(filepath.Dir(exe), "config.json"))
	if err != nil {
		return path, nil // no bundled copy: config.Load falls back to defaults
	}
	defer src.Close()
	dst, err := os.Create(path)
	if err != nil {
		return "", fmt.Errorf("seeding config: %w", err)
	}
	defer dst.Close()
	if _, err := io.Copy(dst, src); err != nil {
		return "", fmt.Errorf("seeding config: %w", err)
	}
	return path, nil
}

func (s Status) Tooltip() string {
	switch {
	case !s.SetupDone:
		return "mHOTAS - setup required"
	case s.Error != "":
		return "mHOTAS - error"
	}
	sim, phone := "not connected", "not connected"
	if s.SimReady {
		sim = "connected"
	}
	if s.PhoneConnected {
		phone = "connected"
	}
	return "mHOTAS\nSim: " + sim + "\nPhone: " + phone
}
