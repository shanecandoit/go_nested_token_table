package main

import "fmt"

func (g *Game) resetStepperState() {
	g.roomRuntime = make([]RoomRuntime, len(g.rooms))
	for i := range g.rooms {
		state := "Start"
		if len(g.rooms[i].Rules) > 0 {
			state = g.rooms[i].Rules[0].State
		}
		g.roomRuntime[i] = RoomRuntime{RuleState: state, LastAction: "idle"}
	}
	g.tokenCursor = 0
	g.stepPhase = stepPhaseEnter
	g.stepRoomIdx = 0
	g.stepNextIdx = -1
	g.activeToken = ""
	g.tokenLogs = nil
	g.logTokenState("reset", "stepper reset")
}

func (g *Game) roomName(idx int) string {
	if idx < 0 || idx >= len(g.rooms) {
		return "(none)"
	}
	return g.rooms[idx].Name
}

func (g *Game) firstSubordinate(fromIdx int) int {
	for _, c := range g.connections {
		if c.Kind == ConnectionSubordinate && c.From == fromIdx {
			return c.To
		}
	}
	return -1
}

func (g *Game) decideAction(roomIdx int, token string) (action string, nextIdx int, nextState string) {
	kind := g.rooms[roomIdx].Kind
	sub := g.firstSubordinate(roomIdx)
	state := g.roomRuntime[roomIdx].RuleState

	switch kind {
	case "Program":
		if sub >= 0 {
			return "delegate(" + g.roomName(sub) + ")", sub, "ExpectEOF"
		}
		return "emit(token)", -1, "Done"
	case "Expr":
		if token == "+" || token == "-" {
			return "consume(" + token + ")", -1, "Loop"
		}
		if sub >= 0 {
			return "delegate(" + g.roomName(sub) + ")", sub, "Loop"
		}
		return "emit(acc)", -1, "Done"
	case "Term":
		if token == "*" || token == "/" {
			return "consume(" + token + ")", -1, "Loop"
		}
		if isNumberToken(token) {
			return "consume(number)", -1, "Loop"
		}
		if sub >= 0 {
			return "delegate(" + g.roomName(sub) + ")", sub, "Loop"
		}
		return "emit(term)", -1, "Done"
	default:
		return "consume(?)", -1, state
	}
}

func (g *Game) StepTokenFlow() {
	if len(g.tokens) == 0 {
		g.statusLine = "No tokens on conveyor"
		g.logTokenState("idle", "no tokens on conveyor")
		g.activeToken = ""
		return
	}
	if g.tokenCursor >= len(g.tokens) {
		g.statusLine = "All tokens stepped. Press R to reset"
		g.logTokenState("done", "all tokens consumed")
		g.activeToken = ""
		return
	}
	if g.stepRoomIdx < 0 || g.stepRoomIdx >= len(g.rooms) {
		g.stepRoomIdx = 0
	}

	token := g.tokens[g.tokenCursor]
	g.activeToken = token
	rt := &g.roomRuntime[g.stepRoomIdx]

	switch g.stepPhase {
	case stepPhaseEnter:
		rt.TokensSeen++
		rt.LastAction = "receive " + token
		g.statusLine = fmt.Sprintf("Step 1: token '%s' enters %s", token, g.roomName(g.stepRoomIdx))
		g.logTokenState("step1", fmt.Sprintf("%s enters %s", token, g.roomName(g.stepRoomIdx)))
		g.stepNextIdx = -1
		g.stepPhase = stepPhaseAct
	case stepPhaseAct:
		action, nextIdx, nextState := g.decideAction(g.stepRoomIdx, token)
		rt.LastAction = action
		rt.RuleState = nextState
		g.stepNextIdx = nextIdx
		g.statusLine = fmt.Sprintf("Step 2: %s performs %s", g.roomName(g.stepRoomIdx), action)
		g.logTokenState("step2", fmt.Sprintf("%s does %s", g.roomName(g.stepRoomIdx), action))
		g.stepPhase = stepPhaseTransfer
	case stepPhaseTransfer:
		from := g.stepRoomIdx
		if g.stepNextIdx >= 0 {
			g.stepRoomIdx = g.stepNextIdx
			g.statusLine = fmt.Sprintf("Step 3: token '%s' leaves %s and enters %s", token, g.roomName(from), g.roomName(g.stepRoomIdx))
			g.logTokenState("step3", fmt.Sprintf("%s from %s -> %s", token, g.roomName(from), g.roomName(g.stepRoomIdx)))
		} else {
			g.statusLine = fmt.Sprintf("Step 3: token '%s' leaves %s", token, g.roomName(from))
			g.logTokenState("step3", fmt.Sprintf("%s exits %s", token, g.roomName(from)))
			g.tokenCursor++
			g.activeToken = ""
			g.stepRoomIdx = 0
			if g.tokenCursor >= len(g.tokens) {
				g.statusLine += " | stream complete"
				g.logTokenState("done", "stream complete")
			}
		}
		g.stepNextIdx = -1
		g.stepPhase = stepPhaseEnter
	}
}

func isNumberToken(token string) bool {
	if token == "" {
		return false
	}
	for _, ch := range token {
		if ch < '0' || ch > '9' {
			return false
		}
	}
	return true
}

func (g *Game) currentStepToken() string {
	if g.activeToken != "" {
		return g.activeToken
	}
	if g.tokenCursor >= 0 && g.tokenCursor < len(g.tokens) {
		return g.tokens[g.tokenCursor]
	}
	return ""
}

func (g *Game) tokenInFlight() bool {
	return g.activeToken != "" && g.tokenCursor >= 0 && g.tokenCursor < len(g.tokens)
}

func (g *Game) tokenHasLeftConveyor() bool {
	if !g.tokenInFlight() {
		return false
	}
	if g.stepRoomIdx != 0 {
		return true
	}
	return g.stepPhase == stepPhaseAct || g.stepPhase == stepPhaseTransfer
}

func (g *Game) conveyorStartIndex() int {
	start := g.tokenCursor
	if g.tokenHasLeftConveyor() {
		start++
	}
	if start < 0 {
		return 0
	}
	if start > len(g.tokens) {
		return len(g.tokens)
	}
	return start
}

func (g *Game) logTokenState(tag string, detail string) {
	current := g.currentStepToken()
	if current == "" {
		current = "-"
	}
	next := "-"
	if g.stepNextIdx >= 0 {
		next = g.roomName(g.stepNextIdx)
	}
	queue := "[]"
	if g.tokenCursor < len(g.tokens) {
		end := g.tokenCursor + 4
		if end > len(g.tokens) {
			end = len(g.tokens)
		}
		queue = fmt.Sprintf("%v", g.tokens[g.tokenCursor:end])
	}
	entry := fmt.Sprintf("[%s] phase=%d token=%s room=%s next=%s cursor=%d queue=%s :: %s",
		tag, g.stepPhase, current, g.roomName(g.stepRoomIdx), next, g.tokenCursor, queue, detail)
	g.tokenLogs = append(g.tokenLogs, entry)
	if len(g.tokenLogs) > 120 {
		g.tokenLogs = g.tokenLogs[len(g.tokenLogs)-120:]
	}
}
