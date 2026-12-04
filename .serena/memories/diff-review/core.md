# diff-review mod

- Files: `.claude-plugin/plugin.json` (names `types`), `hooks/hooks.json` → `hooks/register.tsx`, `types/index.d.ts` (PluginState contract; must be self-contained — no imports, `Shaped` resolves inside `declare module 'claude-code'`), `tests/*.test.ts`.
- State `{plugin:'diff-review', key:'review'}` = `Shaped<Review|null>` via `atom(..., {shape:'review-1'})`; bump shape tag when `Review` fields change.
- Flow: `/diff-review [args]` → `rex split -b $REX_BLOCK ... -- claude-review --output $CLAUDE_PLUGIN_DATA/$CLAUDE_CODE_SESSION_ID.md args` → `watch()` spawns `rex wait <block>`; on exit (not signal) clears state, reads+removes outbox, `$.prompt.submit({text, asUser:true})`. `session.start` re-watches a stored review (reload survival). Spawn killed by unload ends with `signal` → do nothing.
- Names `/review` and plugin names starting `claude-` are reserved.
- Test kit gotchas: `$` call stand-ins answer `{ value }`; spawn stand-in is `async function*` returning `{ value: { code, signal } }`; `prompt.submit` stand-in must return `{ text }`; background work must be awaited via a promise or it runs after module unload; seed `state.get` once then `next(e)` (else `update` retries forever); `$.command.run` in tests needs `origin` + `presentation`.
