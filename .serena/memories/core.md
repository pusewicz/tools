# tools — core

Monorepo of small personal dev tools. Each top-level folder = one tool.

- `claude-review/` — Go Bubble Tea TUI: review git changes, comment on lines, send review to Claude Code (Rex paste or `--output` file). Details: `mem:claude-review/core`.
- `diff-review/` — Claude Code mod (TS hooks module) adding `/diff-review`: opens claude-review in a Rex split, submits the outbox file back into the session. Details: `mem:diff-review/core`.
- `Rakefile` — Go tools found via `*/go.mod` (`TOOLS`); the mod has its own `diff-review` namespace, hooked into top-level `lint`, `test` and `install` (so plain `rake` needs the `claude` CLI).
- `.github/workflows/ci.yml` — `rake lint` + `rake test`; installs a pinned `@anthropic-ai/claude-code` via npm for the mod checks (no login needed). Bump the pin deliberately: the mod API is early access.
- Build output: `build/{dev,release}/<tool>`; `rake install` → binaries in `~/.local/bin` (`INSTALL_DIR`) + mod symlink (`mem:diff-review/core`).
- Root `CLAUDE.md` holds repo guidance for Claude Code; keep it consistent with these memories.

Stack/versions: `mem:tech_stack`. Commands: `mem:suggested_commands`. Style rules: `mem:conventions`. Done-checklist: `mem:task_completion`.
