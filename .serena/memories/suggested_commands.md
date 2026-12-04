# Commands (run from repo root)

- `rake` — lint + test + dev build of every Go tool.
- `rake claude-review:test|lint|dev|release|install`; `rake -T` lists all.
- `rake diff-review:lint diff-review:test` — `claude plugin validate diff-review` / `claude plugin test diff-review`.
- Run TUI: `build/dev/claude-review [-b|--branch] [--output FILE | --target BLOCK] [REF]`.
- Load mod in a session: `claude --plugin-dir diff-review`.
- Live TUI check in Rex: `rex split -b "$REX_BLOCK" --split=below --focus=false -c DIR --json -- build/dev/claude-review ...` → `.block_ids[0]`; drive with `rex block send -b B <text>` (use `send` for letters; `send-key` for `escape`/`enter`), read with `rex block capture -b B --trim`, close with `rex block close B`.

Darwin: BSD userland; GNU coreutils only g-prefixed (`gtimeout`, `gsed` absent). `sed -i ''`. Plain `sleep` is blocked in the agent shell; `gtimeout N tail -f /dev/null` waits.
