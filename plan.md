# Parsing Game Implementation Plan

## 1. Purpose

Build a game-like visual parser where users learn parsing by watching tokens move through rooms.

This plan defines:

- architecture and execution model,
- how rooms work internally,
- how calculator operations (`+`, `-`, `*`, `/`) are parsed and evaluated,
- how rules are represented and executed,
- what is still ambiguous and must be explored.

## 2. Product Outcomes

By the end of Phase 1, users should be able to:

- enter an arithmetic expression,
- watch tokens move on a conveyor into `Program`,
- step through parser delegation (`Program -> Expr -> Term -> Factor`),
- see intermediate values and final result,
- inspect parse errors with room + token context,
- rewind to understand mistakes.

## 3. High-Level Architecture

## 3.1 Runtime Layers

1. Input Layer
   - expression text input,
   - tokenize button/trigger,
   - token conveyor model.
2. Parser Engine Layer
   - room graph,
   - rule tables,
   - execution scheduler (step/run/rewind).
3. State/History Layer
   - immutable or snapshot-friendly state transitions,
   - reversible action log.
4. Visualization Layer
   - room cards, ports, edges, token animation,
   - debug side panel (current room, token, operation).
5. Control Layer
   - keyboard and optional UI buttons (`Step`, `Run`, `Rewind`, `Reset`).

## 3.2 Core Data Structures (Go)

```go
type TokenType int

type Token struct {
    Type     TokenType
    Lexeme   string
    Position int
}

type Stream struct {
    Tokens []Token
    Index  int // current cursor
}

type Value struct {
    Int int
}

type ParseError struct {
    RoomName   string
    Position   int
    Expected   []TokenType
    Found      TokenType
    Message    string
}

type RoomResult struct {
    Value         *Value
    Err           *ParseError
    ConsumedCount int
}

type RoomState struct {
    Name           string
    ActiveRule     string
    Status         string // idle, running, waiting, done, error
    LastEmission   string
    LocalRegisters map[string]int
}
```

## 4. Room Model

## 4.1 Ports and Semantics

Every room has fixed ports:

- Top port: input stream entry
- Left port: output result / error
- Right port(s): subordinate room delegation

This must remain consistent to reinforce learning and avoid UI confusion.

## 4.2 Room Responsibilities

### Program Room

- Entry point for complete token stream
- Delegates to `Expr`
- Ensures full stream consumed (except EOF)
- Emits final value or root-level parse error

### Expr Room

- Rule: `term ((+ | -) term)*`
- Manages additive precedence level
- Performs repeated add/sub reduce

### Term Room

- Rule: `factor ((* | /) factor)*`
- Manages multiplicative precedence level
- Performs repeated mul/div reduce

### Factor Room

- Rule: `Number | '(' Expr ')' | '-' Factor` (if unary minus enabled)
- Handles literals and grouped expressions

## 4.3 Room Lifecycle

Each room executes as a tiny state machine:

1. `Enter`
2. `Peek`
3. `RuleDispatch`
4. `Consume` and/or `Delegate`
5. `Reduce` (operation)
6. `Emit`
7. `Done` or `Error`

Lifecycle transitions are recorded in history for rewind.

## 5. Rule System

## 5.1 Rule Definition Style

Use explicit rule tables per room:

```text
Room: Expr
- Start: delegate Term -> acc
- Loop:
  if next == Plus: consume Plus, delegate Term -> rhs, acc = acc + rhs
  if next == Minus: consume Minus, delegate Term -> rhs, acc = acc - rhs
  else break
- Emit acc
```

Equivalent structures for `Term` and `Factor` keep behavior deterministic.

## 5.2 Rule Primitives

Required primitives:

- `Peek()`
- `Match(tokenType)`
- `Consume(tokenType)`
- `Delegate(roomName)`
- `Emit(value)`
- `Fail(expected, found)`
- `Checkpoint()` / `Rollback()` (for rewind or optional lookahead)

## 5.3 Determinism and Traceability

- One rule action per step in `Step` mode
- Every action logs: room, token index, action type, payload
- No hidden side effects outside loggable state changes

## 6. Operation Semantics (Add/Subtract/etc.)

## 6.1 Precedence and Associativity

- `*` and `/` higher precedence than `+` and `-`
- Binary operators are left-associative for Phase 1

Example:

```text
9 - 3 - 2 == (9 - 3) - 2 == 4
```

## 6.2 Add (`+`) and Subtract (`-`) Flow

In `Expr` room:

1. Parse first `Term` -> `acc`
2. While next token is `+` or `-`:
   - consume operator,
   - parse next `Term` -> `rhs`,
   - if `+`: `acc = acc + rhs`,
   - if `-`: `acc = acc - rhs`
3. Emit `acc`

Visual behavior:

- Operator token enters Expr
- Expr sends request rightward to Term
- Term returns `rhs` leftward
- Expr shows reduction bubble (`acc +/- rhs => newAcc`)

## 6.3 Multiply (`*`) and Divide (`/`) Flow

In `Term` room:

1. Parse first `Factor` -> `acc`
2. While next token is `*` or `/`:
   - consume operator,
   - parse next `Factor` -> `rhs`,
   - if `*`: `acc = acc * rhs`,
   - if `/`: integer division policy (see ambiguity section)
3. Emit `acc`

## 6.4 Parentheses Flow

In `Factor` room:

