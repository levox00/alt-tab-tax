// node tests/mcp.mjs .\bin\taxfree.exe
import assert from 'node:assert/strict'
import { spawn } from 'node:child_process'
import { resolve } from 'node:path'
import { createInterface } from 'node:readline'

assert.equal(process.argv.length, 3, 'usage: node tests/mcp.mjs <taxfree.exe>')
const server = spawn(resolve(process.argv[2]), ['--mcp'], {
  shell: false,
  windowsHide: true,
  stdio: ['pipe', 'pipe', 'inherit'],
})
const closed = new Promise(resolve => server.once('close', resolve))
const watchdog = setTimeout(() => {
  console.error('MCP smoke test exceeded 20 seconds')
  server.kill()
}, 20_000)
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
async function run(source, exitCode, timeout_ms = 5000, truncated = false) {
  const result = await request('tools/call', {
    name: 'run_quiet',
    arguments: { program: process.execPath, args: ['-e', source], cwd, timeout_ms },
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

  const child = await run('console.log(process.cwd()); console.error("diagnostic")', 0)
  assert.equal(child.stdout.trimEnd().toLowerCase(), cwd.toLowerCase())
  assert.equal(child.stderr.trimEnd(), 'diagnostic')
  await run('process.exitCode = 17', 17)
  await run('setTimeout(() => {}, 30000)', 124, 300)
  const noisy = await run('process.stdout.write("x".repeat(1024 * 1024))', 0, 5000, true)
  assert.equal(noisy.stdout.length, 65536)

  server.stdin.end()
  assert.equal(await closed, 0, 'server failed to shut down cleanly on EOF')
  console.log('MCP OK: discovery, cwd, stdout, stderr, exit 17, timeout 124, shutdown')
} finally {
  clearTimeout(watchdog)
  if (server.exitCode === null) server.kill()
}
