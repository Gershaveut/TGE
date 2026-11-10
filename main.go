package main

import (
	"bytes"
	"fmt"
	"image"
	_ "image/png"
	"log"
	"math"
	"math/rand"

	resources "TGE/resources/images"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

const (
	screenWidth  = 640
	screenHeight = 480
	speed        = 10
	rotateSpeed  = 3 * math.Pi / 180
)

var (
	shipImage     *ebiten.Image
	asteroidImage *ebiten.Image
)

func init() {
	img, _, err := image.Decode(bytes.NewReader(resources.Ship_png))
	if err != nil {
		log.Fatal(err)
	}
	shipImage = ebiten.NewImageFromImage(img)
	img, _, err = image.Decode(bytes.NewReader(resources.Asteroid_png))
	if err != nil {
		log.Fatal(err)
	}
	asteroidImage = ebiten.NewImageFromImage(img)
}

type Game struct {
	x          float64
	y          float64
	vx         float64
	vy         float64
	a          float64
	asteroids  []*Asteroid
	spawnTimer float64
}

type Asteroid struct {
	x  float64
	y  float64
	vx float64
	vy float64
}

func (g *Game) Update() error {
	dt := 1 / float64(ebiten.TPS())

	g.spawnTimer -= dt
	if g.spawnTimer <= 0 {
		g.spawnTimer = 1

		x := screenWidth / 2.0
		y := screenHeight / 2.0
		vx := rand.Float64()*2 - 1
		vy := rand.Float64()*2 - 1

		g.asteroids = append(g.asteroids, &Asteroid{
			x:  x,
			y:  y,
			vx: vx,
			vy: vy,
		})
	}

	for _, a := range g.asteroids {
		a.x += a.vx
		a.y += a.vy

		if a.x > screenWidth || screenWidth < a.x && a.y > screenHeight || screenHeight < a.y {
			if a.x > screenWidth {
				a.x -= screenWidth
			} else if a.x < 0 {
				a.x += screenWidth
			}
			if a.y > screenHeight {
				a.y -= screenHeight
			} else if a.y < 0 {
				a.y += screenHeight
			}
		}
	}

	if ebiten.IsKeyPressed(ebiten.KeyA) {
		g.a -= rotateSpeed
	}
	if ebiten.IsKeyPressed(ebiten.KeyD) {
		g.a += rotateSpeed
	}

	if ebiten.IsKeyPressed(ebiten.KeyW) {
		g.vx += math.Sin(g.a) / 1000 * speed
		g.vy += -math.Cos(g.a) / 1000 * speed
	}

	g.x += g.vx
	g.y += g.vy

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	ebitenutil.DebugPrint(screen, fmt.Sprintf(`
		x  %d
		y  %d
		vx %d
		vy %d
		a  %d
		asteroids %d
	`, g.x, g.y, g.vx, g.vy, g.a, len(g.asteroids)))

	op := &ebiten.DrawImageOptions{}
	w, h := shipImage.Bounds().Dx(), shipImage.Bounds().Dy()
	op.GeoM.Translate(-float64(w)/2.0, -float64(h)/2.0)
	op.GeoM.Rotate(g.a)
	op.GeoM.Translate(g.x, g.y)
	screen.DrawImage(shipImage, op)

	for _, a := range g.asteroids {
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(a.x, a.y)
		screen.DrawImage(asteroidImage, op)
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("TGE")
	if err := ebiten.RunGame(&Game{}); err != nil {
		log.Fatal(err)
	}
}
