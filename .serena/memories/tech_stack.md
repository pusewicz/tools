# Tech stack

- Go (go.mod pins 1.27+). Deps: `charm.land/bubbletea/v2`, `charm.land/bubbles/v2`, `charm.land/lipgloss/v2`, `github.com/charmbracelet/x/ansi`, `github.com/alecthomas/chroma/v2` (syntax highlight).
- Builds with `CGO_ENABLED=0`; release adds `-trimpath -buildvcs=false -ldflags=-s -w`.
- Ruby Rake as task runner (Ruby `it` block param used → Ruby 3.4+).
- Runtime deps: `git` CLI (shelled out, `core.quotePath=false`), `rex` CLI (Rex terminal: panes = blocks, `REX_BLOCK` env names own pane).
- screenshot-upload: Ruby stdlib only; tests use `bundler/inline` (minitest, aws-sigv4, webrick) and a fake local bucket.
- Mod: Claude Code function-hooks API (`import type { Register, EngineInterface } from 'claude-code'`), tests via `claude-code/testing`, run by `claude plugin test`.
