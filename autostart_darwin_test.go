//go:build darwin

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestAppBundlePathAndPlist(t *testing.T) {
	execInBundle := "/Users/supfeer/Applications/Linn's media server.app/Contents/MacOS/linnsmediaserver"
	bundle, ok := appBundlePath(execInBundle)
	if !ok || bundle != "/Users/supfeer/Applications/Linn's media server.app" {
		t.Fatalf("appBundlePath(%q) = (%q, %v)", execInBundle, bundle, ok)
	}

	plist := darwinAutostartPlist(execInBundle)
	for _, want := range []string{
		"<key>AssociatedBundleIdentifiers</key><string>dev.linns-media-server</string>",
		"<string>/usr/bin/open</string>",
		"<string>-g</string>",
		"<string>-a</string>",
		"<string>/Users/supfeer/Applications/Linn&#39;s media server.app</string>",
		"<string>--args</string>",
		"<string>--background</string>",
	} {
		if !strings.Contains(plist, want) {
			t.Fatalf("bundle plist missing %q:\n%s", want, plist)
		}
	}
	lintPlist(t, plist)
}

func TestDarwinAutostartPlistFallbackOutsideBundle(t *testing.T) {
	execRaw := "/tmp/linnsmediaserver"
	if bundle, ok := appBundlePath(execRaw); ok {
		t.Fatalf("expected non-bundle binary to return false, got %q", bundle)
	}

	plist := darwinAutostartPlist(execRaw)
	if strings.Contains(plist, "/usr/bin/open") {
		t.Fatalf("non-bundle plist should not use /usr/bin/open:\n%s", plist)
	}
	if !strings.Contains(plist, "<string>/tmp/linnsmediaserver</string><string>--background</string>") {
		t.Fatalf("non-bundle plist missing direct binary args:\n%s", plist)
	}
	lintPlist(t, plist)
}

func lintPlist(t *testing.T, content string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.plist")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	output, err := exec.CommandContext(t.Context(), "plutil", "-lint", path).CombinedOutput()
	if err != nil {
		t.Fatalf("plutil -lint failed: %v\n%s", err, output)
	}
}
