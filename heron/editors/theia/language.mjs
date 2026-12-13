// Bundle the language part of the VS Code extension for Theia's two plugin
// hosts. Its hub commands and views belong to the workbench here.
// sparrow.heron.tools.theia_languages.bundled, sparrow.heron.tools.theia_languages.plugins
import { build } from 'esbuild'
import JSZip from 'jszip'
import { execFileSync } from 'node:child_process'
import { createHash } from 'node:crypto'
import { copyFileSync, existsSync, mkdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { basename, dirname, join, resolve, sep } from 'node:path'
import { fileURLToPath } from 'node:url'

const vscode = fileURLToPath(new URL('../vscode/', import.meta.url))
const heron = join(vscode, '../..')

export function languageManifest() {
  const { publisher, version, engines, license, repository, categories, extensionDependencies, contributes } =
    JSON.parse(readFileSync(join(vscode, 'package.json'), 'utf8'))
  const { languages, grammars } = contributes
  // Preview requires a separately hosted webview origin.
  const commands = contributes.commands.filter(({ command }) => command === 'heron.restartServer')
  return {
    name: 'heron-language', displayName: 'Sparrow and Heron languages',
    publisher, version, engines, license, repository, categories, extensionDependencies,
    main: './dist/extension.js', browser: './dist/web.js',
    activationEvents: [
      ...languages.map(({ id }) => 'onLanguage:' + id),
      ...commands.map(({ command }) => 'onCommand:' + command),
    ],
    contributes: { languages, grammars, commands },
  }
}

async function download(url) {
  const response = await fetch(url, { signal: AbortSignal.timeout(60000) })
  if (!response.ok) throw new Error(`Open VSX returned ${response.status} for ${url}`)
  return response
}

export function pluginIds(workspace) {
  const { extensionDependencies } = languageManifest()
  const ids = [...extensionDependencies, 'vscode.javascript', 'vscode.typescript', 'vscode.json', 'vscode.markdown']
  if (workspace) ids.push('vscode.git-base', 'vscode.git', 'vscode.typescript-language-features', 'ms-vscode.js-debug')
  return ids
}

// Preserve licenses, notices, auxiliary workers and executable Git helpers.
// Verify the registry's checksum and extension identity before replacing files.
export async function unpackPlugin(directory, id, bytes, checksum) {
  if (createHash('sha256').update(bytes).digest('hex') !== checksum.trim()) {
    throw new Error(id + ' SHA-256 mismatch')
  }
  const archive = await JSZip.loadAsync(bytes)
  const manifest = await archive.file('extension/package.json').async('string')
  const pkg = JSON.parse(manifest)
  if (pkg.publisher + '.' + pkg.name !== id) throw new Error('Expected extension ' + id)
  if (!/^[\w-]+\.[\w-]+$/.test(id)) throw new Error('Invalid extension ID')
  const root = resolve(directory, id)
  rmSync(root, { force: true, recursive: true })
  for (const file of Object.values(archive.files)) {
    if (file.dir || file.name === 'extension/package.json' || !file.name.startsWith('extension/')) continue
    const dest = resolve(root, file.name.slice('extension/'.length))
    if (!dest.startsWith(root + sep)) throw new Error('Invalid VSIX path')
    mkdirSync(dirname(dest), { recursive: true })
    const mode = file.unixPermissions & 0o111 ? 0o755 : 0o644
    writeFileSync(dest, await file.async('nodebuffer'), { mode })
  }
  // An interrupted download or extraction must not count as a local install.
  mkdirSync(root, { recursive: true })
  writeFileSync(join(root, 'package.json'), manifest)
}

async function installPlugin(directory, id) {
  if (process.env.HERON_SKIP_DOWNLOADS === '1') {
    if (!existsSync(join(directory, id, 'package.json'))) throw new Error('Missing local extension ' + id)
    return
  }
  const url = 'https://open-vsx.org/api/' + id.replace('.', '/') + '/latest'
  const { files } = await (await download(url)).json()
  const [vsix, sha] = await Promise.all([download(files.download), download(files.sha256)])
  await unpackPlugin(directory, id, Buffer.from(await vsix.arrayBuffer()), await sha.text())
}

export async function languagePlugins(directory, workspace = false) {
  const pkg = languageManifest()
  const root = resolve(directory, pkg.publisher + '.' + pkg.name)
  mkdirSync(join(root, 'syntaxes'), { recursive: true })
  mkdirSync(join(root, 'dist'), { recursive: true })
  writeFileSync(join(root, 'package.json'), JSON.stringify(pkg, null, 2) + '\n')
  for (const path of ['LICENSE', 'language-configuration.json']) {
    copyFileSync(join(vscode, path), join(root, path))
  }
  for (const { path } of pkg.contributes.grammars) {
    copyFileSync(join(heron, 'grammar/textmate', basename(path)), join(root, path))
  }
  execFileSync('go', ['build', '-trimpath', '-ldflags=-s -w', '-o', join(root, 'dist/heron-lsp.wasm'), './cmd/heron-lsp'], {
    cwd: heron, env: { ...process.env, GOOS: 'wasip1', GOARCH: 'wasm' }, stdio: 'inherit',
  })
  const common = {
    absWorkingDir: vscode, entryPoints: ['src/web.ts'], target: 'es2022',
    bundle: true, format: 'cjs', external: ['vscode'], minify: true, legalComments: 'linked',
  }
  await Promise.all([
    build({ ...common, platform: 'browser', outfile: join(root, pkg.browser) }),
    build({ ...common, platform: 'node', outfile: join(root, pkg.main),
      alias: { 'vscode-languageclient/browser': 'vscode-languageclient/node' } }),
  ])
  for (const id of pluginIds(workspace)) await installPlugin(directory, id)
}

if (process.argv[1] && resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  await languagePlugins(process.argv[2] ?? 'dist/plugins', process.argv[3] === 'workspace')
}
