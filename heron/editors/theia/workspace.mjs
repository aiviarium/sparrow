// One IDE per user in a dedicated workspace. Forward the loopback port
// through an authenticated tunnel. Only the Unix socket reaches Theia.
import { mkdtempSync, readFileSync, rmSync, statSync } from 'node:fs'
import { join, isAbsolute } from 'node:path'
import { serve } from './gateway.mjs'

const { IDE_TOKEN_FILE, IDE_WORKSPACE, SPARROW_HUB, PORT = '3100' } = process.env
if (!IDE_TOKEN_FILE || !isAbsolute(IDE_TOKEN_FILE)) throw new Error('Set IDE_TOKEN_FILE to a private token file')
const info = statSync(IDE_TOKEN_FILE)
if (!info.isFile() || info.uid !== process.getuid() || (info.mode & 0o077)) throw new Error('Use an owner-only token file')
const token = readFileSync(IDE_TOKEN_FILE, 'utf8').trim()
if (!/^[a-f0-9]{64}$/i.test(token)) throw new Error('Generate the workspace token with openssl rand -hex 32')
if (!IDE_WORKSPACE || !isAbsolute(IDE_WORKSPACE) || !statSync(IDE_WORKSPACE).isDirectory()) throw new Error('Set IDE_WORKSPACE to an absolute directory')
const hub = SPARROW_HUB && new URL(SPARROW_HUB)
if (hub && (!['http:', 'https:'].includes(hub.protocol) || hub.username || hub.password ||
  hub.pathname !== '/' || hub.search || hub.hash)) throw new Error('SPARROW_HUB must be an HTTP(S) origin')

const dir = mkdtempSync('/tmp/heron-ide-')
process.on('exit', () => rmSync(dir, { recursive: true, force: true }))
const socketPath = process.env.HERON_IDE_SOCKET = join(dir, 'server.sock')
const app = join(import.meta.dirname, 'dist/workspace')
const entry = join(app, 'lib/backend/main.js')
process.argv = [process.execPath, entry, IDE_WORKSPACE, '--plugins=local-dir:' + join(app, 'plugins')]
await import(entry)
if (await globalThis.serverAddress !== socketPath) throw new Error('Expected private IDE socket')
serve({ socketPath, token, hub }).listen(Number(PORT), '127.0.0.1')
