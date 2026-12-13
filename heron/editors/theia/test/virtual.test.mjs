import { test } from 'node:test'
import assert from 'node:assert/strict'
import { URI } from '@theia/core/lib/common/index.js'
import { FileChangeType, FilePermission, FileType, FileSystemProviderErrorCode as Code } from '@theia/filesystem/lib/common/files.js'
import { ProjectFiles, projectFolders } from '../virtual-files.js'
import { request } from '../../../../go/cmd/sparrow/shell/view.js'

const host = 'hub.example.test:8080'
const owner = 'branch/example.catalogue'
const files = 'branch/example.files'
const file = new URI('sparrow://' + host).withPath('/' + encodeURIComponent(files) + '/north/Read me.md')
const facet = { value: { text: 'example.files' } }
const paths = [{ facet, path: { item: [8] }, label: 'Field notes' }]
const selected = {
  node: { facet: owner, files: paths },
  entry: { thing: {
    schema: { type: 'object', properties: { dir: { type: 'string' } }, 'x-sparrow-tags': { dir: 8 } },
    value: { dir: '/north' },
  } },
}

function fixture(reply, dirty = () => false) {
  const calls = []
  const notices = []
  const methods = Array.from({ length: 8 }, (_, id) => ({ id, path: '/method/' + id, ...(id === 3 ? { upload: 'data' } : {}) }))
  const model = { facets: {
    [owner]: { name: owner }, [files]: { name: files, iface: 'sparrow.files', methods },
    other: { name: 'other', iface: 'sparrow.files', methods },
  } }
  const provider = new ProjectFiles({
    model, async call(method, input, signal, reopen) {
      calls.push({ method, input, signal, reopen })
      return reply(method.id, input)
    },
  }, host, dirty, text => notices.push(text))
  return { model, provider, calls, notices }
}

test('project roots use tagged values, visible file facets and the issuing link prefix', () => {
  const { model } = fixture()
  const roots = projectFolders(model, host, selected)
  assert.equal(roots.length, 1)
  assert.equal(roots[0].label, 'Field notes')
  assert.equal(roots[0].uri.toString(), file.parent.toString())
  assert.deepEqual(projectFolders(model, host, undefined), [])
  assert.deepEqual(projectFolders(model, host, { node: selected.node }), [])
  for (const dir of ['north', '/', '/north//child', '/..', '/north/.', '/a\0b', 5]) {
    const entry = { thing: { ...selected.entry.thing, value: { dir } } }
    assert.equal(projectFolders(model, host, { ...selected, entry }).length, dir === '/' ? 1 : 0)
  }
  delete model.facets[files]
  assert.deepEqual(projectFolders(model, host, selected), [])
})

test('directory entries, read-only metadata and host errors follow the files contract', async () => {
  const { provider, calls } = fixture(id => {
    if (id === 0) return { type: 'file', readonly: true, modified: '2025-01-02T03:04:05Z', size: '13' }
    if (id === 1) return [{ type: 'directory', name: 'photos' }, { type: 'file', name: 'a', link: true }, { name: '..' }]
    throw Object.assign(new Error('File missing'), { problem: { code: 'not_found' } })
  })
  const stat = await provider.stat(file)
  assert.equal(stat.permissions, FilePermission.Readonly)
  assert.equal(stat.size, 13)
  assert.equal(stat.mtime, Date.parse('2025-01-02T03:04:05Z'))
  assert.deepEqual(await provider.readdir(file.parent), [['photos', FileType.Directory], ['a', FileType.File | FileType.SymbolicLink]])
  assert.deepEqual(calls.map(c => c.input.path), ['/north/Read me.md', '/north'])
  await assert.rejects(provider.delete(file, { recursive: false }), { code: Code.FileNotFound })
  await assert.rejects(provider.stat(file.withAuthority('other.example.test')), { code: Code.FileNotFound })
  await assert.rejects(provider.rename(file, file.withPath('/other/a'), {}), { code: Code.NoPermissions })
  assert.equal(calls.length, 3)
})

