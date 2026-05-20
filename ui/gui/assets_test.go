package gui

import "testing"

func TestEmbeddedCardImagesLoad(t *testing.T) {
	FreeImages()
	if err := EnsureImagesLoaded(); err != nil {
		t.Fatalf("EnsureImagesLoaded() failed: %v", err)
	}
	if !IsImageLoaded() {
		t.Fatal("expected card images to be marked loaded")
	}
	if CardFaceImage(0, 14) == nil {
		t.Fatal("expected embedded card face image")
	}
	if CardBackImage(0) == nil {
		t.Fatal("expected embedded card back image")
	}
}

func TestEmbeddedSuitIconsLoad(t *testing.T) {
	suitIconsLoaded = false
	suitIcons = nil
	if err := EnsureSuitIconsLoaded(); err != nil {
		t.Fatalf("EnsureSuitIconsLoaded() failed: %v", err)
	}
	for _, symbol := range []string{"♠", "♥", "♦", "♣"} {
		if SuitIcon(symbol) == nil {
			t.Fatalf("expected embedded suit icon for %s", symbol)
		}
	}
	w, h := SuitIconSize()
	if w <= 0 || h <= 0 {
		t.Fatalf("expected positive suit icon size, got %dx%d", w, h)
	}
}

func TestEmbeddedFontLoads(t *testing.T) {
	if err := EnsureFontLoaded(); err != nil {
		t.Fatalf("EnsureFontLoaded() failed: %v", err)
	}
	if f := loadFontAssetAtSize(bundledFontTTF, float64(RefFontSize), 72); f == nil {
		t.Fatal("expected embedded TTF font to parse")
	}
}
