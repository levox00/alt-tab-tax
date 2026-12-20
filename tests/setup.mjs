// File-only scenarios in disposable scopes. No client or subprocess.
import assert from 'node:assert/strict'
import { mkdir, mkdtemp, readFile, readdir, realpath, rm, writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { tmpdir } from 'node:os'
import { setup } from '../setup.mjs'

const tmp = await mkdtemp(join(tmpdir(), 'taxfree setup '))
const executable = join(tmp, 'binary with spaces')
const read = f => readFile(f, 'utf8')
try {
  await writeFile(executable, 'placeholder')
  for (const scope of ['global', 'project', 'directory']) {
    const root = join(tmp, scope)
    const configDir = scope === 'global' ? root : join(root, '.codex')
    await mkdir(configDir, { recursive: true })
    const config = join(configDir, 'config.toml')
    const instructions = join(root, 'AGENTS.override.md')
    const original = 'Keep this rule.\r\n'
    const settings = '# personal\napproval_policy = "on-request"\n'
    await writeFile(instructions, original)
    await writeFile(config, settings)
    const opts = { scope, root, executable }
    const preview = await setup(opts)
    assert.equal(preview.paths.length, 4)
    assert.equal(await read(instructions), original)
    assert.equal(await read(config), settings)
    const apply = { ...opts, apply: true }
    const result = await setup(apply)
    assert.equal(await read(join(result.backup, 'AGENTS.override.md')), original)
    assert.equal(await read(join(result.backup, scope === 'global' ? '' : '.codex', 'config.toml')), settings)
    assert((await read(config)).startsWith(settings))
    assert((await read(config)).includes(JSON.stringify(executable)))
    assert.equal((await setup(apply)).paths.length, 0)
    const replacement = join(tmp, 'next')
    await writeFile(replacement, 'placeholder')
    // TMPDIR may be a symlink on macOS or use an 8.3 alias on Windows.
    const expected = await realpath(config)
    assert.deepEqual((await setup({ ...apply, executable: replacement })).paths, [expected])
    const skill = result.paths.find(p => p.endsWith('SKILL.md'))
    assert((await read(skill)).includes('name: alt-tab-tax'))
    const saved = await read(skill)
    await writeFile(skill, saved + 'my changes')
    await assert.rejects(setup({ ...apply, remove: true }), /custom skill/)
    await writeFile(skill, saved)
    const managed = await read(instructions)
    await writeFile(instructions, managed.replace('run_quiet', 'personal'))
    await assert.rejects(setup(apply), /modified/)
    await writeFile(instructions, managed)
    await setup({ ...apply, remove: true })
    assert.equal(await read(instructions), original)
    assert.equal(await read(config), settings)
    assert.equal((await setup({ ...apply, remove: true })).paths.length, 0)
    await writeFile(config, '[mcp_servers.taxfree]\ncommand = "mine"')
    await assert.rejects(setup(apply), /unmanaged/)
    assert.equal(await read(instructions), original)
  }
  const root = join(tmp, 'empty')
  await mkdir(root)
  const opts = { root, executable, scope: 'project', apply: true }
  await setup(opts)
  await setup({ ...opts, remove: true })
  assert(!(await readdir(root)).includes('AGENTS.md'))
  await assert.rejects(read(join(root, '.codex', 'config.toml')), { code: 'ENOENT' })
  console.log('Setup OK: preview, all three scopes, backup, repeat, update, conflict, remove')
} finally {
  await rm(tmp, { recursive: true, force: true })
}
