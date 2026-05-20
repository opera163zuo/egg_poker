package assets

import "testing"

func TestEmbeddedAssetsAvailable(t *testing.T) {
	paths := []string{
		"cards/faces/0.png",
		"cards/faces/53.png",
		"cards/backs/back.png",
		"icons/app_icon_16.png",
		"icons/app_icon_32.png",
		"icons/app_icon_48.png",
		"icons/app_icon_256.png",
		"icons/spade.png",
		"icons/heart.png",
		"icons/diamond.png",
		"icons/club.png",
		"fonts/wqy-microhei.ttc",
		"fonts/wqy-microhei.ttf",
	}
	for _, path := range paths {
		data, err := FS.ReadFile(path)
		if err != nil {
			t.Fatalf("embedded asset %s is not readable: %v", path, err)
		}
		if len(data) == 0 {
			t.Fatalf("embedded asset %s is empty", path)
		}
	}
}
