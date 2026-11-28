package main

import (
	"context"
	"net/url"
	"strings"
)

func youTubeLoginURLAllowed(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.User != nil || (u.Port() != "" && u.Port() != "443") {
		return false
	}
	host := strings.ToLower(u.Hostname())
	return host == "youtube.com" || strings.HasSuffix(host, ".youtube.com") ||
		host == "accounts.google.com" || host == "consent.google.com" || host == "myaccount.google.com"
}

func (bridge *youtubeBridge) connectNativeYouTube(ctx context.Context, open func(context.Context) ([]byte, error)) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	data, err := open(ctx)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return bridge.saveBrowserSession(data)
}
