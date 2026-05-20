package assets

import "embed"

//go:embed cards/faces/*.png cards/backs/*.png icons/*.png fonts/*.ttc fonts/*.ttf
var FS embed.FS
