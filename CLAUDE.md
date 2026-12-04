# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Layout

A collection of small, independent Go tools. Each tool is a top-level folder
with its own `go.mod`. The `Rakefile` finds tools by `*/go.mod`, so a new tool
folder gets the Rake tasks automatically. Today there is one tool:
`claude-review`.

## Commands

Run from the repository root:

- `rake`: lint, test and dev build for every tool (the default task)
- `rake lint` / `rake test`: what CI runs (`.github/workflows/ci.yml`)
- `rake <tool>:test`, `rake <tool>:lint`, `rake <tool>:dev`: one tool
- `rake release`, `rake install`: stripped builds; install goes to
  `INSTALL_DIR` (default `~/.local/bin`)
- `rake -T`: all tasks

Builds go to `build/dev/` and `build/release/` with `CGO_ENABLED=0`. Lint is
`gofmt -l` (fails on any unformatted file) plus `go vet`.

Single test, from inside the tool folder:

```sh
cd claude-review && go test -run TestName ./...
```

## claude-review

A Bubble Tea v2 TUI (`charm.land/*/v2`) that shows the diff against a ref,
including untracked files. The user comments on lines. The tool sends all
comments as one message to Claude Code in another Rex pane.

Data flow:

- `repo.go` runs `git diff REF` and `git ls-files --others`. `diff.go` parses
  the diff into `DiffFile`/`Row`. A row is identified by `Key` (old and new
  line numbers).
- `app.go` holds all UI state in one `App` model: modes (normal, visual,
  insert, confirm, help), focus (files or diff), key and mouse handling, and
  rendering. `Render()` builds the screen as a string. `View()` wraps it.
- `screen.go` has low-level line rendering on `Segment`s. `highlight.go`
  colors code with Chroma, from the full old or new file source.
- `review.go` builds the message (`ReviewMessage`) and stores drafts through
  the `Drafts` interface. `FileDrafts` writes `.git/claude-review.json`.
- `rex.go` shells out to the `rex` CLI. `TargetBlock` picks the one other
  pane in the same Rex window, or uses `CLAUDE_REX_BLOCK`. `Paste` sends the
  text as a bracketed paste, then Enter.

Side effects come in through `AppOptions` (`Drafts`, `Send`, `Highlighter`,
`Now`). Tests use this. `helpers_test.go` has a `harness` with in-memory
drafts, a captured `Send`, a fake clock, and helpers to press keys, click,
render, and assert on the plain screen text (`plain()`, `assertFits()`). Write
new UI tests through this harness on `sampleDiff`.

When you change keys, update the help table in `app.go` and the key table in
`claude-review/README.md`.
