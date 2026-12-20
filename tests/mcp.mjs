// node tests/mcp.mjs <path to taxfree>
import assert from 'node:assert/strict'
import { spawn } from 'node:child_process'
import { mkdtemp, rm, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import { resolve } from 'node:path'
import { createInterface } from 'node:readline'

assert.equal(process.argv.length, 3, 'usage: node tests/mcp.mjs <taxfree>')
const server = spawn(resolve(process.argv[2]), ['--mcp'], {
  shell: false,
  windowsHide: true,
  stdio: ['pipe', 'pipe', 'inherit'],
})
const closed = new Promise(resolve => server.once('close', resolve))
const watchdog = setTimeout(() => {
  console.error('MCP smoke test exceeded 60 seconds')
  server.kill()
}, 60_000)
const lines = createInterface({ input: server.stdout })[Symbol.asyncIterator]()
let id = 0

function send(message) {
  server.stdin.write(JSON.stringify({ jsonrpc: '2.0', ...message }) + '\n')
}

async function request(method, params) {
  send({ method, params, id: ++id })
  for (;;) {
    const line = await lines.next()
    assert(!line.done, `server closed before replying to ${method}`)
    const reply = JSON.parse(line.value)
    assert.equal(reply.jsonrpc, '2.0')
    if (reply.method && reply.id === undefined) continue // notification
    assert.equal(reply.id, id)
    assert(!reply.error, JSON.stringify(reply.error))
    return reply.result
  }
}

// Use a different directory from the server so ignoring cwd fails the test.
const cwd = resolve('tests')
async function run(source, exitCode, timeout_ms = 5000, truncated = false, options = {}) {
  const result = await request('tools/call', {
    name: 'run_quiet',
    arguments: { program: process.execPath, args: ['-e', source], cwd, timeout_ms, ...options },
  })
  assert.equal(!!result.isError, exitCode !== 0)
  const output = result.structuredContent
  assert.deepEqual(JSON.parse(result.content[0].text), output)
  assert.equal(output.exit_code, exitCode, JSON.stringify(result.content))
  assert.equal(output.truncated, truncated)
  return output
}

try {
  const protocolVersion = '2025-11-25'
  const init = await request('initialize', {
    protocolVersion, capabilities: {}, clientInfo: { name: 'taxfree-smoke', version: '1' },
  })
  assert.equal(init.protocolVersion, protocolVersion)
  send({ method: 'notifications/initialized' })
  const { tools } = await request('tools/list', {})
  assert(tools.some(tool => tool.name === 'run_quiet'))

  const status = await request('tools/call', {name: 'taxfree_status', arguments: { cwd }})
  assert.equal(status.structuredContent.version, init.serverInfo.version)
  assert.equal(status.structuredContent.working_directory, 'available')
  assert.equal(status.structuredContent.launcher, 'available')

  const child = await run('console.log(process.cwd()); console.error("diagnostic")', 0)
  assert.equal(child.stdout.trimEnd().toLowerCase(), cwd.toLowerCase())
  assert.equal(child.stderr.trimEnd(), 'diagnostic')
  await run('process.exitCode = 17', 17)
  // A test failure is a command result. The same MCP session remains usable.
  const keyTest = key => "require('node:assert/strict').equal(({D:5})[" + JSON.stringify(key) + "],5)"
  const wrongKey = await run(keyTest('missing'),1)
  assert.match(wrongKey.stderr, /AssertionError/)
  await run(keyTest('D'),0)
  console.log('Same-session retest OK: assertion failed, corrected key passed')
  await run('setTimeout(() => {}, 30000)', 124, 300)
  const noisy = await run('process.stdout.write("x".repeat(1024 * 1024))', 0, 5000, true)
  assert.equal(noisy.stdout.length, 65536)

  assert(tools.some(tool => tool.name === 'read_output'))
  assert(!noisy.output_id)
  const log = `const run = 'PASS tests/quiet.js\\n'.repeat(5000)
    process.stdout.write(run + 'expected 19.99, received 24.99 🎮\\n' + run)
    process.stderr.write('warning: timeout\\n'.repeat(500))
    process.exitCode = 7`
  // Match a real CLI layout without downloading anything or invoking npm.
  const cliDir = await mkdtemp(resolve(tmpdir(), 'taxfree fixture '))
  try {
    const cli = resolve(cliDir, 'npm-cli.js')
    await writeFile(cli, log)
    const auto = await run('', 7, 10000, true, { args: [cli, 'test'] })
    assert.match(auto.stdout, /5000 routine lines/)
    assert.match(auto.stdout, /received 24\.99/)
    assert(!auto.output_id)
    const data = await run('', 7, 10000, true, { args: [cli, 'test', '--json'] })
    assert(data.stdout.startsWith('PASS tests/quiet.js'))
    assert(!data.stdout.includes('routine lines'))
  } finally {
    await rm(cliDir, { recursive: true, force: true })
  }
  const opts = { output_mode: 'smart', token_budget: 512, retain_output: true }
  const compact = await run(log, 7, 10000, true, opts)
  assert(compact.output_id)
  assert(compact.stdout_reduced && compact.stderr_reduced)
  assert.match(compact.stdout, /expected 19\.99, received 24\.99 🎮/)
  assert.match(compact.stderr, /499 more times/)
  assert(Buffer.byteLength(compact.stdout + compact.stderr) <= opts.token_budget)

  let offset = 0, text = ''
  for (;;) {
    const reply = await request('tools/call', {
      name: 'read_output',
      arguments: { output_id: compact.output_id, stream: 'stdout', offset, limit: 32767 },
    })
    assert(!reply.isError)
    const page = reply.structuredContent
    text += page.text
    if (page.eof) break
    assert(page.next_offset > offset)
    offset = page.next_offset
  }
  const successes = 'PASS tests/quiet.js\n'.repeat(5000)
  assert.equal(text, successes + 'expected 19.99, received 24.99 🎮\n' + successes)
  const again = await run(log, 7, 10000, true, { delta_from: compact.output_id })
  assert(again.delta && again.output_id !== compact.output_id)
  assert.equal(again.stdout, '[unchanged]\n')
  assert.equal(again.stderr, '[unchanged]\n')
  const mismatch = await request('tools/call', {
    name: 'run_quiet',
    arguments: { program: process.execPath, args: ['--version'], cwd, delta_from: compact.output_id },
  })
  assert(mismatch.isError)
  assert.match(mismatch.content[0].text, /same program/)
  const raw = await run(log, 7, 10000, true, { output_mode: 'raw' })
  assert.equal(raw.stdout, text.slice(0, 65536))
  assert.equal(raw.stderr, 'warning: timeout\n'.repeat(500))
  const huge = await run('process.stdout.write("x".repeat(4194305))', 0, 10000, true, {retain_output: true})
  assert(!huge.output_id)
  assert.match(huge.retention_error, /4 MiB/)
  console.log('Smart Output OK: compact error, UTF-8 paging, delta, raw, overflow')
  server.stdin.end()
  assert.equal(await closed, 0, 'server failed to shut down cleanly on EOF')
  console.log('MCP OK: discovery, cwd, stdout, stderr, exit 17, timeout 124, shutdown')
} finally {
  clearTimeout(watchdog)
  if (server.exitCode === null) server.kill()
}
