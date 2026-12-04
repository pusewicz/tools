# tools

Small tools for my development setup.

| Tool | What it does |
|---|---|
| [claude-review](claude-review) | Review changes in the terminal and send line comments to Claude Code |
| [diff-review](diff-review) | Claude Code mod: `/diff-review` opens claude-review in a Rex split and sends the review back to that session |

## Install

Needs Go, Ruby with Rake, and [Rex](https://www.superlogical.com/rex). From
this folder:

```sh
rake install
```

This does two things:

- It puts the release build of claude-review in `~/.local/bin`. Set
  `INSTALL_DIR` to use another folder. That folder must be on your `PATH`.
- It links the diff-review mod into `~/.claude/skills/diff-review`, so Claude
  Code loads it as `diff-review@skills-dir`. Set `CLAUDE_CONFIG_DIR` if your
  Claude Code configuration is not in `~/.claude`.

Then start a new Claude Code session in Rex, or run `/reload-plugins`, and
type `/diff-review`.

The link points to this working copy, so `git pull` updates the mod. The mod
stops loading while you have a branch checked out that does not contain
`diff-review/`. `rake diff-review:uninstall` removes the link.

## Develop

Run `rake` to lint, test and build every tool for development. Builds go to
`build/`. `rake lint` and `rake test` also check the mod, so they need the
`claude` CLI. CI pins its version in `.github/workflows/ci.yml`.
