//go:build windows

package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows/registry"

	"mhotas/internal/msfs"
)

const (
	runKey     = `Software\Microsoft\Windows\CurrentVersion\Run`
	runValue   = "mHOTAS"
	installKey = `Software\mHOTAS`
)

// applyInstallChoice applies the installer's startup choices for whoever runs
// the app. The installer runs elevated, possibly as another account, so it
// only records the choice (HKLM\Software\mHOTAS "Startup", e.g.
// "windows,msfs,"); each user picks it up on their next launch, once per
// distinct choice, so a later change in Settings sticks.
func applyInstallChoice(dir string, log func(msg string, args ...any)) {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, installKey, registry.QUERY_VALUE)
	if err != nil {
		return // not installed, e.g. make desktop
	}
	choice, _, err := k.GetStringValue("Startup")
	k.Close()
	if err != nil {
		return
	}
	marker := filepath.Join(dir, "startup-applied")
	if applied, err := os.ReadFile(marker); err == nil && string(applied) == choice {
		return
	}
	err = errors.Join(
		setWindowsAutostart(strings.Contains(choice, "windows")),
		setMSFSAutostart(strings.Contains(choice, "msfs")),
	)
	if err != nil {
		log("applying installer startup options", "err", err)
	}
	os.WriteFile(marker, []byte(choice), 0o644)
}

// applyAutostart backs --autostart: "off" clears both entries (run by the
// uninstaller), "windows" and "msfs" each turn one on.
func applyAutostart(which string) error {
	switch which {
	case "off":
		return errors.Join(setWindowsAutostart(false), setMSFSAutostart(false))
	case "windows":
		return setWindowsAutostart(true)
	case "msfs":
		return setMSFSAutostart(true)
	}
	return fmt.Errorf("unknown -autostart %q (want off, windows or msfs)", which)
}

func autostartState() Autostart {
	var a Autostart
	if k, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.QUERY_VALUE); err == nil {
		_, _, err = k.GetStringValue(runValue)
		a.Windows = err == nil
		k.Close()
	}
	for _, p := range msfs.ExeXMLPaths() {
		a.MSFSFound = true
		a.MSFS = a.MSFS || msfs.Registered(p)
	}
	return a
}

func setWindowsAutostart(on bool) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, runKey, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("start with Windows: %w", err)
	}
	defer k.Close()
	if !on {
		if err := k.DeleteValue(runValue); err != nil && !errors.Is(err, registry.ErrNotExist) {
			return fmt.Errorf("start with Windows: %w", err)
		}
		return nil
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	return k.SetStringValue(runValue, `"`+exe+`" --minimized`)
}

// setMSFSAutostart edits every MSFS 2024 install found; with none, turning it
// on is an error so the user isn't told it worked.
func setMSFSAutostart(on bool) error {
	paths := msfs.ExeXMLPaths()
	if on && len(paths) == 0 {
		return errors.New("start with MSFS: no MSFS 2024 install found")
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	var errs []error
	for _, p := range paths {
		if on {
			errs = append(errs, msfs.Register(p, exe, "--minimized"))
		} else {
			errs = append(errs, msfs.Unregister(p))
		}
	}
	return errors.Join(errs...)
}
