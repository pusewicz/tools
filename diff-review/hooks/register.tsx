import { atom, read, update } from 'claude-code'
import type { EngineInterface, Register } from 'claude-code'

import type { Review } from '../types'

const review = atom({ plugin: 'diff-review', key: 'review' } as const, null, {
  shape: 'review-1',
})

async function watch($: EngineInterface, open: Review) {
  const waiter = $.process.spawn({ argv: ['rex', 'wait', open.block] })
  let step = await waiter.next()
  while (!step.done) step = await waiter.next()
  if (step.value.signal) return
  await update($, review, current => (current?.block === open.block ? null : current))
  if (!(await $.fs.exists(open.outbox))) return
  const text = await $.fs.read(open.outbox)
  await $.fs.remove(open.outbox)
  await $.prompt.submit({ text, asUser: true })
}

export const register: Register = on => {
  on('session.start', async ($, e, next) => {
    const started = await next(e)
    await $.command.register({
      name: 'diff-review',
      description: 'Open claude-review in a Rex split; its review comes back here',
      argumentHint: '[--branch] [REF]',
    })
    const open = await read($, review)
    if (open) void watch($, open)
    return started
  })

  on('command.run', { command: 'diff-review' }, async ($, e) => {
    const open = await read($, review)
    if (open) {
      await $.process.run(['rex', 'block', 'focus', open.block])
      return { text: `claude-review is already open in ${open.block}.` }
    }
    const block = await $.env.get('REX_BLOCK')
    if (!block) return { text: 'Run Claude Code in a Rex pane to use /diff-review.' }
    const env = await $.process.hookEnv()
    const outbox = `${env.CLAUDE_PLUGIN_DATA}/${env.CLAUDE_CODE_SESSION_ID}.md`
    if (await $.fs.exists(outbox)) await $.fs.remove(outbox)
    const argv = [
      'rex', 'split', '-b', block, '--split=right', '--ratio', '40',
      '-c', await $.session.cwd(), '--json',
      '--', 'claude-review', '--output', outbox,
      ...e.args.split(/\s+/).filter(Boolean),
    ]
    const created = await $.process.run(argv)
    if (created.exitCode !== 0) return { text: `rex split failed: ${created.stderr.trim()}` }
    const opened: Review = { block: JSON.parse(created.stdout).block_ids[0], outbox }
    await update($, review, () => opened)
    void watch($, opened)
    return { text: 'claude-review opened. Send the review with S there.' }
  })
}
