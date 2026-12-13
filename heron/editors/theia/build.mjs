// Compose both IDEs from one extension. Theia generates the entry points,
// workers, browser-only services and the separate node backend.
import { execFileSync } from 'node:child_process'
import { existsSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { createRequire } from 'node:module'
import { resolve } from 'node:path'
import { languagePlugins } from './language.mjs'

const require = createRequire(import.meta.url)
const workspace = process.argv[2] === 'workspace'
const mode = workspace ? 'workspace' : 'browser'
const app = resolve('dist', mode)
const { name } = require('./package.json')
mkdirSync(app, { recursive: true })
writeFileSync(resolve(app, 'package.json'), JSON.stringify({
  private: true, name: 'heron-' + mode, version: '0.0.0',
  dependencies: { [name]: '*' },
  theiaPluginsDir: 'plugins',
  theia: {
    target: workspace ? 'browser' : 'browser-only',
    frontend: { config: {
      applicationName: 'Heron', defaultTheme: { light: 'light', dark: 'dark' },
      preferences: { 'editor.minimap.enabled': false, 'files.autoSave': 'off', 'problems.autoReveal': false },
    } },
  },
}, null, 2))

if (workspace && !existsSync(resolve(require.resolve('drivelist/package.json'), '../build/Release/drivelist.node'))) {
  // Bun skips untrusted install hooks. This one native binding is needed
  // only on the workspace host, and can build from source via node-gyp.
  execFileSync('npm', ['rebuild', 'drivelist'], { cwd: '../../..', stdio: 'inherit' })
}
await languagePlugins(resolve(app, 'plugins'), workspace)
execFileSync(process.execPath, [require.resolve('@theia/cli/bin/theia.js'), 'build'], {
  cwd: app, stdio: 'inherit',
})
// Share the hub's sign-in and styles. Scope element rules and generic class
// names such as .error to hub content, including its body-level overlays.
const frontend = resolve(app, 'lib/frontend')
const index = resolve(frontend, 'index.html')
const shellFile = file => readFileSync('../../../go/cmd/sparrow/shell/' + file, 'utf8')
const gate = shellFile('index.html').match(/<section id="gate"[^]*?<\/section>/)[0]
const styles = shellFile('style.css')
const start = styles.indexOf('*, *::before')
if (start < 0) throw new Error('Missing shell base rules')
// Scoped selectors match descendants. Keep the dialog, menu and gate
// inside the scope so the rules for their outer boxes also apply.
const scope = '.hub-overlays, .hub-toolbar, .hub-page, .hub-section, .hub-commands'
writeFileSync(resolve(frontend, 'hub.css'), styles.slice(0, start) + '@scope (' + scope + ') {\n' + styles.slice(start) + '\n}')
writeFileSync(index, readFileSync(index, 'utf8')
  .replace('<head>', '<head><link rel="icon" href="data:,"><link rel="stylesheet" href="./hub.css">')
  .replace('<html ', '<html data-signed="pending" ')
  .replace('<body>', '<body data-mode="' + mode + '">' + gate))
