# When a task is done

1. `rake` from repo root (gofmt check, `go vet`, `go test`, dev build). Fix any lint/test failure, even unrelated.
2. If `diff-review/` changed: `rake diff-review:lint diff-review:test`; type-check with `tsc -p` against a tsconfig that includes the engine's `claude-code.d.ts` (path printed by the plugin-authoring skill) + `diff-review/{hooks,types,tests}`.
3. UI-visible change: also verify live in a Rex split (`mem:suggested_commands`).
4. Update tool README (keys table, usage line) and help/status hints in app.go.
5. Never commit/push unless asked.
