import { build } from 'esbuild'
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs'

const shell = '../../../go/cmd/sparrow/shell'
const dist = 'dist'
mkdirSync(dist, { recursive: true })
const index = readFileSync(shell + '/index.html', 'utf8')
  .replace(/<a class="skip".*<\/a>/, "")
  .replace(/<div id="app">[\s\S]*?<script /, "<script ")
  .replace("<title>", '<link rel="icon" href="data:,"><title>')
  .replace('<title>Sparrow</title>', '<title>Sparrow · Theia</title>')
  .replace('href="style.css"', 'href="main.css"')
  .replace('src="app.js"', 'src="main.js"')
writeFileSync(dist + '/index.html', index)
await build({
  entryPoints: ['main.js'], bundle: true, outdir: dist, format: 'esm', target: 'es2022',
  minify: !process.argv.includes('--debug'), legalComments: 'linked',
  define: { global: 'globalThis', 'process.env.NODE_ENV': '"production"' },
  loader: Object.fromEntries(['woff', 'woff2', 'ttf', 'otf', 'eot', 'svg', 'png', 'gif'].map(k => ['.' + k, 'file'])),
})
