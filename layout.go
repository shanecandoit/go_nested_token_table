package main

import "math"

const (
	childMinRightOffset = 40.0
	childMinBelowOffset = 28.0
	repulsionGap        = 26.0
)

func inputPort(room Room) (float64, float64) {
	return room.X + room.W/2, room.Y
}

func outputPort(room Room) (float64, float64) {
	return room.X, room.Y + room.H/2
}

func subordinatePort(room Room) (float64, float64) {
	return room.X + room.W, room.Y + room.H/2
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func distance(dx, dy float64) float64 {
	return math.Hypot(dx, dy)
}

func pointInRoom(x, y float64, room Room) bool {
	return x >= room.X && x <= room.X+room.W && y >= room.Y && y <= room.Y+room.H
}

func (g *Game) roomBoundsFor(idx int) Bounds {
	minX := 30.0
	minY := 170.0
	maxX := float64(worldWidth) - g.rooms[idx].W - 20.0
	maxY := float64(worldHeight) - g.rooms[idx].H - 20.0

	for _, ancIdx := range g.ancestorIndices(idx) {
		ancestor := g.rooms[ancIdx]
		requiredX := ancestor.X + ancestor.W + childMinRightOffset
		requiredY := ancestor.Y + childMinBelowOffset
		if requiredX > minX {
			minX = requiredX
		}
		if requiredY > minY {
			minY = requiredY
		}
	}

	if minX > maxX {
		minX = maxX
	}
	if minY > maxY {
		minY = maxY
	}

	return Bounds{MinX: minX, MinY: minY, MaxX: maxX, MaxY: maxY}
}

func (g *Game) screenToWorld(x, y int) (float64, float64) {
	return g.cameraX + float64(x), g.cameraY + float64(y)
}

func (g *Game) roomAt(x, y float64) int {
	for i := len(g.rooms) - 1; i >= 0; i-- {
		if pointInRoom(x, y, g.rooms[i]) {
			return i
		}
	}
	return -1
}

func (g *Game) ancestorIndices(idx int) []int {
	visited := map[int]bool{}
	var ancestors []int
	queue := []int{idx}

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]

		for _, c := range g.connections {
			if c.Kind != ConnectionSubordinate || c.To != cur {
				continue
			}
			if visited[c.From] {
				continue
			}
			visited[c.From] = true
			ancestors = append(ancestors, c.From)
			queue = append(queue, c.From)
		}
	}

	return ancestors
}

func (g *Game) applyRoomBounds(idx int) {
	b := g.roomBoundsFor(idx)
	g.rooms[idx].X = clamp(g.rooms[idx].X, b.MinX, b.MaxX)
	g.rooms[idx].Y = clamp(g.rooms[idx].Y, b.MinY, b.MaxY)
}

func (g *Game) enforceHierarchyConstraints() {
	for pass := 0; pass < 3; pass++ {
		for _, c := range g.connections {
			if c.Kind != ConnectionSubordinate {
				continue
			}
			parent := g.rooms[c.From]
			child := &g.rooms[c.To]

			minX := parent.X + parent.W + childMinRightOffset
			minY := parent.Y + childMinBelowOffset
			if child.X < minX {
				child.X = minX
			}
			if child.Y < minY {
				child.Y = minY
			}
			g.applyRoomBounds(c.To)
		}
	}
}
