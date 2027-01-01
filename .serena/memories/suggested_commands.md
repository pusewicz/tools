# Commands (run from repo root)

- `rake` — lint + test + dev build: Go tools and the mod (`claude plugin validate --strict` / `claude plugin test`).
- `rake claude-review:test|lint|dev|release|install`, `rake diff-review:lint|test|install|uninstall`, `rake screenshot-upload:lint|test|install|uninstall`; `rake -T` lists all.
- `rake install` — release binaries to `INSTALL_DIR` + symlink mod into `$CLAUDE_CONFIG_DIR/skills/diff-review` (default `~/.claude`) + screenshot-upload skill there and in `$AGENTS_CONFIG_DIR/skills` (default `~/.agents`). Point all three env vars at scratch dirs to test the task without touching real config.
- Run TUI: `build/dev/claude-review [-b|--branch] [--output FILE | --target BLOCK] [REF]`.
- Load mod once without installing: `claude --plugin-dir diff-review`.
- Live TUI check in Rex: `rex split -b "$REX_BLOCK" --split=below --focus=false -c DIR --json -- build/dev/claude-review ...` → `.block_ids[0]`; drive with `rex block send -b B <text>` (use `send` for letters; `send-key` for `escape`/`enter`), read with `rex block capture -b B --trim`, close with `rex block close B`. Mouse moves cannot be sent, so hover is untestable this way.

Darwin: BSD userland; GNU coreutils only g-prefixed (`gtimeout`; no gsed/ggrep). `sed -i ''`; no `grep -P` outside the agent shim (use `perl -ne`). Plain `sleep` is blocked in the agent shell; `gtimeout N tail -f /dev/null` waits.
