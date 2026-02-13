package main

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

func (g *Game) SaveScene(path string) error {
	scene := SceneFile{
		Rooms:       g.rooms,
		Connections: g.connections,
		Tokens:      g.tokens,
	}

	blob, err := yaml.Marshal(scene)
	if err != nil {
		return fmt.Errorf("marshal yaml: %w", err)
	}

	if err := os.WriteFile(path, blob, 0o644); err != nil {
		return fmt.Errorf("write scene file: %w", err)
	}

	return nil
}

func (g *Game) LoadScene(path string) error {
	blob, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read scene file: %w", err)
	}

	var scene SceneFile
	if err := yaml.Unmarshal(blob, &scene); err != nil {
		return fmt.Errorf("unmarshal yaml: %w", err)
	}

	if len(scene.Rooms) == 0 {
		return fmt.Errorf("scene has no rooms")
	}

	for i := range scene.Rooms {
		if scene.Rooms[i].W <= 0 {
			scene.Rooms[i].W = roomWidth
		}
		if scene.Rooms[i].H <= 0 {
			scene.Rooms[i].H = roomHeight
		}
	}

	g.rooms = scene.Rooms
	g.connections = scene.Connections
	g.tokens = scene.Tokens
	g.dragRoomIdx = -1
	g.resetStepperState()
	g.enforceHierarchyConstraints()

	return nil
}
