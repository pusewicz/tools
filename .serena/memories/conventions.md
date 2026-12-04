# Conventions

- No code comments at all (owner's rule). If a change invalidates an existing comment, prefix it with `// TODO-UPDATE-COMMENT: <reason>` + `// ---`.
- Go: imperative/procedural, single `package main` per tool, flat files by concern (app.go UI state/keys/render, diff.go parsing, repo.go git, review.go comments/drafts/message, rex.go Rex IO, highlight.go chroma, screen.go rendering helpers).
- Side effects injected via options structs (e.g. `AppOptions{Load, Send, Drafts, Highlighter, Now}`) so tests use fakes; UI tests drive a `harness` (helpers_test.go) with key names + `plain()` screen assertions; repo tests build real temp git repos with `cleanGitEnv()`.
- Git interaction always via `Repo.git(...)` (adds `-C root -c core.quotePath=false`); refs passed per call, not stored.
- Docs/README prose: ASD-STE100-ish short sentences.
- One-off scripts: Ruby (bundler/inline), not Python.
