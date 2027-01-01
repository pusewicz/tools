# claude-review

Review your changes in the terminal, comment on lines, and send
all comments to Claude Code as one message.

![claude-review: comment on a diff and send the review to Claude](docs/demo.gif)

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
claude-review [-b | --branch] [--output FILE | --target BLOCK] [REF]
```

It shows the files changed against `REF` (default `HEAD`), including
untracked files, and their diff. Press `?` for all keys.

Press `b` to show all the changes on the branch: the diff of the working tree
against the merge base of `HEAD` and the default branch. The default branch is
`origin/HEAD`, or else the first of `origin/main`, `origin/master`, `main` and
`master` that exists. Press `b` again to go back to `REF`. `--branch` starts on
the branch changes, and you cannot give it with `REF`. If `HEAD` is the merge
base, it starts on `HEAD` instead. This works the same in
a linked worktree, and each worktree keeps its own draft comments.

Comments on added and unchanged lines stay on their lines when you switch.
Comments on deleted lines stay on their lines only against the base where you
wrote them. Against the other base they show at the top of the file, and the
message to Claude names their base.

| Keys | Action |
|---|---|
| `j` `k`, `Ctrl-d` `Ctrl-u`, `gg` `G` | Move |
| `{` `}`, `[f` `]f` | Previous or next hunk, file |
| `zl` `zh`, `zL` `zH` | Scroll long lines sideways |
| `h` `l`, `Tab` | Go to the files list or the diff |
| `v` | Select lines |
| `c` | Comment on the line or selection, or edit the comment there |
| `dd` | Delete the comment on the line |
| `u` | Undo the last delete |
| `C` | General comment |
| `[c` `]c` | Previous or next comment |
| `/` | Search all files |
| `n` `N` | Next or previous match |
| `b` | Switch between `REF` and the branch changes |
| `S`, then `y` | Send all comments to Claude |
| `q` | Quit and keep the draft comments |

Search works as in vim, with `incsearch` and `hlsearch` on. Type a pattern
after `/`, then `Enter` jumps to the next matching line, or `Esc` cancels.
An empty pattern repeats the last one, and `↑` `↓` go through earlier
patterns. The pattern is a case-sensitive Go regular expression; if it is not
valid, it matches as plain text. `n` and `N` wrap around the end of the
changes. `Esc` hides the highlighted matches until the next `n`, `N` or `/`.

In the comment popup, `Esc` saves and `Ctrl-C` discards. If you changed the
text, `Ctrl-C` asks you to press it again. The mouse works too:
click, drag to select, Shift-click to extend, double-click to comment, and
scroll.

Draft comments stay in `claude-review.json` in the git directory until you
send them.

### Where the review goes

`claude-review` pastes the review into the one other pane in its tab. If
there is more than one, give the Claude pane's block ID with `--target BLOCK`
or `CLAUDE_REX_BLOCK`. With `--target`, it keeps the drafts and does not send
when that pane is gone.

`--output FILE` writes the review to `FILE` instead, in one step, and quits.
The header then shows the last 7 characters of the file name, without its
extension. Hover over them to see the full path.
The [diff-review](../diff-review) mod uses it to send the review to the
Claude session that opened it.

## Develop

```sh
rake claude-review:test
rake claude-review:dev
```

`rake -T` lists all tasks.
