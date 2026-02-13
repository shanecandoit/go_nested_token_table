package main

import "github.com/hajimehoshi/ebiten/v2"

const (
	screenWidth  = 1100
	screenHeight = 620
	worldWidth   = 4000
	worldHeight  = 2600

	logPanelDefaultX = 640.0
	logPanelDefaultY = 160.0
	logPanelW        = 445.0
	logPanelH        = 210.0
	logPanelHeaderH  = 38.0

	roomWidth  = 220.0
	roomHeight = 140.0

	stepPhaseEnter    = 1
	stepPhaseAct      = 2
	stepPhaseTransfer = 3
)

type Room struct {
	Name  string    `yaml:"name"`
	Role  string    `yaml:"role"`
	Kind  string    `yaml:"kind"`
	X     float64   `yaml:"x"`
	Y     float64   `yaml:"y"`
	W     float64   `yaml:"w"`
	H     float64   `yaml:"h"`
	Rules []RuleRow `yaml:"rules"`
}

type RuleRow struct {
	State     string `yaml:"state"`
	Lookahead string `yaml:"lookahead"`
	Action    string `yaml:"action"`
	NextState string `yaml:"next_state"`
}

type ConnectionKind string

const (
	ConnectionSubordinate ConnectionKind = "subordinate"
	ConnectionOutput      ConnectionKind = "output"
)

type Connection struct {
	From int            `yaml:"from"`
	To   int            `yaml:"to"`
	Kind ConnectionKind `yaml:"kind"`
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
	statusLine  string

	roomRuntime []RoomRuntime
	tokenCursor int
	stepPhase   int
	stepRoomIdx int
	stepNextIdx int
	activeToken string
	tokenLogs   []string

	cameraX       float64
	cameraY       float64
	cameraPanning bool
	cameraLastX   int
	cameraLastY   int
	worldCanvas   *ebiten.Image

	dragRoomIdx int
	dragOffsetX float64
	dragOffsetY float64
	mouseDown   bool
	scenePath   string

	logPanelX           float64
	logPanelY           float64
	logPanelDragging    bool
	logPanelDragOffsetX float64
	logPanelDragOffsetY float64
}

type RoomRuntime struct {
	RuleState  string
	LastAction string
	TokensSeen int
}

type SceneFile struct {
	Rooms       []Room       `yaml:"rooms"`
	Connections []Connection `yaml:"connections"`
	Tokens      []string     `yaml:"tokens"`
}

func NewGame() *Game {
	rooms := []Room{
		{
			Name: "Program",
			Role: "Root room",
			Kind: "Program",
			X:    200,
			Y:    220,
			W:    roomWidth,
			H:    roomHeight,
			Rules: []RuleRow{
				{State: "Start", Lookahead: "Number,(,-", Action: "Delegate(Expr)->result", NextState: "ExpectEOF"},
				{State: "ExpectEOF", Lookahead: "EOF", Action: "Emit(result)", NextState: "Done"},
				{State: "ExpectEOF", Lookahead: "Other", Action: "Error(UnexpectedToken)", NextState: "Error"},
			},
		},
		{
			Name: "Expr",
			Role: "Expression parser",
			Kind: "Expr",
			X:    500,
			Y:    310,
			W:    roomWidth,
			H:    roomHeight,
			Rules: []RuleRow{
				{State: "Start", Lookahead: "Number,(,-", Action: "Delegate(Term)->acc", NextState: "Loop"},
				{State: "Loop", Lookahead: "Plus", Action: "Consume(+), Delegate(Term)->rhs, acc=acc+rhs", NextState: "Loop"},
				{State: "Loop", Lookahead: "Minus", Action: "Consume(-), Delegate(Term)->rhs, acc=acc-rhs", NextState: "Loop"},
				{State: "Loop", Lookahead: "Else", Action: "Emit(acc)", NextState: "Done"},
			},
		},
		{
			Name: "Term",
			Role: "Term parser",
			Kind: "Term",
			X:    790,
			Y:    400,
			W:    roomWidth,
			H:    roomHeight,
			Rules: []RuleRow{
				{State: "Start", Lookahead: "Number,(,-", Action: "Consume/Delegate(Factor)->acc", NextState: "Loop"},
				{State: "Loop", Lookahead: "Star", Action: "Consume(*), Delegate(Factor)->rhs, acc=acc*rhs", NextState: "Loop"},
				{State: "Loop", Lookahead: "Slash", Action: "Consume(/), Delegate(Factor)->rhs, acc=acc/rhs", NextState: "Loop"},
				{State: "Loop", Lookahead: "Else", Action: "Emit(acc)", NextState: "Done"},
			},
		},
	}

	connections := []Connection{
		{From: 0, To: 1, Kind: ConnectionSubordinate},
		{From: 1, To: 2, Kind: ConnectionSubordinate},
	}

	tokens := []string{"12", "+", "7", "*", "3", "-", "5"}

	g := &Game{
		rooms:       rooms,
		connections: connections,
		tokens:      tokens,
		dragRoomIdx: -1,
		statusLine:  "Space: step | R: reset steps | S: save YAML | L: load YAML",
		scenePath:   "scene.yaml",
		stepPhase:   stepPhaseEnter,
		stepRoomIdx: 0,
		stepNextIdx: -1,
		logPanelX:   logPanelDefaultX,
		logPanelY:   logPanelDefaultY,
	}
	g.resetStepperState()
	return g
}
