import { expect, test } from 'claude-code/testing'

const OUTBOX = '/data/session-1.md'
const COMPOSER = { kind: 'composer' } as const
const SCREEN = { isFullscreen: false, columns: 120 }

test('opens claude-review beside this pane and submits the review it writes', async ($, on) => {
  const runs: string[][] = []
  let delivered: (text: string) => void = () => {}
  const submitted = new Promise<string>(resolve => (delivered = resolve))
  let written = false
  on('command.register', () => ({ value: { command: 'diff-review' } }))
  on('session.start', (_, e) => ({ cwd: e.cwd }))
  on('env.get', () => ({ value: 'block:claude' }))
  on('process.hookEnv', () => ({
    value: { CLAUDE_PLUGIN_DATA: '/data', CLAUDE_CODE_SESSION_ID: 'session-1' },
  }))
  on('session.cwd', () => ({ value: '/repo' }))
  on('process.run', (_, e) => {
    runs.push([...e.argv])
    return { value: { exitCode: 0, stdout: '{"block_ids":["block:review"]}', stderr: '', isStdoutTruncated: false, isStderrTruncated: false } }
  })
  on('process.spawn', async function* () {
    written = true
    return { value: { code: 0, signal: null } }
  })
  on('fs.exists', () => ({ value: written }))
  on('fs.read', () => ({ value: '2 comments' }))
  on('fs.remove', () => ({ value: undefined }))
  on('prompt.submit', (_, e) => {
    delivered(e.text)
    return { text: e.text }
  })

  await $.session.start({ cwd: '/repo', surface: 'terminal', isInteractive: true })
  const { text } = await $.command.run({ command: 'diff-review', args: '--branch', origin: COMPOSER, presentation: SCREEN })

  expect(text).toBe('claude-review opened. Send the review with S there.')
  expect(runs[0]).toEqual([
    'rex', 'split', '-b', 'block:claude', '--split=right', '--ratio', '40',
    '-c', '/repo', '--json', '--', 'claude-review', '--output', OUTBOX, '--branch',
  ])
  expect(await submitted).toBe('2 comments')
})

test('after a reload it waits again for the review that is open', async ($, on) => {
  let delivered: (text: string) => void = () => {}
  const submitted = new Promise<string>(resolve => (delivered = resolve))
  const waited: string[][] = []
  let seeded = false
  on('state.get', (_, e, next) => {
    if (seeded) return next(e)
    seeded = true
    return { value: { value: { shape: 'review-1', value: { block: 'block:review', outbox: OUTBOX } }, version: 1 } }
  })
  on('command.register', () => ({ value: { command: 'diff-review' } }))
  on('session.start', (_, e) => ({ cwd: e.cwd }))
  on('process.spawn', async function* (_, e) {
    waited.push([...e.argv])
    return { value: { code: 0, signal: null } }
  })
  on('fs.exists', () => ({ value: true }))
  on('fs.read', () => ({ value: 'kept review' }))
  on('fs.remove', () => ({ value: undefined }))
  on('prompt.submit', (_, e) => {
    delivered(e.text)
    return { text: e.text }
  })

  await $.session.start({ cwd: '/repo', surface: 'terminal', isInteractive: true })

  expect(await submitted).toBe('kept review')
  expect(waited).toEqual([['rex', 'wait', 'block:review']])
})

test('outside Rex it says so and opens nothing', async ($, on) => {
  const runs: string[][] = []
  on('state.get', () => ({ value: { value: undefined, version: 0 } }))
  on('env.get', () => ({ value: undefined }))
  on('process.run', (_, e) => {
    runs.push([...e.argv])
    return { value: { exitCode: 0, stdout: '', stderr: '', isStdoutTruncated: false, isStderrTruncated: false } }
  })

  const { text } = await $.command.run({ command: 'diff-review', args: '', origin: COMPOSER, presentation: SCREEN })

  expect(text).toBe('Run Claude Code in a Rex pane to use /diff-review.')
  expect(runs).toEqual([])
})
