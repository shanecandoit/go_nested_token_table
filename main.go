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
	screenWidth  = 1100
	screenHeight = 620
)

type Room struct {
	Name string
	Role string
	X    float64
	Y    float64
	W    float64
	H    float64
}

type ConnectionKind string

const (
	ConnectionSubordinate ConnectionKind = "subordinate"
	ConnectionOutput      ConnectionKind = "output"
)

type Connection struct {
	From int
	To   int
	Kind ConnectionKind
}

type Game struct {
	rooms       []Room
	connections []Connection
	tokens      []string
	tick        int
}

func NewGame() *Game {
	rooms := []Room{
		{
			Name: "Program",
			Role: "Root room",
			X:    210,
			Y:    250,
			W:    220,
			H:    140,
		},
		{
			Name: "Expr",
			Role: "Expression parser",
			X:    500,
			Y:    250,
			W:    220,
			H:    140,
		},
		{
			Name: "Term",
			Role: "Number / operator",
			X:    790,
			Y:    250,
			W:    220,
			H:    140,
		},
	}

	connections := []Connection{
		{From: 0, To: 1, Kind: ConnectionSubordinate},
		{From: 1, To: 2, Kind: ConnectionSubordinate},
	}

	tokens := []string{"12", "+", "7", "*", "3", "-", "5"}

	return &Game{
		rooms:       rooms,
		connections: connections,
		tokens:      tokens,
	}
}

func (g *Game) Update() error {
	g.tick++
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{R: 18, G: 22, B: 30, A: 255})

	drawConveyor(screen, g.tokens, g.tick)
	drawConveyorToProgram(screen, g.rooms[0], g.tick)

	for _, room := range g.rooms {
		drawRoom(screen, room)
	}

	for _, c := range g.connections {
		from := g.rooms[c.From]
		to := g.rooms[c.To]
		x1, y1 := subordinatePort(from)
		x2, y2 := inputPort(to)

		lineColor := color.RGBA{R: 123, G: 152, B: 201, A: 255}
		ebitenutil.DrawLine(screen, x1, y1, x2, y2, lineColor)
		drawTokenPulse(screen, x1, y1, x2, y2, g.tick, color.RGBA{R: 255, G: 199, B: 90, A: 255})
	}

	drawOutputLane(screen, g.rooms[0], g.tick)
	drawLegend(screen)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func drawConveyor(screen *ebiten.Image, tokens []string, tick int) {
	beltX := 70.0
	beltY := 85.0
	beltW := 960.0
	beltH := 56.0

	face := basicfont.Face7x13
	ebitenutil.DrawRect(screen, beltX, beltY, beltW, beltH, color.RGBA{R: 40, G: 49, B: 67, A: 255})
	ebitenutil.DrawRect(screen, beltX, beltY, beltW, 2, color.RGBA{R: 106, G: 130, B: 172, A: 255})
	ebitenutil.DrawRect(screen, beltX, beltY+beltH-2, beltW, 2, color.RGBA{R: 106, G: 130, B: 172, A: 255})
	text.Draw(screen, "Input Conveyor", face, int(beltX+10), int(beltY-10), color.RGBA{R: 180, G: 199, B: 227, A: 255})

	offset := math.Mod(float64(tick)*1.6, 78)
	for i, token := range tokens {
		tx := beltX + 15 + float64(i)*78 - offset
		if tx < beltX-64 {
			tx += float64(len(tokens)) * 78
		}
		if tx > beltX+beltW {
			continue
		}

		ebitenutil.DrawRect(screen, tx, beltY+12, 56, 30, color.RGBA{R: 69, G: 87, B: 116, A: 255})
		ebitenutil.DrawRect(screen, tx, beltY+12, 56, 1, color.RGBA{R: 150, G: 176, B: 220, A: 255})
		text.Draw(screen, token, face, int(tx+18), int(beltY+31), color.RGBA{R: 233, G: 238, B: 249, A: 255})
	}
}

func drawConveyorToProgram(screen *ebiten.Image, room Room, tick int) {
	x1 := 300.0
	y1 := 141.0
	x2, y2 := inputPort(room)
	ebitenutil.DrawLine(screen, x1, y1, x2, y2, color.RGBA{R: 116, G: 144, B: 186, A: 255})
	drawTokenPulse(screen, x1, y1, x2, y2, tick, color.RGBA{R: 255, G: 219, B: 126, A: 255})
}

