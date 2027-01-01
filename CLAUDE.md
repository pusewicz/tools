# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Layout

A collection of small, independent tools, one per top-level folder:

- `claude-review`: a Go TUI to review changes and send line comments to
  Claude Code.
- `diff-review`: a Claude Code mod (a TypeScript hooks module) that adds
  `/diff-review`. It opens `claude-review --output FILE` in a Rex split and
  submits the file to the session that opened it.
- `screenshot-upload`: a Ruby script without gems that uploads files to
  Cloudflare R2 and prints Markdown links.

The `Rakefile` finds Go tools by `*/go.mod`, so a new Go tool folder gets the
Rake tasks automatically. `diff-review` and `screenshot-upload` have their own
namespaces, which the top-level `lint`, `test` and `install` tasks include.

## Commands

Run from the repository root:

- `rake`: lint, test and dev build for every tool (the default task). It
  needs the `claude` CLI for the mod.
- `rake lint` / `rake test`: what CI runs (`.github/workflows/ci.yml`). CI
  installs a pinned `@anthropic-ai/claude-code`; bump it on purpose, because
  the mod API is early access.
- `rake <tool>:test`, `rake <tool>:lint`, `rake <tool>:dev`: one Go tool
- `rake diff-review:lint`, `rake diff-review:test`: `claude plugin validate
  --strict` (type errors fail it) and `claude plugin test`
- `rake screenshot-upload:lint`, `rake screenshot-upload:test`: `ruby -wc` and
  Minitest against a local server
- `rake release`: stripped builds
- `rake install`: release binaries and a copy of `screenshot-upload` into
  `INSTALL_DIR` (default `~/.local/bin`), and a link from
  `$CLAUDE_CONFIG_DIR/skills/diff-review` (default `~/.claude`) to the mod
  folder, which Claude Code loads as `diff-review@skills-dir`. It also links
  `screenshot-upload/skill` into the `skills` folders of `$CLAUDE_CONFIG_DIR`
  and `$AGENTS_CONFIG_DIR` (default `~/.agents`). Set all three variables to
  scratch folders to test it.
- `rake -T`: all tasks

Builds go to `build/dev/` and `build/release/` with `CGO_ENABLED=0`. Go lint
is `gofmt -l` (fails on any unformatted file) plus `go vet`.

Single Go test, from inside the tool folder:

```sh
cd claude-review && go test -run TestName ./...
```

Each Go tool can have its own `CLAUDE.md` with its architecture. The mod
cannot: `claude plugin validate --strict` refuses a `CLAUDE.md` in a plugin
folder, so its notes are below.

## diff-review

`diff-review/hooks/register.tsx` is the whole module:

- `session.start` registers `/diff-review`, and waits again for a review that
  is still open (kept in `$.state`, so it survives a reload).
- `command.run` runs `rex split -- claude-review --output FILE` beside
  `REX_BLOCK`. `FILE` is `$CLAUDE_PLUGIN_DATA/$CLAUDE_CODE_SESSION_ID.md`.
- `watch` runs `rex wait` on the new pane. When claude-review exits on its
  own, it submits `FILE` with `$.prompt.submit({ asUser: true })`. A wait
  that a signal ends (the module unloaded) does nothing.

`diff-review/types/index.d.ts` declares the `$.state` value. It must not
import anything. Change the atom's `shape` tag when the `Review` fields change.

Tests in `diff-review/tests/` run with `claude plugin test`. Things that are
easy to get wrong:

- A stand-in for a `$` call answers `{ value }`. The `process.spawn` stand-in
  is an `async function*` that returns `{ value: { code, signal } }`. The
  `prompt.submit` stand-in returns `{ text }`.
- Work the mod leaves running in the background must finish inside the test:
  wait on a promise that a stand-in resolves.
- To seed `$.state`, answer `state.get` once, then call `next(e)`.
- `$.command.run` needs `origin` and `presentation`.

The mod needs a `claude-review` on `PATH` that supports `--output`.

## screenshot-upload

The script runs with `--disable=gems`, so it can use only the standard library.
Its agent skill is `screenshot-upload/skill/SKILL.md`: update it when the
options, limits or error messages change.

Tests set `SCREENSHOT_UPLOAD_CONFIG` and `SCREENSHOT_UPLOAD_SECRET_ACCESS_KEY`
and use an `http://127.0.0.1:PORT` endpoint. Never test with a real upload: it is
public.
