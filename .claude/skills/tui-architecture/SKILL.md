---
name: tui-architecture
description: Bubble Tea + Lip Gloss architecture rules for internal/tui — pure state machine, engine access only via tea.Cmd. Use when building or changing the TUI.
---

# TUI Architecture

## Rules
- `internal/tui` is a pure Elm-style state machine: `Init`, `Update(msg) (Model, tea.Cmd)`, `View() string`.
- No `os/exec`, no direct Docker/kubectl. Engine access goes through a small interface injected into the model:
  ```go
  type Engine interface {
      Up(ctx context.Context) error
      ResetDB(ctx context.Context) error
      Teardown(ctx context.Context) error
  }
  ```
- Every engine call is wrapped in a `tea.Cmd` that returns a typed message:
  ```go
  type resetDoneMsg struct{ err error }
  func resetCmd(ctx context.Context, e Engine) tea.Cmd {
      return func() tea.Msg { return resetDoneMsg{err: e.ResetDB(ctx)} }
  }
  ```

## States
`starting → ready ⇄ resetting → tearingDown → done` (any → `errored`).

## Keys
- `r`: only in `ready`; transitions to `resetting`, issues `resetCmd`.
- `q` / `ctrl+c`: transitions to `tearingDown`, issues `teardownCmd`, then `tea.Quit` on completion.

## Styles
- All Lip Gloss styles live in `styles.go` as package-level vars; `View` composes them, no inline style construction in logic.

## Testing
- Table-driven tests feed `tea.KeyMsg` / custom msgs into `Update` and assert next state + returned cmd type, using a mock `Engine`.
