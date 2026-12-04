# claude-review

Review your uncommitted changes in the terminal, comment on lines, and send
all comments to Claude Code as one message.

It runs in [Rex](https://www.superlogical.com/rex). It sends the review to the
other pane in the same tab, which must run Claude Code.

## Install

Needs Go 1.27 or later. From the repository root:

```sh
rake claude-review:install
```

This installs the release build into `~/.local/bin`. Set `INSTALL_DIR` to
install it somewhere else.

## Use

```sh
claude-review [REF]
```

It shows the files changed against `REF` (default `HEAD`), including
untracked files, and their diff. Press `?` for all keys.

| Keys | Action |
|---|---|
| `j` `k`, `Ctrl-d` `Ctrl-u`, `gg` `G` | Move |
| `{` `}`, `[` `]` | Previous or next hunk, file |
| `zl` `zh`, `zL` `zH` | Scroll long lines sideways |
| `h` `l`, `Tab` | Go to the files list or the diff |
| `v` | Select lines |
| `c` | Comment on the line or selection, or edit the comment there |
| `dd` | Delete the comment on the line |
| `u` | Undo the last delete |
| `C` | General comment |
| `n` `N` | Next or previous comment |
| `S`, then `y` | Send all comments to Claude |
| `q` | Quit and keep the draft comments |

In the comment popup, `Esc` saves and `Ctrl-C` discards. If you changed the
text, `Ctrl-C` asks you to press it again. The mouse works too:
click, drag to select, Shift-click to extend, double-click to comment, and
scroll.

Draft comments stay in `.git/claude-review.json` until you send them.

### Target pane

`claude-review` sends to the one other pane in its tab. If there is more than
one, set `CLAUDE_REX_BLOCK` to the Claude pane's block ID.

## Develop

```sh
rake claude-review:test
rake claude-review:dev
```

`rake -T` lists all tasks.
