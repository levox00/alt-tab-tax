// From a clean checkout after "cargo build --locked --release".
// node scripts/package.mjs <rustc --print sysroot>
import assert from 'node:assert/strict'
import {execFileSync} from 'node:child_process'
import {createHash} from 'node:crypto'
import {copyFile, mkdir, mkdtemp, readFile, realpath, rm} from 'node:fs/promises'
import {tmpdir} from 'node:os'
import {dirname, join, resolve} from 'node:path'
import {pathToFileURL} from 'node:url'

const win = process.platform === 'win32'
const os = {win32:'windows', darwin:'macos', linux:'linux'}[process.platform]
assert(os && ['arm64','x64'].includes(process.arch) && (!win || process.arch === 'x64'))
const platform = os + '-' + process.arch
const exe = win ? 'taxfree.exe' : 'taxfree'
const tar = win ? join(process.env.SystemRoot,'System32','tar.exe') : '/usr/bin/tar'
const archive = resolve('target', 'alt-tab-tax-' + platform + (win ? '.zip' : '.tar.gz'))
// Node resolves imported modules to physical paths. Compare the installer
// output on the same basis when macOS exposes /private/var under /var.
const scratch = await realpath(await mkdtemp(join(tmpdir(), 'taxfree bundle ')))
const stage = join(scratch, 'stage')
const unpacked = join(scratch, 'unpacked')
const project = join(scratch, 'demo project')
const run = (program, args, cwd) => execFileSync(program, args, {
  cwd, timeout: 90000, windowsHide:true, shell:false, encoding:'utf8', stdio:['ignore','pipe','pipe'],
})
try {
  const files = [
    'README.md', 'AGENTS.md', 'setup.mjs', 'THIRD_PARTY_NOTICES.txt',
    'skills/alt-tab-tax/SKILL.md', 'skills/alt-tab-tax/references/output.md',
    'docs/banner.svg', 'docs/development.md',
    ...['de','es','fr','ja','ko','pt-BR','zh-CN'].map(locale => 'docs/' + locale + '.md'),
  ]
  for (const file of files) {
    await mkdir(dirname(join(stage, file)), {recursive:true})
    await copyFile(file, join(stage, file))
  }
  const notices = 'COPYRIGHT-library.html'
  await copyFile(join(process.argv[2], 'share', 'doc', 'rust', notices), join(stage, notices))
  await copyFile(join('target', 'release', exe), join(stage, exe))
  const entries = [exe, notices, ...files]
  run(tar, [...(win ? ['-a','-cf'] : ['-czf']), archive, ...entries], stage)
  await mkdir(unpacked)
  run(tar, ['-xf', archive], unpacked)
  for (const file of entries) {
    assert((await readFile(join(stage,file))).equals(await readFile(join(unpacked,file))), file)
  }

  const program = join(unpacked,exe)
  const version = (await readFile('Cargo.toml','utf8')).match(/^version = "([^"]+)"/m)[1]
  assert.equal(run(program,['--version'],unpacked).trim(),'taxfree ' + version)
  const doctor = JSON.parse(run(program,['--doctor'],unpacked))
  assert.equal(doctor.version,version)
  assert.equal(doctor.launcher,'available')
  assert.equal(doctor.platform, (win ? 'windows' : process.platform) + '/' + (process.arch==='x64'?'amd64':'arm64'))
  const check = run(program,['--check-quiet'],unpacked)
  assert.match(check, win ? /private_desktop=true input_desktop_separate=true console_handle=0/ : /session=private display=detached runtime=private/)

  const {setup} = await import(pathToFileURL(join(unpacked,'setup.mjs')))
  await mkdir(project)
  const opts = {scope:'project',root:project,mode:'strict'}
  assert.equal((await setup(opts)).paths.length,4)
  assert.equal((await setup({...opts,apply:true})).paths.length,4)
  const config = await readFile(join(project,'.codex','config.toml'),'utf8')
  const commands = [...config.matchAll(/^command = (.+)$/gm)]
  assert.equal(commands.length,1)
  const configured = JSON.parse(commands[0][1])
  assert.equal(configured,program)
  assert(config.includes('args = ["--mcp"]'))
  const update = await setup({scope:'project',root:project})
  assert.equal(update.mode,'strict')
  assert.equal(update.paths.length,0)
  assert((await readFile(join(project,'AGENTS.md'),'utf8')).includes('No fallback or bypass requests.'))
  process.stdout.write(run(process.execPath,['tests/mcp.mjs',configured],process.cwd()))
  await setup({...opts,apply:true,remove:true})
  const digest = createHash('sha256').update(await readFile(archive)).digest('hex')
  console.log('Verified',platform,version,check.trim(),digest)
} finally {
  await rm(scratch,{recursive:true,force:true})
}
