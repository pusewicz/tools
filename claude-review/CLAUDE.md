# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this folder.

A Bubble Tea v2 TUI (`charm.land/*/v2`) that shows the diff against a base,
including untracked files. The user comments on lines. The tool sends all
comments as one message to Claude Code: pasted into another Rex pane, or
written to a file with `--output` for the `diff-review` mod.

Data flow:

- `repo.go` runs `git diff <ref>` and `git ls-files --others`, with the ref
  passed to each call. `BranchBase` finds the merge base of `HEAD` and the
  default branch. `diff.go` parses the diff into `DiffFile`/`Row`. A row is
  identified by `Key` (old and new line numbers).
- `main.go` builds the bases: `REF` (default `HEAD`), then the branch base if
  there is one. `b` cycles them, and the app reloads files through `Load`.
- Comments match rows by new line number, which is the same in every base.
  A comment on a deleted row matches only in the base it was written in
  (`Comment.Base`).
- `app.go` holds all UI state in one `App` model: modes (normal, visual,
  insert, confirm, help, search), focus (files or diff), key and mouse
  handling, and rendering. `Render()` builds the screen as a string. `View()` wraps it.
- `search.go` has the `/` prompt, `n`/`N` and match highlighting. A search
  covers the selectable rows of every file. While the user types, the view
  moves to the first match; `searchView` restores it on Esc.
- `screen.go` has low-level line rendering on `Segment`s. `highlight.go`
  colors code with Chroma, from the full old or new file source.
- `review.go` builds the message (`ReviewMessage`) and stores drafts through
  the `Drafts` interface. `FileDrafts` writes `claude-review.json` in the git
  directory, which is separate for each worktree. `WriteOutbox` writes the
  `--output` file in one step.
- `rex.go` shells out to the `rex` CLI. `TargetBlock` uses `--target`
  (checked with `rex block inspect`), then `CLAUDE_REX_BLOCK`, then the one
  other pane in the same Rex window. `Paste` sends the
  text as a bracketed paste, then Enter.

Side effects come in through `AppOptions` (`Load`, `Drafts`, `Send`,
`Highlighter`, `Now`). Tests use this. `helpers_test.go` has a `harness` with in-memory
drafts, a captured `Send`, a fake clock, and helpers to press keys, click,
render, and assert on the plain screen text (`plain()`, `assertFits()`). Write
new UI tests through this harness on `sampleDiff`.

When you change keys, update the help table in `app.go` and the key table in
`README.md`. When keys or screens change, record `docs/demo.gif` again with
the `record-demo` skill.
