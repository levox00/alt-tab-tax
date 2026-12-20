// File-only scenarios in disposable scopes. No client or subprocess.
import assert from 'node:assert/strict'
import { mkdir, mkdtemp, readFile, readdir, realpath, rm, writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { tmpdir } from 'node:os'
import { parseArgs, setup } from '../setup.mjs'

for (const file of ['README.md', ...['de','es','fr','pt-BR','ja','ko','zh-CN'].map(l => 'docs/' + l + '.md')]) {
  const prompt = (await readFile(new URL('../' + file, import.meta.url), 'utf8')).split('```text\n')[1].split('```')[0]
  for (const token of ['1. ', '2. ', '3. ', '--mode auto', '--mode strict', 'run_quiet', 'focus-ok']) {
    assert(prompt.includes(token), file + ' missing ' + token)
  }
}

const tmp = await mkdtemp(join(tmpdir(), 'taxfree setup '))
const executable = join(tmp, 'binary with spaces')
const read = f => readFile(f, 'utf8')
try {
  await writeFile(executable, 'placeholder')
  assert.deepEqual(parseArgs(['project', tmp, '--apply', '--mode', 'strict']),
    {scope: 'project', root: tmp, mode: 'strict', apply: true})
  for (const bad of [[], ['off'], ['--apply'], ['auto', '--mode', 'strict']]) {
    assert.throws(() => parseArgs(['project', tmp, '--mode', ...bad]), /--mode/)
  }
  await assert.rejects(setup({scope:'project', root:tmp, executable, mode:'off', apply:true}), /mode/)
  assert.deepEqual(await readdir(tmp), ['binary with spaces'])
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
    assert.equal(preview.mode, 'auto')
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
    const rulesBefore = await read(instructions)
    const configBefore = await read(config)
    for (const text of [saved, rulesBefore]) {
      assert(text.includes('**Taxfree mode · auto**'))
      assert(text.includes('**Auto only.**'))
      assert(text.includes('without asking again'))
    }
    const strict = {...opts, executable: replacement, mode: 'strict'}
    const plan = await setup(strict)
    assert.equal(plan.mode,'strict')
    assert.equal(plan.paths.length,2)
    assert.equal(await read(instructions),rulesBefore)
    assert.equal(await read(skill),saved)
    await setup({...strict,apply:true})
    for (const text of [await read(skill), await read(instructions)]) {
      assert(text.includes('**Taxfree mode · strict**'))
      assert(text.includes('No fallback or bypass requests.'))
      assert(!text.includes('**Auto only.**'))
      assert(!text.includes('execFile'))
      assert(text.includes('without asking again'))
    }
    const upgrade = await setup({...apply, executable: replacement})
    assert.equal(upgrade.mode,'strict')
    assert.deepEqual(upgrade.paths,[])
    assert.equal(await read(config),configBefore)
    await setup({...strict, apply:true, mode:'auto'})
    assert.equal(await read(instructions),rulesBefore)
    assert.equal(await read(skill),saved)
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
  await setup({...opts,mode:'strict'})
  assert.equal((await setup(opts)).mode,'strict')
  await setup({ ...opts, remove: true })
  assert(!(await readdir(root)).includes('AGENTS.md'))
  await assert.rejects(read(join(root, '.codex', 'config.toml')), { code: 'ENOENT' })
  console.log('Setup OK: auto, strict, mode changes, CLI validation, preview, all three scopes, backup, repeat, update, conflict, remove')
} finally {
  await rm(tmp, { recursive: true, force: true })
}
