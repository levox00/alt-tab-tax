// File-only setup for an already verified release. Importing this module
// never runs a program or writes a file. The default operation is a preview.
import { createHash, randomUUID } from 'node:crypto'
import { lstat, mkdir, readFile, realpath, rename, rm, writeFile } from 'node:fs/promises'
import { dirname, isAbsolute, join, relative, resolve, sep } from 'node:path'
import { fileURLToPath } from 'node:url'

const bundle = dirname(fileURLToPath(import.meta.url))
const digest = text => createHash('sha256').update(text).digest('hex')
const read = async file => new TextDecoder('utf-8', { fatal: true, ignoreBOM: true }).decode(await readFile(file))

async function inspect(file) {
  try {
    const stat = await lstat(file)
    if (stat.isSymbolicLink()) throw Error('Refusing a symbolic link at ' + file)
    return stat
  } catch (e) {
    if (e.code === 'ENOENT') return null
    throw e
  }
}

// All target names below are fixed relative paths. Refuse linked parents
// including directory junctions inside a project.
async function target(root, file) {
  const parts = relative(root, file).split(sep)
  if (parts.includes('..') || isAbsolute(parts[0])) throw Error('Path outside selected scope')
  let path = root
  for (const part of parts) {
    path = join(path, part)
    const stat = await inspect(path)
    if (!stat) return null
    if (path === file) {
      if (!stat.isFile() || stat.nlink !== 1) throw Error('Expected a regular file at ' + path)
      return read(path)
    }
    if (!stat.isDirectory()) throw Error('Expected directory at ' + path)
  }
}

