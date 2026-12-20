// Window-free CLI tests. Run from the repository root.
import {spawnSync} from 'node:child_process'
import {join, resolve} from 'node:path'
import {mkdtempSync, rmSync, writeFileSync} from 'node:fs'
import {tmpdir} from 'node:os'
import assert from 'node:assert/strict'
const exe = resolve(process.argv[2])
function check(argv, expected, input, cwd) {
  const r = spawnSync(exe, argv, {timeout: 20000, input, cwd, windowsHide: true})
  assert.ifError(r.error)
  assert.equal(r.status, expected, r.stderr.toString())
  return r
}
const args = ['', 'one two', 'a "quoted" word', 'a\\b\\', 'x\\"y', '東京 🎮', '&|<>%!', '--timeout']
const bytes = Buffer.from([0,1,13,10,128,255,42])
const script = 'const fs=require("node:fs");fs.writeFileSync(1,fs.readFileSync(0));console.error(JSON.stringify(process.argv.slice(1)));process.exitCode=37'
const r = check(['--', process.execPath, '-e', script, '--', ...args],37,bytes)
assert.deepEqual(r.stdout,bytes)
assert.deepEqual(JSON.parse(r.stderr.toString()),args)
check(['--'],2)
check(['--timeout','25h','--',process.execPath],2)
check(['--timeout','0','--',process.execPath],2)
check(['--','missing-taxfree-test.exe'],125)
check(['--','script.cmd'],125)
assert.equal(check(['--','cmd.exe','/d','/s','/c','echo focus-ok'],0).stdout.toString().trim(),'focus-ok')
check(['--','cmd.exe','/c','echo unexpected'],125)
const scratch = mkdtempSync(join(tmpdir(), 'taxfree shell '))
try {
  writeFileSync(join(scratch, 'report status.cmd'), '@echo off\r\necho %~1\r\nexit /b 29\r\n')
  const cmd = check(['--','cmd.exe','/d','/s','/c','".\\report status.cmd" "focus intact"'],29,undefined,scratch)
  assert.equal(cmd.stdout.toString().trim(),'focus intact')
  const ps = check(['--', join(process.env.SystemRoot,'System32','WindowsPowerShell','v1.0','powershell.exe'),
    '-NoLogo','-NoProfile','-NonInteractive','-Command',
    "[Console]::OutputEncoding = [Text.UTF8Encoding]::new($false); Write-Output 'Grüße 東京 🎮'; exit 31"],31)
  assert.equal(ps.stdout.toString().trim(),'Grüße 東京 🎮')
} finally {
  rmSync(scratch,{recursive:true,force:true})
}
const tree = 'require("child_process").spawn(process.execPath,["-e","setTimeout(()=>{},30000)"],{stdio:"inherit"});console.log("ready");setTimeout(()=>{},30000)'
assert.match(check(['--timeout','2s','--',process.execPath,'-e',tree],124).stdout.toString(),/ready/)
console.log('Windows OK: argv, binary pipes, CMD, PowerShell, deadline and descendant cleanup')
