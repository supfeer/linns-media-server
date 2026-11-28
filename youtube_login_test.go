package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestYouTubeLoginNavigation(t *testing.T) {
	for raw, allowed := range map[string]bool{
		"https://www.youtube.com/":               true,
		"https://consent.youtube.com/":           true,
		"https://accounts.google.com/v3/signin":  true,
		"https://consent.google.com/":            true,
		"https://myaccount.google.com/":          true,
		"https://WWW.YOUTUBE.COM:443/":           true,
		"http://youtube.com/":                    false,
		"https://youtube.com:8080/":              false,
		"https://notyoutube.com/":                false,
		"https://youtube.com.evil.test/":         false,
		"https://accounts.google.com.evil.test/": false,
		"https://evil.test@youtube.com/":         false,
		"file:///etc/passwd":                     false,
		"javascript:alert(1)":                    false,
		"":                                       false,
	} {
		if youTubeLoginURLAllowed(raw) != allowed {
			t.Errorf("navigation %q: want %v", raw, allowed)
		}
	}
}

func TestYouTubeNativeConnection(t *testing.T) {
	for _, scenario := range []string{"success", "invalid", "cancel", "timeout", "canceled-before-open"} {
		t.Run(scenario, func(t *testing.T) {
			bridge := testYouTubeBridge(t)
			if err := bridge.saveBrowserSession([]byte(testYouTubeSession)); err != nil {
				t.Fatal(err)
			}
			bridge.feeds["recommended"] = []youtubeVideo{{ID: "jNQXAC9IVRw", Title: "Saved video"}}
			if err := bridge.saveCatalog(); err != nil {
				t.Fatal(err)
			}
			file := filepath.Join(bridge.root, youtubeAccountFile)
			before, _ := os.ReadFile(file)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			if scenario == "canceled-before-open" {
				cancel()
			}
			called := false
			err := bridge.connectNativeYouTube(ctx, func(context.Context) ([]byte, error) {
				called = true
				switch scenario {
				case "invalid":
					return []byte(`[]`), nil
				case "cancel":
					return nil, context.Canceled
				case "timeout":
					cancel()
				}
				return []byte(strings.ReplaceAll(testYouTubeSession, "test-session", "native-session")), nil
			})
			if scenario == "success" {
				if err != nil || !strings.Contains(string(bridge.session), "native-session") || len(bridge.feeds) != 0 {
					t.Fatalf("native connection not applied: %v", err)
				}
				restarted, err := newYouTubeBridge(t.Context(), bridge.root)
				if err != nil || !restarted.hasSession() {
					t.Fatalf("session not restored: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatal("unsuccessful login accepted")
			}
			if scenario != "invalid" && !errors.Is(err, context.Canceled) {
				t.Fatalf("cancellation: %v", err)
			}
			if scenario == "canceled-before-open" && called {
				t.Fatal("canceled login opened a window")
			}
			after, _ := os.ReadFile(file)
			if string(after) != string(before) || len(bridge.feeds["recommended"]) != 1 {
				t.Fatal("unsuccessful login changed existing session/library")
			}
		})
	}
}