test('a dirty file stays bound to its revision through comparison, conflict, rename and retry', async () => {
  let revision = 'original'
  let dirty = false
  let conflict = true
  const bytes = Uint8Array.of(0, 0xff, 5)
  const { model, provider, calls, notices } = fixture(id => {
    if (id === 0) return { revision }
    if (id === 2) return { bytes }
    if (id === 3 && conflict) throw Object.assign(new Error('Conflict'), { problem: { code: 'aborted' } })
    if (id === 3) return { revision: 'saved' }
  }, () => dirty)
  assert.deepEqual(await provider.readFile(file), bytes)
  dirty = true
  revision = 'changed elsewhere'
  await provider.stat(file)
  await provider.readFile(file)
  const options = { create: true, overwrite: true }
  await assert.rejects(provider.writeFile(file, bytes, options), /file has changed/)
  assert.match(notices[0], /Read me.md.*Save a copy/)
  conflict = false
  const moved = file.withPath('/' + encodeURIComponent(files) + '/south/Read me.md')
  await provider.rename(file.parent, moved.parent, { overwrite: false })
  await provider.writeFile(moved, bytes, options)
  await provider.writeFile(moved, bytes, options)
  const saves = calls.filter(c => c.method.id === 3)
  assert.deepEqual(saves.map(c => c.input.revision), ['original', 'original', 'saved'])
  const upload = request(model, saves[1].method, saves[1].input)
  assert.deepEqual(upload.body, bytes)
  assert.deepEqual(JSON.parse(new URL(upload.path, 'https://' + host).searchParams.get('input')),
    { ...options, path: '/south/Read me.md', revision: 'original' })
  provider.reset()
  await assert.rejects(provider.writeFile(moved, bytes, options), /original revision/)
})

test('an unstable read cannot establish a save revision', async () => {
  let revision = 0
  const { provider } = fixture(id => id === 0 ? { revision: String(++revision) } : { bytes: Uint8Array.of(5) })
  await assert.rejects(provider.readFile(file), /changed during the read/)
})

test('watch only forwards changes in scope and stops at disposal and sign-out', async () => {
  const { provider, calls } = fixture(async function* () {
    yield { path: '/north/private.tmp', kind: 'created' }
    yield { path: '/south/old', kind: 'deleted' }
    yield { path: '/north/Read me.md', kind: 'changed' }
  })
  let ended = 0
  provider.onFileWatchError(() => ended++)
  const changes = []
  provider.onDidChangeFile(events => changes.push(...events))
  const watch = provider.watch(file.parent, { recursive: true, excludes: ['**/*.tmp'] })
  await new Promise(resolve => setImmediate(resolve))
  assert.equal(changes.length, 1)
  assert.equal(changes[0].resource.toString(), file.toString())
  assert.equal(changes[0].type, FileChangeType.UPDATED)
  assert.equal(calls[0].reopen, true)
  assert.deepEqual(calls[0].input, { path: '/north', recursive: true })
  assert.equal(ended, 1)
  watch.dispose()
  assert.equal(calls[0].signal.aborted, true)
  provider.watch(file.parent, { recursive: true })
  provider.reset()
  assert.equal(calls[1].signal.aborted, true)
  await new Promise(resolve => setImmediate(resolve))
  assert.equal(changes.length, 1)
  assert.equal(ended, 1)
  provider.dispose()
})

test('sign-out cancels a read even if the outstanding response arrives later', async () => {
  let finish
  const { provider, calls } = fixture(() => new Promise(resolve => { finish = resolve }))
  const read = provider.readFile(file)
  provider.reset()
  finish({ revision: 'previous account' })
  await assert.rejects(read)
  assert.equal(calls.length, 1)
  assert.equal(calls[0].signal.aborted, true)
})

test('linking a facet never redirects an existing directory into it', () => {
  const { model, provider } = fixture()
  model.facets.branch = { name: 'branch', iface: 'sparrow.files' }
  const local = file.withPath('/branch/example.files/north/Read me.md')
  const remote = new URI(file.toString())
  assert.notEqual(local.toString(), remote.toString())
  assert.equal(provider.address(local).facet.name, 'branch')
  assert.equal(provider.address(local).path, '/example.files/north/Read me.md')
  assert.equal(provider.address(remote).facet.name, files)
  delete model.facets[files]
  assert.throws(() => provider.address(remote), { code: Code.FileNotFound })
})
