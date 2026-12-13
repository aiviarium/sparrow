// The generated module (scripts/shell-native) is the shell's one dependency: it must load with no import of its
// own, as a page does, and give the shell the two functions it opens its session with.
import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import test from 'node:test'

test('the native module imports nothing and exports what the shell uses', async () => {
  const source = await readFile(new URL('../native.js', import.meta.url), 'utf8')
  assert.doesNotMatch(source, /^\s*import\b/m)
  const native = await import('../native.js')
  assert.deepEqual(Object.keys(native).sort(), ['connectBrowserTransport', 'createHubConnection', 'openChannel'])
})
