//go:build !darwin

package main

import (
	"context"

	"fyne.io/fyne/v2"
)

const youTubeLoginWaitingKey = "linn.youtube.waiting_browser"

func (bridge *youtubeBridge) connectYouTube(ctx context.Context, _ fyne.Window) error {
	directory, err := installYouTubeExtension()
	if err != nil {
		return err
	}
	return bridge.connectBrowser(ctx, directory, fyne.CurrentApp().OpenURL)
}
