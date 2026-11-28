package main

import (
	"context"
	"testing"
	"time"
)

func TestYouTubeAutoRefresh(t *testing.T) {
	for _, connected := range []bool{true, false} {
		t.Run(map[bool]string{true: "startup", false: "connect later"}[connected], func(t *testing.T) {
			bridge := testYouTubeBridge(t)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			bridge.ctx = ctx
			if connected {
				bridge.session = []byte("session")
			}
			calls := make(chan struct{}, 10)
			done := make(chan struct{})
			go func() {
				bridge.autoRefresh(20*time.Millisecond, func() { calls <- struct{}{} })
				close(done)
			}()
			if !connected {
				select {
				case <-calls:
					t.Fatal("refreshed without a session")
				case <-time.After(550 * time.Millisecond):
				}
				bridge.mu.Lock()
				bridge.session = []byte("session")
				bridge.mu.Unlock()
			}
			for range 3 {
				select {
				case <-calls:
				case <-time.After(2 * time.Second):
					t.Fatal("periodic refresh did not run")
				}
			}
			cancel()
			select {
			case <-done:
			case <-time.After(time.Second):
				t.Fatal("refresh scheduler did not stop")
			}
		})
	}
}

func TestYouTubeAutoRefreshCanceledBeforeStartup(t *testing.T) {
	bridge := testYouTubeBridge(t)
	ctx, cancel := context.WithCancel(t.Context())
	bridge.ctx = ctx
	bridge.session = []byte("session")
	cancel()
	bridge.autoRefresh(time.Minute, func() { t.Error("refreshed after shutdown") })
}
