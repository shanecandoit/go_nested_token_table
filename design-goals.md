# Design Goals

## Product Direction

Create a parser-learning experience that feels like a toy but teaches real parsing concepts.

The app should help users build intuition about token flow, delegation, precedence, and parser state without reading dense compiler theory.

## Core Goals

## 1 User-Friendliness First

- Make interactions obvious on first use
- Keep control scheme small and memorable
- Prefer explicit labels over hidden behavior
- Show "what happened" after each step
- Keep failure states recoverable (reset/rewind always available)

## 2 Clean, Readable UI

- Stable layout with low visual noise
- High contrast between background, rooms, and active flows
- Consistent port placement:
  - input = top
  - output = left
  - subordinates = right
- Keep text concise and legible at a glance
- Reserve color accents for state and flow (not decoration)

## 3 Fun Learning Experience

- Motion should teach (token movement reflects actual logic)
- Stepping should feel satisfying and understandable
- Encourage experimentation with immediate feedback
- Use example expressions that escalate in difficulty
- Reward completion with clear success signals

## 4 Parsing Education Outcomes

Users should quickly learn:

- how token streams are consumed,
- how parser rules delegate to sub-rules,
- why precedence changes evaluation order,
- how syntax errors emerge from rule expectations,
- how nested expressions recurse through rooms.

## 5 Progressive Complexity

- Start with calculator grammar (Phase 1)
- Add richer syntax only after core model is clear
- Keep each phase self-contained and demonstrable
- Avoid adding UI complexity faster than learning value

## 6 Debuggability as a Feature

- Every state transition should be inspectable
- Provide a visible trace/history of decisions
- Support rewind and replay from any point
- Surface room-local context when errors happen

## 7 Accessibility and Comfort

- Avoid tiny hit targets
- Avoid rapid flashing animations
- Keep keyboard controls available for all core actions
- Prefer plain language in labels and messages

## Non-Goals (for now)

- Full language implementation
- Fancy visual effects that obscure logic
- Deep configuration screens before core flow works

## Quality Bar

A new user should be able to open the app, run a sample expression, and explain what each room did within 2-3 minutes.
