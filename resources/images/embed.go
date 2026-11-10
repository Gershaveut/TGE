package images

import (
	_ "embed"
)

var (
	//go:embed ship.png
	Ship_png []byte
	//go:embed asteroid.png
	Asteroid_png []byte
)
