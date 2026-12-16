// Native Linux and macOS integration tests. No window server required.
import assert from 'node:assert/strict'
import { spawn, spawnSync } from 'node:child_process'
import { once } from 'node:events'
import { existsSync, mkdtempSync, realpathSync, rmSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join, resolve } from 'node:path'
import { createInterface } from 'node:readline'

const launcher = resolve(process.argv[2])
const cwd = realpathSync(mkdtempSync(join(tmpdir(), 'taxfree test ')))
const env = {
  ...process.env, DISPLAY: ':987', XAUTHORITY: '/nonexistent',
  WAYLAND_DISPLAY: 'wayland-7', WAYLAND_SOCKET: '91', XDG_RUNTIME_DIR: cwd,
  XDG_ACTIVATION_TOKEN: 'active', DESKTOP_STARTUP_ID: 'parent',
  DBUS_SESSION_BUS_ADDRESS: 'unix:path=/missing', TAXFREE_TEST: '🎮',
}
function run(args, expected, input) {
  const result = spawnSync(launcher, args, { cwd, env, input, timeout: 15000 })
  assert.ifError(result.error)
  assert.equal(result.status, expected, result.stderr.toString())
  return result
}

// A descendant inherits stdout. The pipe only closes when the entire
// group exits. Exercise normal completion, timeout and a cancellation.
async function tree(mode) {
  const script = `
    const sub = require('node:child_process').spawn(process.execPath, ['-e',
      'console.log("ready");setTimeout(() => {}, 20000)'
    ], {stdio: 'inherit'})
    if (process.argv[1] === 'exit') process.stdin.once('data', () => process.exit(0))
  `
  const proc = spawn(launcher, ['--timeout', mode === 'timeout' ? '2s' : '12s',
    '--', process.execPath, '-e', script, mode], { cwd, env })
  const closed = once(proc, 'close')
  const lines = createInterface({input: proc.stdout})
  const watchdog = setTimeout(() => {
    proc.kill('SIGTERM')
    assert.fail('process group retained stdout after ' + mode)
  }, 10000)
  try {
    const [line] = await once(lines, 'line')
    assert.equal(line, 'ready')
    if (mode === 'exit') proc.stdin.end('release')
    if (mode === 'cancel') proc.kill('SIGTERM')
    const [code] = await closed
    assert.equal(code, {exit: 0, timeout: 124, cancel: 143}[mode])
  } finally {
    clearTimeout(watchdog)
  }
}

try {
  const args = ['', 'a b', '東京 🦊', '"a"', '$HOME', ';exit 7', '--timeout']
  const script = `
    const fs = require('node:fs')
    const dir = process.env.XDG_RUNTIME_DIR
    const report = {args: process.argv.slice(1), cwd:process.cwd(),
      marker:process.env.TAXFREE_TEST, dir, mode:fs.statSync(dir).mode & 0o777}
    console.error(JSON.stringify(report))
    fs.writeFileSync(1, fs.readFileSync(0))
    process.exitCode = 37
  `
  const input = Buffer.from([0,1,13,10,255,42])
  const {stdout, stderr} = run(['--', process.execPath, '-e', script, '--', ...args], 37, input)
  assert.deepEqual(stdout, input)
  const report = JSON.parse(stderr.toString())
  assert.deepEqual(report.args, args)
  assert.equal(report.cwd, cwd)
  assert.equal(report.marker, env.TAXFREE_TEST)
  assert.equal(report.mode, 0o700)
  assert.notEqual(report.dir, cwd)
  assert(!existsSync(report.dir))
  assert(existsSync(cwd))
  run(['--check'], 0)
  run(['--', '/missing-taxfree-command'], 125)
  run(['--timeout', '0', '--', '/bin/echo'], 2)
  run(['--', '/bin/sh', '-c', 'kill -TERM $$'], 143)
  for (const mode of ['timeout', 'cancel', 'exit']) await tree(mode)
  console.log('Unix OK: argv, binary pipes, session, environment, cleanup, timeout, cancellation')
} finally {
  rmSync(cwd, {recursive:true, force:true})
}
