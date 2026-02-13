package main

import (
	"fmt"
	"image/color"
	"log"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/text"
	"golang.org/x/image/font/basicfont"
)

const (
	screenWidth  = 960
	screenHeight = 540
)

type Room struct {
	Name     string
	Role     string
	X        float64
	Y        float64
	W        float64
	H        float64
	InLabel  string
	OutLabel string
}

type Connection struct {
	From int
	To   int
}

type Game struct {
	rooms       []Room
	connections []Connection
	tick        int
}

func NewGame() *Game {
	rooms := []Room{
		{
			Name:     "Source",
			Role:     "Token Stream",
			X:        70,
			Y:        200,
			W:        190,
			H:        120,
			InLabel:  "in: (root)",
			OutLabel: "out: [if 2 + 1 > 0 ...]",
		},
		{
			Name:     "IfRoom",
			Role:     "RuleTable: if/then/else",
			X:        360,
			Y:        150,
			W:        240,
			H:        220,
			InLabel:  "in: token-by-token",
			OutLabel: "out: branch result",
		},
		{
			Name:     "Sink",
			Role:     "Output Collector",
			X:        700,
			Y:        200,
			W:        190,
			H:        120,
			InLabel:  "in: parsed output",
			OutLabel: "out: done",
		},
	}

	connections := []Connection{
		{From: 0, To: 1},
		{From: 1, To: 2},
	}

	return &Game{
		rooms:       rooms,
		connections: connections,
	}
}

func (g *Game) Update() error {
	g.tick++
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{R: 18, G: 22, B: 30, A: 255})

	for _, c := range g.connections {
		fromRoom := g.rooms[c.From]
		toRoom := g.rooms[c.To]

		x1 := fromRoom.X + fromRoom.W
		y1 := fromRoom.Y + fromRoom.H/2
		x2 := toRoom.X
		y2 := toRoom.Y + toRoom.H/2

		ebitenutil.DrawLine(screen, x1, y1, x2, y2, color.RGBA{R: 110, G: 130, B: 160, A: 255})
		drawTokenPulse(screen, x1, y1, x2, y2, g.tick)
	}

	for _, room := range g.rooms {
		drawRoom(screen, room)
	}

	face := basicfont.Face7x13
	text.Draw(screen, "Nested Token Table - Sample Rooms", face, 20, 28, color.RGBA{R: 220, G: 230, B: 245, A: 255})
	text.Draw(screen, "Tokens pulse along connections to represent flow.", face, 20, 48, color.RGBA{R: 160, G: 176, B: 200, A: 255})
	text.Draw(screen, "ESC to close window", face, 20, screenHeight-18, color.RGBA{R: 130, G: 145, B: 168, A: 255})
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func drawRoom(screen *ebiten.Image, r Room) {
	panelColor := color.RGBA{R: 38, G: 46, B: 62, A: 255}
	borderColor := color.RGBA{R: 115, G: 140, B: 190, A: 255}
	textColor := color.RGBA{R: 230, G: 236, B: 246, A: 255}
	mutedText := color.RGBA{R: 169, G: 184, B: 206, A: 255}

	ebitenutil.DrawRect(screen, r.X, r.Y, r.W, r.H, panelColor)

	ebitenutil.DrawRect(screen, r.X, r.Y, r.W, 2, borderColor)
	ebitenutil.DrawRect(screen, r.X, r.Y+r.H-2, r.W, 2, borderColor)
	ebitenutil.DrawRect(screen, r.X, r.Y, 2, r.H, borderColor)
	ebitenutil.DrawRect(screen, r.X+r.W-2, r.Y, 2, r.H, borderColor)

	face := basicfont.Face7x13
	text.Draw(screen, r.Name, face, int(r.X+12), int(r.Y+24), textColor)
	text.Draw(screen, r.Role, face, int(r.X+12), int(r.Y+44), mutedText)
	text.Draw(screen, r.InLabel, face, int(r.X+12), int(r.Y+r.H-32), mutedText)
	text.Draw(screen, r.OutLabel, face, int(r.X+12), int(r.Y+r.H-14), mutedText)
}

func drawTokenPulse(screen *ebiten.Image, x1, y1, x2, y2 float64, tick int) {
	period := 180.0
	t := math.Mod(float64(tick), period) / period
	x := x1 + (x2-x1)*t
	y := y1 + (y2-y1)*t

	for i := 0; i < 2; i++ {
		offset := float64(i) * 0.5
		t2 := math.Mod(t+offset, 1.0)
		x2 := x1 + (x2-x1)*t2
		y2 := y1 + (y2-y1)*t2
		ebitenutil.DrawRect(screen, x2-3, y2-3, 6, 6, color.RGBA{R: 255, G: 202, B: 92, A: 255})
	}

	ebitenutil.DrawRect(screen, x-2, y-2, 4, 4, color.RGBA{R: 255, G: 239, B: 170, A: 255})
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Nested Token Table")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)

	game := NewGame()
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(fmt.Errorf("running game: %w", err))
	}
}
