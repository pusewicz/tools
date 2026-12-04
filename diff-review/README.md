# diff-review

A Claude Code mod. `/diff-review [--branch] [REF]` opens
[claude-review](../claude-review) in a Rex split beside the Claude pane. When
you send the review there with `S`, the mod submits it to the session that
opened it, even if you move panes or open more of them.

## Install

From the repository root:

```sh
rake install
```

This installs claude-review and links this folder into
`~/.claude/skills/diff-review`. See the [repository README](../README.md#install)
for details. To try the mod once without installing it, start Claude Code
with `claude --plugin-dir diff-review`.

## How it works

1. The mod reads the Claude pane's block from `REX_BLOCK` and runs
   `rex split -- claude-review --output FILE`. `FILE` is in the mod's data
   folder and is named after the session.
2. It waits with `rex wait` until claude-review exits.
3. If claude-review wrote `FILE`, the mod submits its text as your prompt and
   deletes the file.

The open review is kept in the session's state, so a mod reload or a resumed
session waits for it again. If the review pane is still open, `/diff-review`
focuses it.

## Develop

```sh
rake diff-review:lint diff-review:test
```
