# tools

Small tools for my development setup.

| Tool | What it does |
|---|---|
| [claude-review](claude-review) | Review changes in the terminal and send line comments to Claude Code |
| [diff-review](diff-review) | Claude Code mod: `/diff-review` opens claude-review in a Rex split and sends the review back to that session |

## Build

Run `rake` in this folder to lint, test and build every tool for
development. `rake release` builds smaller binaries without debug
information, and `rake install` puts them in `~/.local/bin`. Builds go to
`build/`.

The diff-review mod needs the `claude` CLI: `rake diff-review:lint diff-review:test`.
