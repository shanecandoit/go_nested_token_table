# Nested Token Table

A game-like visual simulator for parsing token streams.

The core idea: parsing is represented as a network of "rooms". Each room is a small parser unit with an input pipe, an output pipe, and a local rule table. Tokens flow through the network, and each room decides how to consume, delegate, and emit results.

## Project Vision

This project treats parsing as a live system you can **see**, **step through**, and **debug in time**.

Instead of reading parser traces in logs, you watch tokens move between connected rooms.

## Core Metaphor

- A large canvas contains many connected rooms.
- Each room has one input and one output.
- Each room runs logic from its `RuleTable`.
- A room reads one token at a time and decides to:
    - consume it,
    - pass control/tokens to a subordinate room,
    - pull output from a subordinate room,
    - emit output and signal completion (`done`).

## Example Token Stream

```text
[if 2 + 1 > 0 then print "pos" else print "neg" end]
```

An `if-then-else` room may organize the stream into a structure like:

```text
if   -> if-stream
then -> then-stream
else -> else-stream
```

Upstream rooms route relevant tokens into this room; once it produces output, upstream can stop sending tokens to it.

## Planned Phases

1. Calculator language visualizer
2. Basic parser composition engine
3. Spreadsheet-like programmable parser surface

## Time Controls (Planned)

- Step forward token-by-token
- Rewind to move tokens back upstream
- Replay parsing decisions for debugging rule logic

## Rendering Approach

Planned as a Go + Ebitengine app with a simple drawing API (rectangles, circles, connectors, labels) rendered on a stage/canvas.

## Current Status

Early concept / pre-prototype.

- `main.go` is currently empty.
- No runnable build yet.

## Initial Development Goals

- Define token model (`Token`, token stream, cursor)
- Define room model (`Room`, `RuleTable`, subordinate wiring)
- Define execution protocol (consume, delegate, emit, done)
- Add a minimal visual loop showing token movement between 2-3 rooms

## Suggested Next Steps

1. Initialize Go module (`go mod init ...`)
2. Add Ebitengine dependency
3. Build a minimal scene with:
     - one source room,
     - one `if` room,
     - one sink/output room,
     - keyboard stepping (`next`, `rewind`).

---

If you want, the next update can add a concrete **"Getting Started"** section as soon as the first runnable `main.go` loop is added.
