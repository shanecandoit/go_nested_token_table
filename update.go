package main

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

func (g *Game) Update() error {
	g.tick++
	g.handleStepShortcuts()
	g.handleSaveLoadShortcuts()
	g.handleDragging()
	g.applyRoomRepulsion()
	g.enforceHierarchyConstraints()
	return nil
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
	mx, my := ebiten.CursorPosition()
	mouseX := float64(mx)
	mouseY := float64(my)
	isDown := ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)

	if isDown && !g.mouseDown {
		picked := g.roomAt(mouseX, mouseY)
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
