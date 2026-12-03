# claude-review

Review your uncommitted changes in the terminal, comment on lines, and send
all comments to Claude Code as one message.

It runs in [Rex](https://www.superlogical.com/rex). It sends the review to the
other pane in the same tab, which must run Claude Code.

## Install

Needs Go 1.27 or later. The URL handler needs macOS and Rex.

```sh
bin/install
```

This builds `~/.local/bin/claude-review` and installs
`~/Applications/Claude Review.app`, which opens `claude-review://` links.
`bin/install --help` lists the options.

## Use

```sh
claude-review [REF] [--at PATH:LINE]
```

It shows the files changed against `REF` (default `HEAD`), including
untracked files, and their diff. Press `?` for all keys.

| Keys | Action |
|---|---|
| `j` `k`, `Ctrl-d` `Ctrl-u`, `gg` `G` | Move |
| `{` `}`, `[` `]` | Previous or next hunk, file |
| `h` `l`, `Tab` | Go to the files list or the diff |
| `v` | Select lines |
| `c` | Comment on the line or selection, or edit the comment there |
| `dd` | Delete the comment on the line |
| `C` | General comment |
| `n` `N` | Next or previous comment |
| `S`, then `y` | Send all comments to Claude |
| `q` | Quit and keep the draft comments |

In the comment popup, `Esc` saves and `Ctrl-C` discards. The mouse works too:
click, drag to select, Shift-click to extend, double-click to comment, and
scroll.

Draft comments stay in `.git/claude-review.json` until you send them.

### Target pane

`claude-review` sends to the one other pane in its tab. If there is more than
one, set `CLAUDE_REX_BLOCK` to the Claude pane's block ID.

## Open from other tools

### lazygit

Make `e` on a line in the staging view open the review at that line. In
`~/Library/Application Support/lazygit/config.yml`:

```yaml
os:
  editAtLine: claude-review --at {{filename}}:{{line}}
  editInTerminal: true
customCommands:
  - key: "<c-y>"
    context: global
    command: claude-review
    output: terminal
    description: Review changes for Claude
```

### delta

Make the line numbers in `git diff` open the review at that line, in a split:

```sh
git config --global delta.hyperlinks true
git config --global delta.line-numbers true
git config --global delta.hyperlinks-file-link-format 'claude-review://{path}:{line}'
```

Rex asks before it opens a link to another app the first time.

#### How a link opens the review

1. delta makes each line number a link, such as
   `claude-review:///path/to/repo/src/main.c:23`.
2. You Cmd-click it in Rex. Rex does not handle the `claude-review://`
   scheme, so it gives the link to macOS.
3. macOS gives the link to `Claude Review.app`, which registers that scheme.
   The app is a short AppleScript that runs `claude-review --url <link>` in
   the background.
4. `claude-review --url` reads the path and the line, finds the file's git
   repository, and asks Rex which pane has focus: the one you clicked in. It
   splits that pane and runs `claude-review --at <file>:<line>` in the new
   pane. It also tells the new pane which pane you clicked in, so the review
   goes to the Claude pane and not back to the diff.
5. The review opens on that line. The split closes when you quit.

macOS opens a custom scheme only through an app that registers it, so a
command-line tool cannot do it alone. The app holds no logic: it passes the
link to the binary. `bin/install` puts it in `~/Applications`, and it has no
window or Dock icon.

## Develop

```sh
go test ./...
```
