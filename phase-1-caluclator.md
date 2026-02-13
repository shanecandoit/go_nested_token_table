# Phase 1 Calculator Plan

This phase builds a visual, room-based calculator parser and evaluator for expressions like:

```text
12 + 7 * 3 - 5
(2 + 4) * 9
```

## Goal

Deliver a working, understandable calculator where users can:

- see tokens enter from a conveyor belt,
- watch the `Program` room coordinate sub-rooms,
- step through parse/eval flow,
- understand precedence and grouping visually.

## Scope (Phase 1)

- Integer numbers
- Operators: `+`, `-`, `*`, `/`
- Parentheses: `(`, `)`
- Optional unary minus for negative numbers
- End-of-input handling
- Error surface for invalid token sequences

## Required Components

## 1 Token System

- `TokenType` enum: `Number`, `Plus`, `Minus`, `Star`, `Slash`, `LParen`, `RParen`, `EOF`, `Invalid`
- `Token` struct: `Type`, `Lexeme`, `Position`
- Lexer room (or pre-pass) that converts input string to token stream
- Conveyor data model:
  - ordered token list,
  - current head pointer,
  - optional rewind history stack

## 2 Room Graph (Minimum)

- `Program` room (root)
  - top input: full expression token stream
  - left output: final numeric result or parse error
  - right subordinate: `Expr` room
- `Expr` room
  - handles `term ((+|-) term)*`
  - subordinate: `Term`
- `Term` room
  - handles `factor ((*|/) factor)*`
  - subordinate: `Factor`
- `Factor` room
  - handles `Number` or parenthesized expression
  - subordinate: `Expr` (for parentheses recursion)

## 3 RuleTable / Execution Protocol

Each room should support:

- `Peek()` current token
- `Consume(expectedType)`
- `Delegate(subordinateRoom, streamState)`
- `Emit(value | node | error)`
- `Done()` status

Suggested room result payload:

- `Value` (for evaluation mode)
- `Node` (optional AST mode)
- `Err`
- `ConsumedCount`

## 4 Parser/Evaluator Strategy

Pick one for phase 1 (recommended: direct evaluation):

- Direct evaluation: room returns numeric values immediately
- AST first: room returns nodes, evaluator runs after parse

Direct evaluation rules:

- `Expr`: accumulate from `Term`, apply `+/-`
- `Term`: accumulate from `Factor`, apply `*//`
- `Factor`:
  - number -> parsed numeric value
  - `(` -> parse nested `Expr` -> expect `)`

## 5 Visual/UI Components

- Conveyor belt with token tiles
- Room cards with fixed ports:
  - input (top)
  - output (left)
  - subordinates (right)
- Animated flow indicators for delegation and return values
- Active-room highlight
- Side panel:
  - current token,
  - room stack,
  - last emitted value/error

## 6 Controls

- `Space`: step one action
- `Enter`: run until done/error
- `R`: rewind one action
- `T`: reset to initial token stream

## 7 Error Handling UX

Display clear, localized errors:

- unexpected token
- missing `)`
- divide by zero
- premature end of input

Include:

- token position
- expected vs actual
- room where error occurred

## Implementation Milestones

1. **M1: Token Conveyor + Program Room**
   - input expression -> tokens -> conveyor -> Program room input
2. **M2: Expr/Term/Factor rooms (no rewind yet)**
   - correct precedence and parentheses
3. **M3: Step engine + trace history**
   - action log and step-by-step execution
4. **M4: Rewind + replay**
   - reverse actions and state snapshots
5. **M5: Polished UI labels and error panel**

## Done Criteria for Phase 1

- Expressions with precedence and parentheses evaluate correctly
- User can step and observe room delegation clearly
- Program room emits final result on left output
- At least 5 scripted example expressions pass
- Error messages are visible and understandable

## Example Acceptance Cases

- `2 + 3 * 4` => `14`
- `(2 + 3) * 4` => `20`
- `9 - 3 - 2` => `4` (left-associative)
- `18 / (3 * 2)` => `3`
- `7 +` => parse error with location
