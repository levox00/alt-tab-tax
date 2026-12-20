// Two independent calls, cancellation and ownership of jobs on client EOF.
// Only the disposable stdio server created here ever receives a signal.
import assert from 'node:assert/strict'
import { spawn } from 'node:child_process'
import { once } from 'node:events'
import { mkdtemp, readFile, rm } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import { join, resolve } from 'node:path'
import { createInterface } from 'node:readline'
import { setTimeout as sleep } from 'node:timers/promises'

const scratch = await mkdtemp(join(tmpdir(), 'taxfree jobs '))
const server = spawn(resolve(process.argv[2]), ['--mcp'], {
  windowsHide: true, stdio: ['pipe', 'pipe', 'inherit'],
})
const closed = once(server, 'close')
const lines = createInterface({input: server.stdout})[Symbol.asyncIterator]()
const timer = setTimeout(() => server.kill(), 30000)
function send(method, params, id) {
  server.stdin.write(JSON.stringify({jsonrpc:'2.0', method, params, id}) + '\n')
}
async function response(id) {
  const {value, done} = await lines.next()
  assert(!done, 'unexpected MCP EOF')
  const reply = JSON.parse(value)
  assert.equal(reply.id, id)
  assert(!reply.error && !reply.result.isError, value)
  return reply.result
}
function call(id, script, cwd) {
  send('tools/call', {name:'run_quiet', arguments:{
    program:process.execPath, args:['-e', script], cwd, timeout_ms:18000,
  }}, id)
}
async function slowCall(id) {
  const file = join(scratch, String(id))
  call(id, 'require("node:fs").writeFileSync('+JSON.stringify(file)+',String(process.pid));setTimeout(()=>{},15000)', scratch)
  for(let i=0;i<200;i++){
    const pid = Number(await readFile(file,'utf8').catch(()=>0))
    if (Number.isSafeInteger(pid) && pid>1) return pid
    await sleep(25)
  }
  assert.fail('child did not start')
}
async function verifyStopped(pid) {
  for(let i=0;i<200;i++){
    try { process.kill(pid, 0) }
    catch(e){ if(e.code==='ESRCH') return; throw e }
    await sleep(25)
  }
  assert.fail('test process outlived its job')
}
try {
  send('initialize',{protocolVersion:'2025-11-25', capabilities:{}, clientInfo:{name:'jobs',version:'1'}},1)
  await response(1)
  send('notifications/initialized',{})
  const slow = await slowCall(2)
  call(3, 'console.log(process.cwd())', resolve('tests'))
  const data = (await response(3)).structuredContent
  assert.equal(data.exit_code,0)
  assert.equal(data.stdout.trim().toLowerCase(),resolve('tests').toLowerCase())
  send('notifications/cancelled',{requestId:2})
  await verifyStopped(slow)
  send('ping',{},4)
  await response(4)
  const running = await slowCall(5)
  server.stdin.end()
  assert.equal((await closed)[0],0)
  await verifyStopped(running)
  console.log('Lifecycle OK: independent cwd, parallel jobs, explicit cancellation, EOF cleanup')
} finally {
  clearTimeout(timer)
  if (server.exitCode===null) server.kill()
  await rm(scratch,{recursive:true,force:true})
}
