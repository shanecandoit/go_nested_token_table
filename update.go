package main

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

func (g *Game) Update() error {
	g.tick++
	g.handleStepShortcuts()
	g.handleSaveLoadShortcuts()
	g.handleLogPanelDrag()
	g.handleCameraPan()
	g.handleDragging()
	g.applyRoomRepulsion()
	g.enforceHierarchyConstraints()
	return nil
}

func (g *Game) handleLogPanelDrag() {
	mx, my := ebiten.CursorPosition()
	x := float64(mx)
	y := float64(my)
	leftDown := ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)

	onHeader := x >= g.logPanelX && x <= g.logPanelX+logPanelW && y >= g.logPanelY && y <= g.logPanelY+logPanelHeaderH

	if leftDown && !g.mouseDown && onHeader {
		g.logPanelDragging = true
		g.logPanelDragOffsetX = x - g.logPanelX
		g.logPanelDragOffsetY = y - g.logPanelY
	}

	if g.logPanelDragging {
		if leftDown {
			g.logPanelX = x - g.logPanelDragOffsetX
			g.logPanelY = y - g.logPanelDragOffsetY
			g.logPanelX = clamp(g.logPanelX, 0, float64(screenWidth)-logPanelW)
			g.logPanelY = clamp(g.logPanelY, 0, float64(screenHeight)-logPanelH)
			g.dragRoomIdx = -1
		} else {
			g.logPanelDragging = false
		}
	}
}

func (g *Game) handleCameraPan() {
	mx, my := ebiten.CursorPosition()
	rightDown := ebiten.IsMouseButtonPressed(ebiten.MouseButtonRight)

	if rightDown && !g.cameraPanning {
		g.cameraPanning = true
		g.cameraLastX = mx
		g.cameraLastY = my
	}

	if rightDown && g.cameraPanning {
		dx := mx - g.cameraLastX
		dy := my - g.cameraLastY
		g.cameraX -= float64(dx)
		g.cameraY -= float64(dy)
		maxCamX := float64(worldWidth - screenWidth)
		maxCamY := float64(worldHeight - screenHeight)
		g.cameraX = clamp(g.cameraX, 0, maxCamX)
		g.cameraY = clamp(g.cameraY, 0, maxCamY)
		g.cameraLastX = mx
		g.cameraLastY = my
	}

	if !rightDown {
		g.cameraPanning = false
	}
}

func (g *Game) handleStepShortcuts() {
	if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		g.StepTokenFlow()
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyR) {
		g.resetStepperState()
		g.statusLine = "Stepper reset. Space: step"
	}
}

func (g *Game) handleSaveLoadShortcuts() {
	if inpututil.IsKeyJustPressed(ebiten.KeyS) {
		if err := g.SaveScene(g.scenePath); err != nil {
			g.statusLine = "Save failed: " + err.Error()
		} else {
			g.statusLine = "Saved scene to " + g.scenePath
		}
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyL) {
		if err := g.LoadScene(g.scenePath); err != nil {
			g.statusLine = "Load failed: " + err.Error()
		} else {
			g.statusLine = "Loaded scene from " + g.scenePath
		}
	}
}

func (g *Game) handleDragging() {
	if g.logPanelDragging {
		g.mouseDown = ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)
		return
	}

	mx, my := ebiten.CursorPosition()
	mouseX, mouseY := g.screenToWorld(mx, my)
	isDown := ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)

	panelBlocked := float64(mx) >= g.logPanelX && float64(mx) <= g.logPanelX+logPanelW && float64(my) >= g.logPanelY && float64(my) <= g.logPanelY+logPanelH

	if isDown && !g.mouseDown {
		picked := -1
		if !panelBlocked {
			picked = g.roomAt(mouseX, mouseY)
		}
		if picked >= 0 {
			g.dragRoomIdx = picked
			g.dragOffsetX = mouseX - g.rooms[picked].X
			g.dragOffsetY = mouseY - g.rooms[picked].Y
		}
	}

	if isDown && g.dragRoomIdx >= 0 {
		r := &g.rooms[g.dragRoomIdx]
		r.X = mouseX - g.dragOffsetX
		r.Y = mouseY - g.dragOffsetY
		g.applyRoomBounds(g.dragRoomIdx)
	}

	if !isDown {
		g.dragRoomIdx = -1
	}

	g.mouseDown = isDown
}

func (g *Game) applyRoomRepulsion() {
	force := 0.025

	for i := 0; i < len(g.rooms); i++ {
		for j := i + 1; j < len(g.rooms); j++ {
			a := &g.rooms[i]
			b := &g.rooms[j]

			ax := a.X + a.W/2
			ay := a.Y + a.H/2
			bx := b.X + b.W/2
			by := b.Y + b.H/2

			dx := bx - ax
			dy := by - ay
			d := distance(dx, dy)
			if d < 1 {
				dx = 1
				dy = 0
				d = 1
			}

			halfW := (a.W+b.W)/2 + repulsionGap
			halfH := (a.H+b.H)/2 + repulsionGap
			closeX := abs(dx) < halfW
			closeY := abs(dy) < halfH
			if !closeX || !closeY {
				continue
			}

			overlapX := halfW - abs(dx)
			overlapY := halfH - abs(dy)
			strength := overlapX
			if overlapY < strength {
				strength = overlapY
			}
			push := strength * force
			nx := dx / d
			ny := dy / d

			if g.dragRoomIdx != i {
				a.X -= nx * push
				a.Y -= ny * push
				g.applyRoomBounds(i)
			}
			if g.dragRoomIdx != j {
				b.X += nx * push
				b.Y += ny * push
				g.applyRoomBounds(j)
			}
		}
	}
}

func abs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}
