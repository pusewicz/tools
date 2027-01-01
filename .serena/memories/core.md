# tools — core

Monorepo of small personal dev tools. Each top-level folder = one tool.

- `claude-review/` — Go Bubble Tea TUI: review git changes, comment on lines, send review to Claude Code (Rex paste or `--output` file). Details: `mem:claude-review/core`.
- `diff-review/` — Claude Code mod (TS hooks module) adding `/diff-review`: opens claude-review in a Rex split, submits the outbox file back into the session. Details: `mem:diff-review/core`.
- `screenshot-upload/` — single-file Ruby script (stdlib only, `--disable=gems`): uploads files/dirs to Cloudflare R2 with its own SigV4 signing, prints Markdown links. Config `~/.config/screenshot-upload/config.json`, secret in keychain `screenshot-upload-r2`. Agent skill in `screenshot-upload/skill/`, linked by `rake install` into `~/.claude/skills` and `~/.agents/skills`.
- `Rakefile` — Go tools found via `*/go.mod` (`TOOLS`); `diff-review` and `screenshot-upload` have their own namespaces, hooked into top-level `lint`, `test` and `install` (so plain `rake` needs the `claude` CLI).
- `.github/workflows/ci.yml` — `rake lint` + `rake test`; installs a pinned `@anthropic-ai/claude-code` via npm for the mod checks (no login needed). Bump the pin deliberately: the mod API is early access.
- Build output: `build/{dev,release}/<tool>`; `rake install` → binaries and the screenshot-upload script in `~/.local/bin` (`INSTALL_DIR`) + mod symlink (`mem:diff-review/core`).
- Root `CLAUDE.md` holds repo guidance for Claude Code; keep it consistent with these memories.

Stack/versions: `mem:tech_stack`. Commands: `mem:suggested_commands`. Style rules: `mem:conventions`. Done-checklist: `mem:task_completion`.
