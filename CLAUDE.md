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

Each tool can have its own `CLAUDE.md` with its architecture.
