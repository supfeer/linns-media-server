//go:build darwin

package main

import (
	"errors"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"strings"
)

func autostartPath() string {
	return filepath.Join(os.Getenv("HOME"), "Library", "LaunchAgents", "dev.linns-media-server.plist")
}

func autostartEnabled() (bool, error) {
	_, err := os.Stat(autostartPath())
	if err == nil {
		return true, nil
	}
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return false, err
}

func appBundlePath(executable string) (string, bool) {
	cleaned := filepath.Clean(executable)
	macOSDir := filepath.Dir(cleaned)
	contentsDir := filepath.Dir(macOSDir)
	bundle := filepath.Dir(contentsDir)
	if filepath.Base(macOSDir) == "MacOS" &&
		filepath.Base(contentsDir) == "Contents" &&
		strings.HasSuffix(bundle, ".app") {
		return bundle, true
	}
	return "", false
}

func darwinAutostartPlist(executable string) string {
	if bundle, ok := appBundlePath(executable); ok {
		return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>Label</key><string>dev.linns-media-server</string>
<key>AssociatedBundleIdentifiers</key><string>dev.linns-media-server</string>
<key>ProgramArguments</key><array><string>/usr/bin/open</string><string>-g</string><string>-a</string><string>%s</string><string>--args</string><string>--background</string></array>
<key>RunAtLoad</key><true/>
</dict></plist>
`, html.EscapeString(bundle))
	}
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>Label</key><string>dev.linns-media-server</string>
<key>ProgramArguments</key><array><string>%s</string><string>--background</string></array>
<key>RunAtLoad</key><true/>
</dict></plist>
`, html.EscapeString(executable))
}

func setAutostart(enabled bool) error {
	path := autostartPath()
	if !enabled {
		err := os.Remove(path)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(darwinAutostartPlist(executable)), 0o644)
}
