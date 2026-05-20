package gui

import (
	"sync"
	"testing"
)

func TestWindowIconsLoad(t *testing.T) {
	windowIconOnce = sync.Once{}
	windowIcons = nil
	windowIconErr = nil

	icons, err := LoadWindowIcons()
	if err != nil {
		t.Fatalf("LoadWindowIcons() failed: %v", err)
	}
	if len(icons) != 6 {
		t.Fatalf("expected 6 window icons, got %d", len(icons))
	}
	for _, img := range icons {
		bounds := img.Bounds()
		if bounds.Dx() <= 0 || bounds.Dy() <= 0 {
			t.Fatalf("expected positive icon bounds, got %v", bounds)
		}
	}
}
