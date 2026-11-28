package main

import (
	"bytes"
	"image/png"
	"testing"
)

func TestAppIconHasTransparentCorners(t *testing.T) {
	img, err := png.Decode(bytes.NewReader(appIconPNG))
	if err != nil {
		t.Fatalf("decode embedded Icon.png: %v", err)
	}
	bounds := img.Bounds()
	if bounds.Dx() != 1024 || bounds.Dy() != 1024 {
		t.Fatalf("Icon.png dimensions = %dx%d, want 1024x1024", bounds.Dx(), bounds.Dy())
	}
	for _, pt := range [][2]int{{0, 0}, {1023, 0}, {0, 1023}, {1023, 1023}} {
		_, _, _, alpha := img.At(pt[0], pt[1]).RGBA()
		if alpha != 0 {
			t.Fatalf("corner pixel (%d,%d) alpha = %d, want 0 (transparent)", pt[0], pt[1], alpha)
		}
	}
	_, _, _, innerAlpha := img.At(100, 100).RGBA()
	if innerAlpha == 0 {
		t.Fatal("inner pixel (100,100) alpha = 0, want opaque icon body")
	}
}
