package main

const (
	screenWidth  = 1100
	screenHeight = 620

	roomWidth  = 220.0
	roomHeight = 140.0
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

type Bounds struct {
	MinX float64
	MinY float64
	MaxX float64
	MaxY float64
}

type Game struct {
	rooms       []Room
	connections []Connection
	tokens      []string
	tick        int

	dragRoomIdx int
	dragOffsetX float64
	dragOffsetY float64
	mouseDown   bool
}

func NewGame() *Game {
	rooms := []Room{
		{
			Name: "Program",
			Role: "Root room",
			X:    200,
			Y:    220,
			W:    roomWidth,
			H:    roomHeight,
		},
		{
			Name: "Expr",
			Role: "Expression parser",
			X:    500,
			Y:    310,
			W:    roomWidth,
			H:    roomHeight,
		},
		{
			Name: "Term",
			Role: "Number / operator",
			X:    790,
			Y:    400,
			W:    roomWidth,
			H:    roomHeight,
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
		dragRoomIdx: -1,
	}
}
