# tools

Small tools for my development setup.

| Tool | What it does |
|---|---|
| [claude-review](claude-review) | Review changes in the terminal and send line comments to Claude Code |

## Build

Run `rake` in this folder to lint, test and build every tool for
development. `rake release` builds smaller binaries without debug
information, and `rake install` puts them in `~/.local/bin`. Builds go to
`build/`.
