//go:build darwin

package main

/*
#cgo LDFLAGS: -framework Cocoa
#include <stdbool.h>
void linn_set_dock_visible(bool visible);
*/
import "C"

func setDockVisible(visible bool) {
	C.linn_set_dock_visible(C.bool(visible))
}