- if number: consume and emit
- if `(`:
  1. consume `(`
  2. delegate to `Expr`
  3. require `)`
  4. consume `)` and emit nested value
- else fail with expected set

## 7. Execution Engine Plan

## 7.1 Step Engine

Define an `Action` enum:

- `ActionPeek`
- `ActionConsume`
- `ActionDelegate`
- `ActionReturn`
- `ActionReduce`
- `ActionEmit`
- `ActionError`

`Step()` executes exactly one action and appends one history event.

## 7.2 Run-to-Completion

`Run()` repeatedly calls `Step()` until:

- root room done,
- parse/eval error,
- action limit reached (safety guard).

## 7.3 Rewind

Two implementation options:

1. Snapshot model (recommended first)
   - store full `GameState` every step,
   - easy correctness, higher memory use.
2. Inverse action model
   - store reversible diffs only,
   - efficient but more complex.

Phase 1 recommendation: snapshot model with bounded history size.

## 8. UI Plan

## 8.1 Main Scene

- Top: token conveyor
- Center: room graph (`Program`, `Expr`, `Term`, `Factor`)
- Left: output lane/result panel
- Right: inspector panel

## 8.2 Inspector Panel

Display:

- current token and index,
- active room + active rule,
- operation in progress (`acc op rhs`),
- stack/delegation chain,
- last error (if any).

## 8.3 Visual Language

- Active room glow
- Pulsing token on active edge
- Distinct colors for consume/delegate/emit/error
- Stable text positions to avoid visual jitter

## 9. Errors and Diagnostics

## 9.1 Minimum Error Types

- Unexpected token
- Missing closing parenthesis
- Empty expression
- Division by zero
- Extra tokens after completed parse

## 9.2 Error Payload

All errors should include:

- room name,
- token position,
- found token,
- expected token set,
- short human-readable explanation.

## 10. Implementation Phases

## Phase A: Engine Skeleton

- Token types + lexer
- Stream cursor model
- Room interface
- Action log schema

## Phase B: Calculator Rules

- Program/Expr/Term/Factor execution
- Direct evaluation reductions
- Error propagation

## Phase C: Visual Synchronization

- Bind actions to animations
- Active rule labels per room
- Inspector panel values

## Phase D: Controls and Rewind

- Step/Run/Rewind/Reset controls
- Snapshot history and rewind navigation

## Phase E: Polish + Educational Content

- Seed expression presets
- Better error language
- Tutorial overlays or hints (optional)

## 11. Testing Strategy

## 11.1 Engine Tests (table-driven)

- Lexer output tests
- Expression evaluation tests
- Parentheses and precedence tests
- Error case tests

## 11.2 State/History Tests

- Step consistency
- Rewind restores exact prior state
- Run then rewind-to-start equals initial state

## 11.3 Visual Sanity Checks

- No port overlap
- Active highlight always matches current action room
- Token index display always matches stream cursor

## 12. Omissions and Ambiguities to Explore

These are unresolved and should be decided early.

## 12.1 Numeric Model

- Ambiguity: int only, float, or both?
- Impact: division behavior, tokenization complexity, UI display.
- Proposed experiment: start int-only; add float in Phase 2.

## 12.2 Division Semantics

- Ambiguity: truncating integer division or exact rational/float?
- Impact: learning clarity vs mathematical expectation.
- Proposed default: truncating int division with explicit UI note.

## 12.3 Unary Minus Grammar

- Ambiguity: support `-5` and `-(2+3)` in Phase 1 or defer?
- Impact: Factor complexity and error cases.
- Proposed default: include unary minus in Factor.

## 12.4 Lexer-as-Room vs Pre-pass Lexer

- Ambiguity: should lexing be visualized as its own room now?
- Impact: pedagogical value vs extra complexity.
- Proposed default: pre-pass for Phase 1; visual lexer in later phase.

## 12.5 Error Recovery Policy

- Ambiguity: stop on first error or attempt recovery?
- Impact: complexity and determinism.
- Proposed default: fail-fast in Phase 1.

## 12.6 Rule Authoring Format

- Ambiguity: hard-coded Go rules vs declarative data-driven tables?
- Impact: iteration speed vs implementation effort.
- Proposed default: hard-coded first, then refactor to declarative.

## 12.7 Rewind Granularity

- Ambiguity: one parser action per rewind or one token event per rewind?
- Impact: usability and history size.
- Proposed default: one parser action per rewind.

## 12.8 UI Interaction Scope

- Ambiguity: keyboard-only controls or clickable UI controls too?
- Impact: accessibility and implementation time.
- Proposed default: keyboard first, clickable controls next.

## 13. Decision Log Template

Maintain a simple log in this file or a dedicated decisions doc:

```text
Date:
Decision:
Reason:
Tradeoffs:
Follow-up:
```

Use this for every ambiguity resolved to keep architectural intent clear.

## 14. Immediate Next Build Tasks

1. Implement token types + lexer and show tokens on conveyor.
2. Add `Program` room step actions (`Delegate Expr`, `Emit`).
3. Implement `Expr` with `+/-` only and verify with tests.
4. Add `Term` with `*//` and precedence tests.
5. Add `Factor` with numbers and parentheses.
6. Connect engine actions to current room animation and inspector panel.
7. Add rewind snapshots and controls.

---

This plan intentionally prioritizes clarity and learning value over engine sophistication. Complexity can be introduced after the parser flow is stable, observable, and enjoyable to use.
