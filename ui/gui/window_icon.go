package gui

import (
	"bytes"
	"fmt"
	"image"
	_ "image/png"
	"path"
	"sync"
)

var (
	windowIconOnce sync.Once
	windowIcons    []image.Image
	windowIconErr  error
)

func LoadWindowIcons() ([]image.Image, error) {
	windowIconOnce.Do(func() {
		files := []string{
			"app_icon_16.png",
			"app_icon_32.png",
			"app_icon_48.png",
			"app_icon_64.png",
			"app_icon_128.png",
			"app_icon_256.png",
		}
		windowIcons = make([]image.Image, 0, len(files))
		for _, fileName := range files {
			data, err := readAsset(path.Join("icons", fileName))
			if err != nil {
				windowIconErr = fmt.Errorf("read window icon %s: %w", fileName, err)
				return
			}
			img, _, err := image.Decode(bytes.NewReader(data))
			if err != nil {
				windowIconErr = fmt.Errorf("decode window icon %s: %w", fileName, err)
				return
			}
			windowIcons = append(windowIcons, img)
		}
	})

	if windowIconErr != nil {
		return nil, windowIconErr
	}
	out := make([]image.Image, len(windowIcons))
	copy(out, windowIcons)
	return out, nil
}