function managed(previous, body, config, remove) {
  const open = config ? '# taxfree:begin ' : '<!-- taxfree:begin '
  const close = config ? '# taxfree:end' : '<!-- taxfree:end -->'
  const text = previous ?? ''
  const start = text.indexOf(open)
  let prefix = text, suffix = '', created = previous === null
  if (start !== -1) {
    const first = text.indexOf('\n', start)
    const last = text.indexOf(close, first)
    const header = text.slice(start + open.length, first)
    const [checksum, origin] = header.split(' ')
    const old = text.slice(first + 1, last)
    if (first < 0 || last < first || text.indexOf(open, start + 1) !== -1 ||
        text.indexOf(close) !== text.lastIndexOf(close) || digest(old) !== checksum ||
        (start && text[start - 1] !== '\n')) {
      throw Error('Taxfree block modified or ambiguous. Merge by hand.')
    }
    created = origin === 'new'
    prefix = text.slice(0, Math.max(0, start - 1))
    suffix = text.slice(last + close.length)
    if (suffix && !suffix.startsWith('\n')) throw Error('Edited Taxfree marker')
    suffix = suffix.slice(1)
  } else if (text.includes(close)) {
    throw Error('Incomplete Taxfree block')
  }
  if (remove) {
    if (start === -1) return previous
    if (created && !prefix && !suffix) return null
    return prefix + (prefix && suffix ? '\n' : '') + suffix
  }
  if (config && /(?:mcp_servers["']?\s*\.\s*["']?taxfree\b|^\s*["']?taxfree["']?\s*=)/mi.test(prefix + suffix)) {
    throw Error('An existing Taxfree server is unmanaged. Preserve it and follow the manual merge instructions.')
  }
  const normalized = body.trimEnd() + '\n'
  const header = open + digest(normalized) + ' ' + (created ? 'new' : 'existing') + (config ? '' : ' -->')
  return prefix + (prefix ? '\n' : '') + header + '\n' + normalized + close + '\n' + suffix
}

async function replace(file, content) {
  if (content === null) return rm(file)
  await mkdir(dirname(file), { recursive: true })
  const tmp = file + '.' + randomUUID() + '.tmp'
  await writeFile(tmp, content, { flag: 'wx', mode: 0o600 })
  try { await rename(tmp, file) } finally { await rm(tmp, { force: true }) }
}

// The selected policy belongs to this scope's instructions. It never changes
// tool permissions, prompts on stdin or grants permission to bypass isolation.
const autoHeading = '**Taxfree mode · auto**'
const strictHeading = '**Taxfree mode · strict**'
function withMode(template, mode) {
  if (!template.includes(autoHeading)) throw Error('Missing Taxfree mode in bundled rules')
  if (mode === 'auto') return template
  return template
    .replace(autoHeading, strictHeading + '\n\nUse only Taxfree MCP run_quiet for unattended launches. If unavailable, stop and report it. No fallback or bypass requests.')
    .replace(/^- \*\*Auto only\.\*\* .*\r?\n/gm, '')
    .replace(/\n{3,}/g, '\n\n')
}

// For global scope, root is the selected CODEX_HOME itself. No traversal
// into child repositories, package downloads or automatic client restarts.
export async function setup({ scope, root, mode, apply = false, remove = false, executable } = {}) {
  if (!['global', 'project', 'directory'].includes(scope) || !isAbsolute(root ?? '')) {
    throw Error('Choose global, project or directory and supply an absolute existing root')
  }
  if (mode !== undefined && !['auto', 'strict'].includes(mode)) throw Error('Choose mode auto or strict')
  if (typeof apply !== 'boolean' || typeof remove !== 'boolean') throw Error('Expected boolean switches')
  if (!(await inspect(root))?.isDirectory()) throw Error('Expected an existing directory')
  root = await realpath(root)
  const global = scope === 'global'
  const config = global ? root : join(root, '.codex')
  const skill = join(global ? root : join(root, '.agents'), 'skills', 'alt-tab-tax')
  const binary = executable ?? join(bundle, process.platform === 'win32' ? 'taxfree.exe' : 'taxfree')
  if (!remove && (!isAbsolute(binary) || !((await inspect(binary))?.isFile()))) {
    throw Error('Use an absolute verified executable path')
  }
  const changes = []
  async function plan(file, content, type) {
    const before = await target(root, file)
    let after
    if (type === 'skill') {
      // The skill is a standalone file. Never replace a personal variant.
      const checksum = '\n<!-- taxfree:skill '
      if (before === content) return
      if (before !== null) {
        const index = before.lastIndexOf(checksum)
        if (index < 0 || before.slice(index) !== checksum + digest(before.slice(0, index)) + ' -->\n') {
          throw Error('Preserve the custom skill at ' + file + ' and merge manually.')
        }
      }
      after = remove ? null : content + checksum + digest(content) + ' -->\n'
    } else {
      if (type === 'rules' && before === content) return
      after = managed(before, content, type === 'config', remove)
    }
    if (before !== after) changes.push({ file, before, after })
  }
  const override = join(root, 'AGENTS.override.md')
  const rules = await target(root, override) !== null ? override : join(root, 'AGENTS.md')
  // Preserve strict mode during unattended upgrades, even if one of the
  // two files was removed. Never infer a downgrade from an omitted option.
  const currentRules = await target(root, rules)
  const currentSkill = await target(root, join(skill, 'SKILL.md'))
  mode ??= [currentRules, currentSkill].some(s => s?.includes(strictHeading)) ? 'strict' : 'auto'
  const bundledRules = await read(join(bundle, 'AGENTS.md'))
  if (!remove && mode === 'strict' && currentRules === bundledRules) {
    throw Error('Unmanaged Taxfree rules already exist. Merge the strict mode manually.')
  }
  await plan(rules, withMode(bundledRules, mode), 'rules')
  await plan(join(config, 'config.toml'), '[mcp_servers.taxfree]\ncommand = ' +
    JSON.stringify(binary) + '\nargs = ["--mcp"]\ntool_timeout_sec = 620', 'config')
  for (const name of ['SKILL.md', 'references/output.md']) {
    const content = await read(join(bundle, 'skills', 'alt-tab-tax', name))
    await plan(join(skill, name), name === 'SKILL.md' ? withMode(content, mode) : content, 'skill')
  }
  const result = { apply, remove, mode, paths: changes.map(c => c.file) }
  if (!apply || !changes.length) return result
  const existing = changes.filter(c => c.before !== null)
  if (existing.length) {
    const backup = join(config, '.taxfree-backups', randomUUID())
    await target(root, join(backup, '.gitignore'))
    await mkdir(backup, { recursive: true, mode: 0o700 })
    await writeFile(join(backup, '.gitignore'), '*\n', { flag: 'wx' })
    for (const c of existing) {
      const file = join(backup, relative(root, c.file))
      await mkdir(dirname(file), { recursive: true, mode: 0o700 })
      await writeFile(file, c.before, { flag: 'wx', mode: 0o600 })
    }
    result.backup = backup
  }
  const done = []
  try {
    for (const c of changes) {
      if (await target(root, c.file) !== c.before) throw Error('File changed during setup: ' + c.file)
      await replace(c.file, c.after)
      done.push(c)
    }
  } catch (error) {
    for (const c of done.reverse()) {
      if (await target(root, c.file) === c.after) await replace(c.file, c.before)
    }
    throw error
  }
  return result
}

export function parseArgs([scope, root, ...options]) {
  const values = { scope, root }
  for (let i = 0; i < options.length; i++) {
    const option = options[i]
    if (option === '--mode') {
      if (values.mode !== undefined || !['auto', 'strict'].includes(options[i + 1])) {
        throw Error('Specify --mode auto or --mode strict once')
      }
      values.mode = options[++i]
    } else if (option === '--apply') values.apply = true
    else if (option === '--remove') values.remove = true
    else throw Error('Unknown option ' + option)
  }
  return values
}

if (import.meta.main) console.log(await setup(parseArgs(process.argv.slice(2))))
