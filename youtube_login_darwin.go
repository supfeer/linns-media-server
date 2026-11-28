//go:build darwin

package main

/*
#cgo LDFLAGS: -framework Cocoa -framework WebKit
#cgo CFLAGS: -fblocks
#include <stdint.h>
#include <stdlib.h>
void linn_youtube_open(uintptr_t handle, uintptr_t window, const char *labels);
void linn_youtube_close(uintptr_t handle);
*/
import "C"

import (
	"context"
	"encoding/json"
	"errors"
	"runtime/cgo"
	"unsafe"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver"
)

const youTubeLoginWaitingKey = "linn.youtube.waiting_native"

type youTubeLoginResult struct {
	data []byte
	err  error
}

func (bridge *youtubeBridge) connectYouTube(ctx context.Context, window fyne.Window) error {
	return bridge.connectNativeYouTube(ctx, func(ctx context.Context) ([]byte, error) {
		return openNativeYouTubeLogin(ctx, window)
	})
}

func openNativeYouTubeLogin(ctx context.Context, window fyne.Window) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	native, ok := window.(driver.NativeWindow)
	if !ok {
		return nil, errors.New("linn.youtube.account_error")
	}
	labels := map[string]string{}
	for _, key := range []string{"title", "hint", "connect", "reload", "signin", "load_error", "blocked", "reading", "edit", "undo", "redo", "cut", "copy", "paste", "select_all"} {
		labels[key] = tr("linn.youtube.native_" + key)
	}
	labels["cancel"] = tr("linn.youtube.native_back")
	encoded, err := json.Marshal(labels)
	if err != nil {
		return nil, err
	}
	cLabels := C.CString(string(encoded))
	defer C.free(unsafe.Pointer(cLabels))
	result := make(chan youTubeLoginResult, 1)
	handle := cgo.NewHandle(result)
	defer handle.Delete()
	var openErr error
	fyne.DoAndWait(func() {
		if openErr = ctx.Err(); openErr != nil {
			return
		}
		native.RunNative(func(raw any) {
			mac, ok := raw.(driver.MacWindowContext)
			if !ok || mac.NSWindow == 0 {
				openErr = errors.New("linn.youtube.account_error")
				return
			}
			C.linn_youtube_open(C.uintptr_t(handle), C.uintptr_t(mac.NSWindow), cLabels)
		})
	})
	if openErr != nil {
		return nil, openErr
	}
	select {
	case answer := <-result:
		return answer.data, answer.err
	case <-ctx.Done():
		C.linn_youtube_close(C.uintptr_t(handle))
		// Keep the handle alive until AppKit has removed the browser and acknowledged cancellation.
		<-result
		return nil, ctx.Err()
	}
}

//export linnYouTubeLoginFinished
func linnYouTubeLoginFinished(handle C.uintptr_t, data *C.char, outcome C.int) {
	answer := youTubeLoginResult{}
	switch outcome {
	case 0:
		answer.data = []byte(C.GoString(data))
	case 1:
		answer.err = context.Canceled
	default:
		answer.err = errors.New("linn.youtube.account_error")
	}
	cgo.Handle(handle).Value().(chan youTubeLoginResult) <- answer
}

//export linnYouTubeNavigationAllowed
func linnYouTubeNavigationAllowed(raw *C.char) C.int {
	if youTubeLoginURLAllowed(C.GoString(raw)) {
		return 1
	}
	return 0
}