func drawRoom(screen *ebiten.Image, room Room) {
	panelColor := color.RGBA{R: 38, G: 46, B: 62, A: 255}
	borderColor := color.RGBA{R: 118, G: 143, B: 189, A: 255}
	headerColor := color.RGBA{R: 58, G: 73, B: 101, A: 255}
	textColor := color.RGBA{R: 232, G: 237, B: 248, A: 255}
	mutedColor := color.RGBA{R: 167, G: 183, B: 207, A: 255}
	portColor := color.RGBA{R: 244, G: 190, B: 91, A: 255}

	ebitenutil.DrawRect(screen, room.X, room.Y, room.W, room.H, panelColor)
	ebitenutil.DrawRect(screen, room.X, room.Y, room.W, 32, headerColor)
	ebitenutil.DrawRect(screen, room.X, room.Y, room.W, 2, borderColor)
	ebitenutil.DrawRect(screen, room.X, room.Y+room.H-2, room.W, 2, borderColor)
	ebitenutil.DrawRect(screen, room.X, room.Y, 2, room.H, borderColor)
	ebitenutil.DrawRect(screen, room.X+room.W-2, room.Y, 2, room.H, borderColor)

	ix, iy := inputPort(room)
	ox, oy := outputPort(room)
	sx, sy := subordinatePort(room)
	ebitenutil.DrawRect(screen, ix-5, iy-5, 10, 10, portColor)
	ebitenutil.DrawRect(screen, ox-5, oy-5, 10, 10, portColor)
	ebitenutil.DrawRect(screen, sx-5, sy-5, 10, 10, portColor)

	face := basicfont.Face7x13
	text.Draw(screen, room.Name, face, int(room.X+10), int(room.Y+21), textColor)
	text.Draw(screen, room.Role, face, int(room.X+10), int(room.Y+52), mutedColor)
	text.Draw(screen, "input", face, int(ix-16), int(iy-10), mutedColor)
	text.Draw(screen, "out", face, int(ox-30), int(oy+4), mutedColor)
	text.Draw(screen, "subs", face, int(sx+10), int(sy+4), mutedColor)
}

func drawOutputLane(screen *ebiten.Image, program Room, tick int) {
	trayX := 50.0
	trayY := 262.0
	trayW := 120.0
	trayH := 116.0

	ebitenutil.DrawRect(screen, trayX, trayY, trayW, trayH, color.RGBA{R: 41, G: 53, B: 70, A: 255})
	ebitenutil.DrawRect(screen, trayX, trayY, trayW, 2, color.RGBA{R: 111, G: 140, B: 186, A: 255})

	face := basicfont.Face7x13
	text.Draw(screen, "Output", face, int(trayX+26), int(trayY+22), color.RGBA{R: 223, G: 232, B: 247, A: 255})
	text.Draw(screen, "result", face, int(trayX+29), int(trayY+42), color.RGBA{R: 164, G: 180, B: 206, A: 255})

	x1, y1 := outputPort(program)
	x2 := trayX + trayW
	y2 := trayY + trayH/2
	ebitenutil.DrawLine(screen, x1, y1, x2, y2, color.RGBA{R: 123, G: 152, B: 201, A: 255})
	drawTokenPulse(screen, x1, y1, x2, y2, tick, color.RGBA{R: 255, G: 216, B: 115, A: 255})
}

func drawLegend(screen *ebiten.Image) {
	face := basicfont.Face7x13
	text.Draw(screen, "Nested Token Table - Conveyor + Rooms", face, 22, 28, color.RGBA{R: 225, G: 232, B: 245, A: 255})
	text.Draw(screen, "Port layout: input on top, output on left, subordinates on right", face, 22, 48, color.RGBA{R: 165, G: 181, B: 206, A: 255})
	text.Draw(screen, "Program is the first room receiving conveyor tokens", face, 22, 68, color.RGBA{R: 165, G: 181, B: 206, A: 255})
	text.Draw(screen, "ESC to close window", face, 22, screenHeight-20, color.RGBA{R: 140, G: 155, B: 179, A: 255})
}

func inputPort(room Room) (float64, float64) {
	return room.X + room.W/2, room.Y
}

func outputPort(room Room) (float64, float64) {
	return room.X, room.Y + room.H/2
}

func subordinatePort(room Room) (float64, float64) {
	return room.X + room.W, room.Y + room.H/2
}

func drawTokenPulse(screen *ebiten.Image, x1, y1, x2, y2 float64, tick int, pulse color.RGBA) {
	period := 180.0
	t := math.Mod(float64(tick), period) / period

	for i := 0; i < 2; i++ {
		offset := float64(i) * 0.45
		t2 := math.Mod(t+offset, 1.0)
		px := x1 + (x2-x1)*t2
		py := y1 + (y2-y1)*t2
		ebitenutil.DrawRect(screen, px-3, py-3, 6, 6, pulse)
	}
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Nested Token Table")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)

	if err := ebiten.RunGame(NewGame()); err != nil {
		log.Fatal(fmt.Errorf("running game: %w", err))
	}
}
