# diff-review mod

- Files: `.claude-plugin/plugin.json` (names `types`), `hooks/hooks.json` → `hooks/register.tsx`, `types/index.d.ts` (PluginState contract; must be self-contained — no imports, `Shaped` resolves inside `declare module 'claude-code'`), `tests/*.test.ts`.
- Install: symlink at `~/.claude/skills/diff-review` → working copy; Claude Code loads plugin folders there as `diff-review@skills-dir` (links are followed; `claude plugin details diff-review@skills-dir` confirms). A checkout without `diff-review/` leaves a dangling link and the mod silently stops loading.
- State `{plugin:'diff-review', key:'review'}` = `Shaped<Review|null>` via `atom(..., {shape:'review-1'})`; bump shape tag when `Review` fields change.
- Flow: `/diff-review [args]` → `rex split -b $REX_BLOCK ... -- claude-review --output $CLAUDE_PLUGIN_DATA/$CLAUDE_CODE_SESSION_ID.md args` → `watch()` spawns `rex wait <block>`; on exit (not signal) clears state, reads+removes outbox, `$.prompt.submit({text, asUser:true})`. `session.start` re-watches a stored review (reload survival). Spawn killed by unload ends with `signal` → do nothing.
- Depends on the installed `claude-review` supporting `--output`; a stale binary on PATH breaks the mod.
- Names `/review` and plugin names starting `claude-` are reserved.
- Test kit gotchas: `$` call stand-ins answer `{ value }`; spawn stand-in is `async function*` returning `{ value: { code, signal } }`; `prompt.submit` stand-in must return `{ text }`; background work must be awaited via a promise or it runs after module unload; seed `state.get` once then `next(e)` (else `update` retries forever); `$.command.run` in tests needs `origin` + `presentation`.
