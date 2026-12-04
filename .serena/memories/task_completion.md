# When a task is done

1. `rake` from repo root: gofmt check, `go vet`, `go test`, dev build, plus the mod's strict validate (type errors fail it; plain validate only warns) and tests. Fix any failure, even unrelated.
2. UI-visible change: also verify live in a Rex split (`mem:suggested_commands`).
3. Update tool README (keys table, usage line), help/status hints in app.go, and root README/`CLAUDE.md` when commands or install steps change.
4. Never commit/push unless asked.
