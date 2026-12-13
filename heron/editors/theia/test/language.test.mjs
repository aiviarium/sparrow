import { strict as assert } from 'node:assert'
import { createHash } from 'node:crypto'
import { mkdtempSync, readFileSync, rmSync, statSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { test } from 'node:test'
import JSZip from 'jszip'
import { languageManifest, pluginIds, unpackPlugin } from '../language.mjs'

test('both hosts activate the same languages without a second hub', () => {
  const pkg = languageManifest()
  assert.ok(pkg.browser && pkg.main)
  assert.deepEqual(pkg.extensionDependencies, ['ms-vscode.wasm-wasi-core'])
  assert.deepEqual(Object.keys(pkg.contributes).sort(), ['commands', 'grammars', 'languages'])
  const { languages, grammars, commands } = pkg.contributes
  assert.deepEqual(languages.flatMap(item => item.extensions), ['.spar', '.spar.md'])
  for (const { id } of languages) {
    assert.ok(grammars.some(grammar => grammar.language === id))
    assert.ok(pkg.activationEvents.includes('onLanguage:' + id))
  }
  assert.deepEqual(commands.map(item => item.command), ['heron.restartServer'])
  assert.ok(pkg.activationEvents.includes('onCommand:heron.restartServer'))
})

test('verify the WASI extension before extracting both workers and notices', async t => {
  const dir = mkdtempSync(join(tmpdir(), 'heron-test-'))
  t.after(() => rmSync(dir, { recursive: true, force: true }))
  const zip = new JSZip()
  zip.file('extension/package.json', JSON.stringify({ publisher: 'ms-vscode', name: 'wasm-wasi-core' }))
  const files = ['dist/desktop/mainWorker.js', 'dist/web/mainWorker.js', 'ThirdPartyNotices.txt']
  for (const file of files) zip.file('extension/' + file, file)
  zip.file('extension/helper.sh', '#!/bin/sh', { unixPermissions: 0o755 })
  const bytes = await zip.generateAsync({ type: 'nodebuffer', platform: 'UNIX' })
  await assert.rejects(unpackPlugin(dir, 'ms-vscode.wasm-wasi-core', bytes, 'invalid'), /SHA-256/)
  const checksum = createHash('sha256').update(bytes).digest('hex')
  await assert.rejects(unpackPlugin(dir, 'example.mismatch', bytes, checksum), /Expected extension/)
  await unpackPlugin(dir, 'ms-vscode.wasm-wasi-core', bytes, checksum + '\n')
  if (process.platform !== 'win32') assert.ok(statSync(join(dir, 'ms-vscode.wasm-wasi-core', 'helper.sh')).mode & 0o100)
  for (const file of files) assert.equal(readFileSync(join(dir, 'ms-vscode.wasm-wasi-core', file), 'utf8'), file)
})

test('both IDEs carry the grammars, only workspace carries Git and TypeScript servers', () => {
  const common = ['ms-vscode.wasm-wasi-core', 'vscode.javascript', 'vscode.typescript', 'vscode.json', 'vscode.markdown']
  assert.deepEqual(pluginIds(false), common)
  assert.deepEqual(pluginIds(true), [...common, 'vscode.git-base', 'vscode.git', 'vscode.typescript-language-features', 'ms-vscode.js-debug'])
})
