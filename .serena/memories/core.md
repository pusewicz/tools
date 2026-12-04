# tools — core

Monorepo of small personal dev tools. Each top-level folder = one tool.

- `claude-review/` — Go Bubble Tea TUI: review git changes, comment on lines, send review to Claude Code (Rex paste or `--output` file). Details: `mem:claude-review/core`.
- `diff-review/` — Claude Code mod (TS hooks module) adding `/diff-review`: opens claude-review in a Rex split, submits the outbox file back into the session. Details: `mem:diff-review/core`.
- `Rakefile` — discovers Go tools via `*/go.mod` (`TOOLS`); mod tasks are a separate `diff-review` namespace, not in `default`.
- `.github/workflows/ci.yml` — runs `rake lint` + `rake test` (Go only; CI has no `claude` CLI).
- Build output: `build/{dev,release}/<tool>`; `rake install` → `~/.local/bin` (`INSTALL_DIR`).

Stack/versions: `mem:tech_stack`. Commands: `mem:suggested_commands`. Style rules: `mem:conventions`. Done-checklist: `mem:task_completion`.
