package main

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/text"
	"golang.org/x/image/font/basicfont"
)

func (g *Game) Draw(screen *ebiten.Image) {
	if g.worldCanvas == nil {
		g.worldCanvas = ebiten.NewImage(worldWidth, worldHeight)
	}
	g.worldCanvas.Fill(color.RGBA{R: 18, G: 22, B: 30, A: 255})

	conveyorStart := g.conveyorStartIndex()
	drawConveyor(g.worldCanvas, g.tokens, g.tokenCursor, conveyorStart)
	drawConveyorToProgram(g.worldCanvas, g.rooms[0])

	if g.dragRoomIdx >= 0 {
		drawDragAllowedArea(g.worldCanvas, g.roomBoundsFor(g.dragRoomIdx))
	}

	for _, c := range g.connections {
		from := g.rooms[c.From]
		to := g.rooms[c.To]
		x1, y1 := subordinatePort(from)
		x2, y2 := inputPort(to)
		lineColor := color.RGBA{R: 123, G: 152, B: 201, A: 255}
		if g.stepPhase == stepPhaseTransfer && c.From == g.stepRoomIdx && c.To == g.stepNextIdx {
			lineColor = color.RGBA{R: 149, G: 236, B: 169, A: 255}
		}
		ebitenutil.DrawLine(g.worldCanvas, x1, y1, x2, y2, lineColor)
	}

	drawOutputLane(g.worldCanvas, g.rooms[0])

	for i, room := range g.rooms {
		drawRoom(g.worldCanvas, room, i == g.dragRoomIdx, i == g.stepRoomIdx)
		drawRuleTable(g.worldCanvas, g, i, room)
	}

	drawStepElectron(g.worldCanvas, g)
	drawStepToken(g.worldCanvas, g)

	screen.Fill(color.RGBA{R: 12, G: 16, B: 22, A: 255})
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(-g.cameraX, -g.cameraY)
	screen.DrawImage(g.worldCanvas, op)

	drawLegend(screen, g.statusLine, g.scenePath)
	drawStepPanel(screen, g)
	drawTokenLogPanel(screen, g)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func drawConveyor(screen *ebiten.Image, tokens []string, cursor int, startIdx int) {
	beltX, beltY, beltW, beltH := conveyorRect()

	face := basicfont.Face7x13
	ebitenutil.DrawRect(screen, beltX, beltY, beltW, beltH, color.RGBA{R: 40, G: 49, B: 67, A: 255})
	ebitenutil.DrawRect(screen, beltX, beltY, beltW, 2, color.RGBA{R: 106, G: 130, B: 172, A: 255})
	ebitenutil.DrawRect(screen, beltX, beltY+beltH-2, beltW, 2, color.RGBA{R: 106, G: 130, B: 172, A: 255})
	text.Draw(screen, "Input Conveyor", face, int(beltX+10), int(beltY-10), color.RGBA{R: 180, G: 199, B: 227, A: 255})
	remaining := len(tokens) - cursor
	if remaining < 0 {
		remaining = 0
	}
	text.Draw(screen, "remaining: "+itoa(remaining), face, int(beltX+12), int(beltY+34), color.RGBA{R: 160, G: 182, B: 215, A: 255})

	frontX, _ := conveyorOutlet()
	frontY := beltY + beltH/2
	previewCount := 5
	if startIdx < 0 {
		startIdx = 0
	}
	for i := 0; i < previewCount; i++ {
		idx := startIdx + i
		if idx < 0 || idx >= len(tokens) {
			break
		}
		token := tokens[idx]
		x := frontX + float64(i)*64
		if x > beltX+beltW-10 {
			break
		}
		drawConveyorTokenTile(screen, token, x, frontY, i)
	}
}

func conveyorRect() (float64, float64, float64, float64) {
	return 70.0, 85.0, 960.0, 56.0
}

func conveyorOutlet() (float64, float64) {
	beltX, beltY, _, beltH := conveyorRect()
	return beltX + 18, beltY + beltH/2
}

func drawConveyorTokenTile(screen *ebiten.Image, token string, cx, cy float64, queuePos int) {
	w := 34.0 + float64(len(token))*6
	h := 20.0
	x := cx - w/2
	y := cy - h/2

	fill := color.RGBA{R: 238, G: 200, B: 118, A: 255}
	top := color.RGBA{R: 255, G: 232, B: 170, A: 255}
	textColor := color.RGBA{R: 48, G: 41, B: 28, A: 255}
	if queuePos > 0 {
		fill = color.RGBA{R: 185, G: 155, B: 98, A: 220}
		top = color.RGBA{R: 208, G: 182, B: 132, A: 220}
		textColor = color.RGBA{R: 38, G: 33, B: 24, A: 230}
	}

	ebitenutil.DrawRect(screen, x, y, w, h, fill)
	ebitenutil.DrawRect(screen, x, y, w, 1.2, top)
	face := basicfont.Face7x13
	text.Draw(screen, token, face, int(x+8), int(y+14), textColor)
}

func drawConveyorToProgram(screen *ebiten.Image, room Room) {
	x1, y1 := conveyorOutlet()
	x2, y2 := inputPort(room)
	ebitenutil.DrawLine(screen, x1, y1, x2, y2, color.RGBA{R: 116, G: 144, B: 186, A: 255})
}

func drawDragAllowedArea(screen *ebiten.Image, b Bounds) {
	w := b.MaxX - b.MinX
	h := b.MaxY - b.MinY
	if w <= 0 || h <= 0 {
		return
	}
	ebitenutil.DrawRect(screen, b.MinX, b.MinY, w, h, color.RGBA{R: 92, G: 208, B: 126, A: 35})
	ebitenutil.DrawRect(screen, b.MinX, b.MinY, w, 1.5, color.RGBA{R: 120, G: 225, B: 145, A: 110})
	ebitenutil.DrawRect(screen, b.MinX, b.MinY, 1.5, h, color.RGBA{R: 120, G: 225, B: 145, A: 110})
}

func drawRoom(screen *ebiten.Image, room Room, dragging bool, active bool) {
	panelColor := color.RGBA{R: 38, G: 46, B: 62, A: 255}
	borderColor := color.RGBA{R: 118, G: 143, B: 189, A: 255}
	headerColor := color.RGBA{R: 58, G: 73, B: 101, A: 255}
	textColor := color.RGBA{R: 232, G: 237, B: 248, A: 255}
	mutedColor := color.RGBA{R: 167, G: 183, B: 207, A: 255}
	portColor := color.RGBA{R: 244, G: 190, B: 91, A: 255}
	if dragging {
		borderColor = color.RGBA{R: 137, G: 226, B: 160, A: 255}
		headerColor = color.RGBA{R: 66, G: 92, B: 86, A: 255}
	}
	if active {
		borderColor = color.RGBA{R: 130, G: 219, B: 244, A: 255}
		headerColor = color.RGBA{R: 72, G: 98, B: 121, A: 255}
	}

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
	text.Draw(screen, "kind: "+room.Kind, face, int(room.X+10), int(room.Y+72), mutedColor)
	text.Draw(screen, "rules: "+itoa(len(room.Rules)), face, int(room.X+10), int(room.Y+90), mutedColor)
	text.Draw(screen, "input", face, int(ix-16), int(iy-10), mutedColor)
	text.Draw(screen, "out", face, int(ox-30), int(oy+4), mutedColor)
	text.Draw(screen, "subs", face, int(sx+10), int(sy+4), mutedColor)
}

func drawOutputLane(screen *ebiten.Image, program Room) {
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
}

func drawLegend(screen *ebiten.Image, status string, scenePath string) {
	face := basicfont.Face7x13
	text.Draw(screen, "Nested Token Table - Conveyor + Rooms", face, 22, 28, color.RGBA{R: 225, G: 232, B: 245, A: 255})
	text.Draw(screen, "Subordinates stay to the right and below ancestor rooms", face, 22, 48, color.RGBA{R: 165, G: 181, B: 206, A: 255})
	text.Draw(screen, "Drag rooms with mouse; green area shows allowed drag region", face, 22, 68, color.RGBA{R: 165, G: 181, B: 206, A: 255})
	text.Draw(screen, "Space: step | R: reset | S: save | L: load ("+scenePath+")", face, 22, 88, color.RGBA{R: 165, G: 181, B: 206, A: 255})
	text.Draw(screen, status, face, 22, 108, color.RGBA{R: 141, G: 214, B: 165, A: 255})
	text.Draw(screen, "ESC to close window", face, 22, screenHeight-20, color.RGBA{R: 140, G: 155, B: 179, A: 255})
}

func drawStepPanel(screen *ebiten.Image, g *Game) {
	panelX := 880.0
	panelY := 20.0
	panelW := 205.0
	panelH := 130.0

	ebitenutil.DrawRect(screen, panelX, panelY, panelW, panelH, color.RGBA{R: 30, G: 39, B: 53, A: 235})
	ebitenutil.DrawRect(screen, panelX, panelY, panelW, 2, color.RGBA{R: 102, G: 130, B: 168, A: 255})

	face := basicfont.Face7x13
	phase := "1"
	if g.stepPhase == stepPhaseAct {
		phase = "2"
	} else if g.stepPhase == stepPhaseTransfer {
		phase = "3"
	}
	currentToken := "(none)"
	if g.tokenCursor < len(g.tokens) {
		currentToken = g.tokens[g.tokenCursor]
	}

	text.Draw(screen, "Stepper", face, int(panelX+10), int(panelY+20), color.RGBA{R: 223, G: 232, B: 246, A: 255})
	text.Draw(screen, "Phase: "+phase+"/3", face, int(panelX+10), int(panelY+42), color.RGBA{R: 173, G: 191, B: 217, A: 255})
	text.Draw(screen, "Token: "+currentToken, face, int(panelX+10), int(panelY+62), color.RGBA{R: 173, G: 191, B: 217, A: 255})
	text.Draw(screen, "Cursor: "+itoa(g.tokenCursor), face, int(panelX+10), int(panelY+82), color.RGBA{R: 173, G: 191, B: 217, A: 255})
	text.Draw(screen, "Room: "+g.roomName(g.stepRoomIdx), face, int(panelX+10), int(panelY+102), color.RGBA{R: 173, G: 191, B: 217, A: 255})

	if g.stepNextIdx >= 0 {
		text.Draw(screen, "Next: "+g.roomName(g.stepNextIdx), face, int(panelX+10), int(panelY+122), color.RGBA{R: 173, G: 212, B: 178, A: 255})
	}
}

func drawTokenLogPanel(screen *ebiten.Image, g *Game) {
	panelX := g.logPanelX
	panelY := g.logPanelY
	panelW := logPanelW
	panelH := logPanelH

	ebitenutil.DrawRect(screen, panelX, panelY, panelW, panelH, color.RGBA{R: 26, G: 34, B: 47, A: 236})
	ebitenutil.DrawRect(screen, panelX, panelY, panelW, 2, color.RGBA{R: 100, G: 129, B: 166, A: 255})

	face := basicfont.Face7x13
	text.Draw(screen, "Token Trace Log", face, int(panelX+10), int(panelY+18), color.RGBA{R: 223, G: 232, B: 246, A: 255})
	text.Draw(screen, "Latest token locations and transitions", face, int(panelX+10), int(panelY+34), color.RGBA{R: 156, G: 176, B: 205, A: 255})

	start := 0
	maxLines := 10
	if len(g.tokenLogs) > maxLines {
		start = len(g.tokenLogs) - maxLines
	}

	lineY := panelY + 52
	for i := start; i < len(g.tokenLogs); i++ {
		entry := truncate(g.tokenLogs[i], 78)
		text.Draw(screen, entry, face, int(panelX+10), int(lineY), color.RGBA{R: 183, G: 198, B: 221, A: 255})
		lineY += 15
		if lineY > panelY+panelH-8 {
			break
		}
	}
}

func drawStepToken(screen *ebiten.Image, g *Game) {
	if !g.tokenInFlight() {
		return
	}
	token := g.currentStepToken()
	if token == "" || g.tokenCursor >= len(g.tokens) || g.stepRoomIdx < 0 || g.stepRoomIdx >= len(g.rooms) {
		return
	}

	room := g.rooms[g.stepRoomIdx]
	x := room.X + room.W/2
	y := room.Y + room.H/2

	if g.stepPhase == stepPhaseEnter {
		x, y = inputPort(room)
		y -= 16
		if g.stepRoomIdx == 0 {
			cx, cy := conveyorOutlet()
			x = cx + (x-cx)*0.72
			y = cy + (y-cy)*0.72
		}
	} else if g.stepPhase == stepPhaseTransfer {
		from := g.rooms[g.stepRoomIdx]
		x1, y1 := subordinatePort(from)
		x, y = x1+18, y1
		if g.stepNextIdx >= 0 && g.stepNextIdx < len(g.rooms) {
			to := g.rooms[g.stepNextIdx]
			x2, y2 := inputPort(to)
			x = x1 + (x2-x1)*0.52
			y = y1 + (y2-y1)*0.52
		}
	}

	drawTokenTile(screen, token, x, y)
}

func drawStepElectron(screen *ebiten.Image, g *Game) {
	x1, y1, x2, y2, ok := activeWireSegment(g)
	if !ok {
		return
	}
	progress := math.Mod(float64(g.tick), 50) / 50
	ex := x1 + (x2-x1)*progress
	ey := y1 + (y2-y1)*progress
	ebitenutil.DrawRect(screen, ex-2.5, ey-2.5, 5, 5, color.RGBA{R: 169, G: 248, B: 191, A: 255})
	ebitenutil.DrawRect(screen, ex-1.5, ey-1.5, 3, 3, color.RGBA{R: 225, G: 255, B: 236, A: 255})
}

func drawRuleTable(screen *ebiten.Image, g *Game, roomIdx int, room Room) {
	if len(room.Rules) == 0 {
		return
	}

	tableW := 300.0
	headerH := 14.0
	rowH := 14.0
	tableH := headerH + float64(len(room.Rules))*rowH

	x := room.X
	if x+tableW > float64(worldWidth)-8 {
		x = float64(worldWidth) - tableW - 8
	}
	if x < 8 {
		x = 8
	}

	y := room.Y + room.H + 8
	if y+tableH > float64(worldHeight)-8 {
		y = float64(worldHeight) - tableH - 8
	}

	bg := color.RGBA{R: 28, G: 35, B: 49, A: 228}
	border := color.RGBA{R: 92, G: 115, B: 149, A: 255}
	headerBg := color.RGBA{R: 52, G: 67, B: 92, A: 255}
	rowActive := color.RGBA{R: 66, G: 96, B: 101, A: 255}
	textCol := color.RGBA{R: 221, G: 230, B: 245, A: 255}
	mutedCol := color.RGBA{R: 169, G: 184, B: 209, A: 255}

	ebitenutil.DrawRect(screen, x, y, tableW, tableH, bg)
	ebitenutil.DrawRect(screen, x, y, tableW, 1.5, border)
	ebitenutil.DrawRect(screen, x, y+tableH-1.5, tableW, 1.5, border)
	ebitenutil.DrawRect(screen, x, y, 1.5, tableH, border)
	ebitenutil.DrawRect(screen, x+tableW-1.5, y, 1.5, tableH, border)

	ebitenutil.DrawRect(screen, x, y, tableW, headerH, headerBg)

	col1 := x + 56
	col2 := col1 + 72
	col3 := col2 + 118
	ebitenutil.DrawRect(screen, col1, y, 1, tableH, border)
	ebitenutil.DrawRect(screen, col2, y, 1, tableH, border)
	ebitenutil.DrawRect(screen, col3, y, 1, tableH, border)

	face := basicfont.Face7x13
	text.Draw(screen, "State", face, int(x+4), int(y+11), textCol)
	text.Draw(screen, "Lookahead", face, int(col1+4), int(y+11), textCol)
	text.Draw(screen, "Action", face, int(col2+4), int(y+11), textCol)
	text.Draw(screen, "Next", face, int(col3+4), int(y+11), textCol)

	currentState := ""
	if roomIdx >= 0 && roomIdx < len(g.roomRuntime) {
		currentState = g.roomRuntime[roomIdx].RuleState
	}

	for i, rule := range room.Rules {
		ry := y + headerH + float64(i)*rowH
		ebitenutil.DrawRect(screen, x, ry, tableW, 1, border)
		if currentState != "" && rule.State == currentState {
			ebitenutil.DrawRect(screen, x+1.5, ry+1, tableW-3, rowH-1.5, rowActive)
		}

		text.Draw(screen, truncate(rule.State, 9), face, int(x+4), int(ry+11), mutedCol)
		text.Draw(screen, truncate(rule.Lookahead, 11), face, int(col1+4), int(ry+11), mutedCol)
		text.Draw(screen, truncate(rule.Action, 18), face, int(col2+4), int(ry+11), mutedCol)
		text.Draw(screen, truncate(rule.NextState, 8), face, int(col3+4), int(ry+11), mutedCol)
	}
}

func truncate(s string, max int) string {
	if max <= 0 {
		return ""
	}
	if len(s) <= max {
		return s
	}
	if max == 1 {
		return "…"
	}
	return s[:max-1] + "…"
}

func activeWireSegment(g *Game) (float64, float64, float64, float64, bool) {
	if g.stepRoomIdx < 0 || g.stepRoomIdx >= len(g.rooms) {
		return 0, 0, 0, 0, false
	}

	if g.stepPhase == stepPhaseEnter {
		to := g.rooms[g.stepRoomIdx]
		x2, y2 := inputPort(to)
		if g.stepRoomIdx == 0 {
			x1, y1 := conveyorOutlet()
			return x1, y1, x2, y2, true
		}
		parent := g.directParentOf(g.stepRoomIdx)
		if parent >= 0 {
			x1, y1 := subordinatePort(g.rooms[parent])
			return x1, y1, x2, y2, true
		}
	}

	if g.stepPhase == stepPhaseTransfer {
		from := g.rooms[g.stepRoomIdx]
		if g.stepNextIdx >= 0 && g.stepNextIdx < len(g.rooms) {
			x1, y1 := subordinatePort(from)
			x2, y2 := inputPort(g.rooms[g.stepNextIdx])
			return x1, y1, x2, y2, true
		}
		if g.stepRoomIdx == 0 {
			x1, y1 := outputPort(from)
			return x1, y1, 170, 320, true
		}
	}

	return 0, 0, 0, 0, false
}

func (g *Game) directParentOf(childIdx int) int {
	for _, c := range g.connections {
		if c.Kind == ConnectionSubordinate && c.To == childIdx {
			return c.From
		}
	}
	return -1
}

func drawTokenTile(screen *ebiten.Image, token string, cx, cy float64) {
	w := 36.0 + float64(len(token))*6
	h := 24.0
	x := cx - w/2
	y := cy - h/2
	ebitenutil.DrawRect(screen, x, y, w, h, color.RGBA{R: 248, G: 208, B: 120, A: 255})
	ebitenutil.DrawRect(screen, x, y, w, 1.5, color.RGBA{R: 255, G: 234, B: 177, A: 255})
	ebitenutil.DrawRect(screen, x, y+h-1.5, w, 1.5, color.RGBA{R: 211, G: 156, B: 72, A: 255})
	face := basicfont.Face7x13
	text.Draw(screen, token, face, int(x+10), int(y+16), color.RGBA{R: 51, G: 41, B: 26, A: 255})
}

func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	negative := v < 0
	if negative {
		v = -v
	}
	buf := [20]byte{}
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	if negative {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
