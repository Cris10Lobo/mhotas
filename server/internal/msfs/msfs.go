// Package msfs registers an exe to launch with MSFS 2024 through the sim's
// exe.xml, the file add-ons such as FSUIPC use to start alongside it.
package msfs

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const (
	addonName = "mHOTAS"
	docEnd    = "</SimBase.Document>"
	newDoc    = `<?xml version="1.0" encoding="Windows-1252"?>
<SimBase.Document Type="Launch" version="1,0">
  <Descr>Launch</Descr>
  <Filename>EXE.xml</Filename>
  <Disabled>False</Disabled>
  <Launch.ManualLoad>False</Launch.ManualLoad>
</SimBase.Document>
`
)

// ExeXMLPaths returns exe.xml for each MSFS 2024 install found (Store, then
// Steam), judged by its folder existing, whether or not the file does yet.
func ExeXMLPaths() []string {
	var out []string
	for _, dir := range []string{
		filepath.Join(os.Getenv("LOCALAPPDATA"), `Packages\Microsoft.Limitless_8wekyb3d8bbwe\LocalCache`),
		filepath.Join(os.Getenv("APPDATA"), "Microsoft Flight Simulator 2024"),
	} {
		if st, err := os.Stat(dir); err == nil && st.IsDir() {
			out = append(out, filepath.Join(dir, "exe.xml"))
		}
	}
	return out
}

// Register adds (or replaces) our launch entry. The file is shared with other
// add-ons, so the first edit keeps a backup next to it.
func Register(path, exe, args string) error {
	doc, err := read(path)
	if err != nil {
		return err
	}
	out, err := addEntry(doc, exe, args)
	if err != nil {
		return fmt.Errorf("msfs: %s: %w", path, err)
	}
	return write(path, doc, out)
}

// Unregister removes our launch entry, leaving the rest of the file alone, or
// deletes the file if Register created it and nothing else was added since.
func Unregister(path string) error {
	doc, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("msfs: %w", err)
	}
	out := removeEntry(string(doc))
	if out == newDoc {
		return os.Remove(path)
	}
	return write(path, string(doc), out)
}

func Registered(path string) bool {
	doc, err := os.ReadFile(path)
	return err == nil && strings.Contains(string(doc), "<Name>"+addonName+"</Name>")
}

func read(path string) (string, error) {
	doc, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return newDoc, nil
	}
	if err != nil {
		return "", fmt.Errorf("msfs: %w", err)
	}
	return string(doc), nil
}

func write(path, before, after string) error {
	if before == after {
		return nil
	}
	backup := path + ".mhotas.bak"
	if _, err := os.Stat(path); err == nil {
		if _, err := os.Stat(backup); errors.Is(err, fs.ErrNotExist) {
			if err := os.WriteFile(backup, []byte(before), 0o644); err != nil {
				return fmt.Errorf("msfs: backing up exe.xml: %w", err)
			}
		}
	}
	// Replace via rename so a failed write (disk full) can't leave the
	// shared file truncated.
	tmp := path + ".mhotas.tmp"
	if err := os.WriteFile(tmp, []byte(after), 0o644); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("msfs: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("msfs: %w", err)
	}
	return nil
}

func addEntry(doc, exe, args string) (string, error) {
	doc = removeEntry(doc)
	end := strings.LastIndex(doc, docEnd)
	if end < 0 {
		return "", errors.New("no " + docEnd + " closing tag")
	}
	nl := "\n"
	if strings.Contains(doc, "\r\n") {
		nl = "\r\n"
	}
	entry := strings.Join([]string{
		"  <Launch.Addon>",
		"    <Disabled>False</Disabled>",
		"    <ManualLoad>False</ManualLoad>",
		"    <Name>" + addonName + "</Name>",
		"    <Path>" + escape(exe) + "</Path>",
		"    <CommandLine>" + escape(args) + "</CommandLine>",
		"  </Launch.Addon>",
	}, nl)
	head := strings.TrimRight(doc[:end], " \t\r\n")
	return head + nl + entry + nl + doc[end:], nil
}

// removeEntry drops every Launch.Addon block naming us, with the whitespace
// before it, so add-then-remove gives back the original layout. Comments are
// copied through untouched: a commented-out block must not be taken for a
// real one.
func removeEntry(doc string) string {
	const open, close = "<Launch.Addon>", "</Launch.Addon>"
	var b strings.Builder
	for {
		i := strings.Index(doc, open)
		if i < 0 {
			break
		}
		if c := strings.Index(doc[:i], "<!--"); c >= 0 {
			e := strings.Index(doc[c:], "-->")
			if e < 0 {
				break
			}
			end := c + e + len("-->")
			b.WriteString(doc[:end])
			doc = doc[end:]
			continue
		}
		j := strings.Index(doc[i:], close)
		if j < 0 {
			break
		}
		end := i + j + len(close)
		if strings.Contains(doc[i:end], "<Name>"+addonName+"</Name>") {
			b.WriteString(strings.TrimRight(doc[:i], " \t\r\n"))
		} else {
			b.WriteString(doc[:end])
		}
		doc = doc[end:]
	}
	b.WriteString(doc)
	return b.String()
}

// escape also writes non-ASCII as character references: exe.xml usually
// declares Windows-1252, so raw UTF-8 (an install path with "é") would be
// misread by the sim.
func escape(s string) string {
	var b bytes.Buffer
	xml.EscapeText(&b, []byte(s))
	var out strings.Builder
	for _, r := range b.String() {
		if r > 0x7e {
			fmt.Fprintf(&out, "&#%d;", r)
		} else {
			out.WriteRune(r)
		}
	}
	return out.String()
}
