package main

import (
	"bytes"
	"image"
	_ "image/png"
	"log"
	"math"

	resources "TGE/resources/images"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	screenWidth  = 640
	screenHeight = 480
	rotateSpeed  = 3
)

var (
	shipImage *ebiten.Image
)

func init() {
	img, _, err := image.Decode(bytes.NewReader(resources.Ship_png))
	if err != nil {
		log.Fatal(err)
	}
	shipImage = ebiten.NewImageFromImage(img)
}

type Game struct {
	x16  float64
	y16  float64
	vx16 float64
	vy16 float64
	a16  float64
}

func (g *Game) Update() error {
	if ebiten.IsKeyPressed(ebiten.KeyA) {
		g.a16 -= rotateSpeed
	}
	if ebiten.IsKeyPressed(ebiten.KeyD) {
		g.a16 += rotateSpeed
	}

	if ebiten.IsKeyPressed(ebiten.KeyW) {
		g.vx16 = math.Cos(g.a16)
		g.vy16 = math.Sin(g.a16)
	}

	g.x16 += g.vx16
	g.y16 += g.vy16

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(g.x16, g.y16)
	op.GeoM.Rotate(g.a16 * math.Pi / 180)
	screen.DrawImage(shipImage, op)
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
