package main

import (
	"bytes"
	"fmt"
	"image/png"
	"log"
	"runtime"
	"time"

	"github.com/egoist/mygo"
)

func checkNativeWindow(window *mygo.Window) error {
	if err := checkWindowFrame(window, "startup", 701, 0); err != nil {
		return err
	}
	window.SetContentSize(500, 720)
	return checkWindowFrame(window, "resize", 480, 540)
}

func checkWindowFrame(window *mygo.Window, step string, minWidth, maxWidth int) error {
	timeout := time.NewTimer(20 * time.Second)
	defer timeout.Stop()
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	var lastErr error
	for {
		width, height := window.ContentSize()
		switch {
		case window.NativeHandle() == 0 || !window.IsVisible():
			lastErr = fmt.Errorf("native window is not visible")
		case width < minWidth || (maxWidth > 0 && width > maxWidth) || height < 400:
			lastErr = fmt.Errorf("unexpected content size %d × %d DIP", width, height)
		default:
			lastErr = checkWindowImage(window, width, height)
			if lastErr == nil {
				log.Printf("Gallery %s/%s %s OK (%d × %d DIP)", runtime.GOOS, runtime.GOARCH, step, width, height)
				return nil
			}
		}
		select {
		case <-timeout.C:
			return fmt.Errorf("Gallery %s: %w", step, lastErr)
		case <-ticker.C:
		}
	}
}

func checkWindowImage(window *mygo.Window, width, height int) error {
	data, err := window.CapturePage()
	if err != nil {
		return err
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return err
	}
	bounds := img.Bounds()
	// Raster pixels may be larger than the native window's DIPs on HiDPI.
	// Compare the aspect ratio with room for pixel rounding.
	left, right := bounds.Dx()*height, bounds.Dy()*width
	if delta := left - right; delta < -right/50 || delta > right/50 {
		return fmt.Errorf("frame %v does not match content size %d × %d DIP", bounds.Size(), width, height)
	}
	background := img.At(bounds.Min.X, bounds.Min.Y)
	for y := bounds.Min.Y; y < bounds.Max.Y; y += 12 {
		for x := bounds.Min.X; x < bounds.Max.X; x += 12 {
			if img.At(x, y) != background {
				return nil
			}
		}
	}
	return fmt.Errorf("captured frame is blank")
}
