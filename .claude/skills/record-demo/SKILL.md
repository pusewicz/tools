---
name: record-demo
description: Record or update the claude-review demo GIF (claude-review/docs/demo.gif) shown in its README. Use when claude-review keys, screens or features change, when the demo looks out of date, or when asked to re-record, refresh or restyle the demo.
---

# Record the claude-review demo

`record.rb` replays a fixed storyboard against a generated demo repository and
writes `claude-review/docs/demo.gif`. Every run gives the same result, so you
can record the demo again after any change.

## Run

From the repository root, in a Rex terminal:

```sh
ruby .claude/skills/record-demo/record.rb
```

Set `DEMO_WORK=DIR` to keep the frames in `DIR`: `frame-NNN.vt` (the raw
capture), `frame-NNN.png` and `durations.json`. Otherwise they go to a new
temporary folder, which the script names when it finishes.

Options:

- `--style NAME`: the look, from `STYLES`. `pixel` (the default) is Envy Code
  R at 13 px (10 pt at 96 DPI, the size it is hinted for), painted at 1x
  without anti-aliasing. `smooth` is Iosevka Term at 16 px, painted at 1.5x
  with anti-aliasing. It is about four times the size.
- `--render-only`: paint the frames saved in `DEMO_WORK` again, without
  recording. Use it when only the look changes.
- `--output FILE`: write the GIF to `FILE` instead of
  `claude-review/docs/demo.gif`.

Requirements: `rex`, `ffmpeg`, `gifsicle`, Go, and from Homebrew `cairo`,
`harfbuzz` (for `hb-subset`), `fontconfig` (for `fc-query`) and the casks
`font-iosevka` and `font-envy-code-r`. The script installs the `cairo` gem
through `bundler/inline`. It reads the fonts from `~/Library/Fonts` or
`/Library/Fonts`. Iosevka comes as one collection (`Iosevka.ttc`), and the
cairo gem only opens the first face of a file, so the script extracts each
Iosevka Term face once with `hb-subset` into
`~/Library/Caches/claude-review-demo`.

Files:

- `record.rb`: the demo repository, `STORY`, recording and encoding.
- `vt_screen.rb`: `VTScreen` turns `rex capture --format=vt` into a grid of
  cells. It knows SGR (colors, bold, dim, italic, underline, reverse) and the
  cursor and erase sequences that Rex emits (`C`, `D`, `G`, `X`).
- `screen_painter.rb`: `ScreenPainter` paints the grid with cairo, one cell at
  a time.

## What it does

1. Builds `build/dev/claude-review` with `rake claude-review:dev`.
2. Creates the `shop-api` git repository from `BASE_FILES` (committed) and
   `CHANGED_FILES` (working tree, including one untracked file).
3. Opens a new detached Rex session, resizes the pane to `COLS` x `ROWS`
   through `com.superlogical.terminal.resize`, and checks the size with
   `stty size` in the pane before it starts claude-review there, so the app
   never draws at the old size. It waits for the header, checks that the
   capture has 24-bit colors, and plays
   `STORY` with `rex send` and `rex send-key`. After each step it waits until
   `rex capture --format=vt` stops changing. It aborts if the terminal is
   not `COLS` x `ROWS`, or if a step's `expect` text is not on the screen.
4. Kills the session.
5. Paints each capture to PNG with cairo, at the style's `scale` times its
   base sizes. Cells are whole pixels, so backgrounds tile without seams. Text
   uses the style's font (regular, bold, italic, bold italic) and the Night
   Owl palette. A character that the font does not have comes from Iosevka
   Term. One cell gets one glyph, so there are no ligatures. Box-drawing
   lines, rounded corners and block elements are drawn as shapes that fill
   the cell, so borders and comment gutters connect.
6. Encodes the GIF with ffmpeg at the painted size (one palette, frame
   diffing, no scaling), then optimizes it with `gifsicle -O3`. Do not use lossy optimizers
   (`gifsicle --lossy`, ImageOptim with lossy minification on): they leave
   stray pixels around the text.

## CI

`.github/workflows/demo.yml` runs the same script on Ubuntu, with the Rex
binary from the stable channel and Envy Code R checked against the Homebrew
cask checksum. Pull requests upload the GIF and the frames as the `demo`
artifact; `main` deploys the GIF to Pages. The frames from CI match the local
ones byte for byte. The GIF bytes differ a little, because Ubuntu has another
cairo and FreeType.

## Features the demo shows

Keep this list and `STORY` in step:

1. The files list with status letters, including an untracked (`?`) file.
2. A syntax-highlighted diff with old and new line numbers and hunk headers.
3. Moving into the diff (`l`) and down the lines (`j`).
4. Selecting a range of lines (`v`, `j`) and commenting on it (`c`). The
   popup shows the selected lines and the text as it is typed.
5. The saved comment shown inline under its lines, and the comment count in
   the header and the files list.
6. The next file (`]`), and a comment on a single line.
7. A general comment (`C`).
8. Jumping between comments (`n`).
9. The help screen (`?`).
10. The submit prompt (`S`), answered with `n`. The demo never sends.

Not shown yet: branch changes (`b`, which needs a feature branch with a
commit in `build_repo`), deleting and undoing a comment (`dd`, `u`), and the
mouse.

## Change the demo

- Keys or a feature changed: edit `STORY` and the list above. A step has
  `keys` (single characters go through `rex send`, names such as `escape`
  through `rex send-key`), or `type` (typed 3 characters a frame), and
  `hold`, the seconds its last frame shows. `frames: :each` keeps a frame for
  each key, so movement is visible. `expect` is text that must be on the
  screen after the step.
- Line targets depend on the demo files. If you change `BASE_FILES` or
  `CHANGED_FILES`, count the `j` presses again. The `expect` checks fail when
  they drift.
- Size and look: a style in `STYLES` (`font`, `font_size`, `cell_width`,
  `line_height`, `scale`, `antialias`), and `COLS`, `ROWS`, `PADDING`,
  `TITLE_BAR`, `ANSI`. Each size times `scale` must be a whole number of
  pixels: `ScreenPainter` refuses others. `cell_width` must be the font's
  advance at `font_size`: 0.5 x `font_size` for Iosevka Term, and 7 px at
  13 px for Envy Code R.
- A new font: add it to `FONTS` with its cask and, for each face, the file,
  the family and the style that `fc-query` reports.

## Verify

Run with `DEMO_WORK`, then open some frames with Read: the first frame, each
saved comment, the help screen and the submit prompt. Check that:

- comments are on the lines that the comment text refers to,
- no row has gaps between background colors,
- no frame shows a user name, host name or home path,
- the GIF stays near 150 KB (`pixel`) or 700 KB (`smooth`). The script
  prints its size.

Then look at the GIF and update `claude-review/README.md` if the features
changed.
