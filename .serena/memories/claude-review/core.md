# claude-review

- Bases: `[]Base{Ref, Label}`; index 0 = REF (default HEAD), index 1 = branch base = `git merge-base HEAD <default>` (default branch: `origin/HEAD` → origin/main → origin/master → main → master). `b` cycles; `--branch` starts at 1. Branch base omitted (with `BaseNote` reason) when it equals REF's commit (`NoBranchChangesError`) or no default branch.
- Diff = `git diff <ref>` (working tree vs ref) + untracked files; never `A...B` (drops uncommitted work).
- Comment anchoring: `Key{Old, New}`. Match by New line when New>0 (working-tree numbers are base-independent); deleted rows (New=0) match only when `Comment.Base` equals current base Ref (empty Base = legacy, treated as same). Unmatched → shown detached at file top.
- Review message names current base; comments from another base get ` (against <label>)` in their heading.
- Highlighter cache keyed by (ref, path, old); `Reset()` on base switch.
- Drafts: `<git-dir>/claude-review.json` (per worktree, since `rev-parse --git-dir` is worktree-specific).
- Send: `--output FILE` → atomic write (temp+rename) then quit; else paste via `rex send` bracketed paste to `--target BLOCK` (verified alive via `rex block inspect`), `CLAUDE_REX_BLOCK`, or the single sibling pane.
- With `--output`, header ends with a badge (last 7 chars of the file name without extension = session UUID tail); hover shows full path on row 1. Hover needs `tea.MouseModeAllMotion`; hit test shared via `outputBadge()`. Badge hidden below ~30 columns.
