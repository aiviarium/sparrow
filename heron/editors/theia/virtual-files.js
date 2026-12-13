// Adapt sparrow.files by method id. Authentication, bytes and streaming use
// exactly the same transport as the hub views. sparrow.heron.tools.virtual.editing
import { Disposable, Emitter, Event, URI } from '@theia/core/lib/common/index.js'
import { match } from '@theia/core/lib/common/glob.js'
import {
  createFileSystemProviderError as failure, FileChangeType, FilePermission, FileType,
  FileSystemProviderCapabilities as Capability, FileSystemProviderErrorCode as Code,
} from '@theia/filesystem/lib/common/files.js'
import { namedFacet, toBase64, valueAt } from '../../../go/cmd/sparrow/shell/view.js'

const nameOK = name => typeof name === 'string' && name && name !== '.' && name !== '..' && !/[\0/]/.test(name)
const pathOK = path => typeof path === 'string' && (path === '/' || (path.startsWith('/') && path.slice(1).split('/').every(nameOK)))
const isFiles = facet => facet?.iface === 'sparrow.files'
const fileUri = (host, facet, path) => new URI().withScheme('sparrow').withAuthority(host)
  .withPath('/' + encodeURIComponent(facet) + (path === '/' ? '' : path))

export function projectFolders(model, host, selected) {
  const { node, entry } = selected ?? {}
  const owner = model?.facets[node?.facet]
  if (!owner || !entry) return []
  const text = source => source?.value?.text ?? (entry.thing && source?.item &&
    valueAt(model, entry.thing.schema, entry.thing.value, source.item))
  const folders = new Map()
  for (const root of node.files ?? []) {
    const facet = root.facet === undefined ? owner.name : namedFacet(model, owner, text(root.facet))
    const path = root.path === undefined ? '/' : text(root.path)
    if (!isFiles(model.facets[facet]) || !pathOK(path)) continue
    const uri = fileUri(host, facet, path)
    folders.set(uri.toString(), { uri, label: root.label })
  }
  return [...folders.values()]
}

const changeTypes = { changed: FileChangeType.UPDATED, created: FileChangeType.ADDED, deleted: FileChangeType.DELETED }
const fileType = stat => (stat.type === 'directory' ? FileType.Directory : FileType.File) | (stat.link ? FileType.SymbolicLink : 0)

function providerError(error, id) {
  const code = error.problem?.code
  if (code === 'aborted' && id === 3) return failure('The file has changed. Save a copy before reopening it.', Code.Unknown)
  const kind = {
    not_found: Code.FileNotFound, already_exists: Code.FileExists, permission_denied: Code.NoPermissions,
    unauthenticated: Code.NoPermissions, unavailable: Code.Unavailable,
    failed_precondition: id === 1 ? Code.FileNotADirectory : id === 2 || id === 3 ? Code.FileIsADirectory : undefined,
  }[code]
  return failure(error.message, kind ?? Code.Unknown)
}

export class ProjectFiles {
  capabilities = Capability.FileReadWrite | Capability.PathCaseSensitive
  onDidChangeCapabilities = Event.None
  changed = new Emitter()
  onDidChangeFile = this.changed.event
  watchError = new Emitter()
  onFileWatchError = this.watchError.event
  session = new AbortController()
  revisions = new Map()

  constructor(env, host, dirty, notify) {
    this.env = env
    this.host = host
    this.dirty = dirty
    this.notify = notify
  }

  reset() {
    this.session.abort()
    this.session = new AbortController()
    this.revisions.clear()
  }

  dispose() {
    this.session.abort()
    this.revisions.clear()
    this.changed.dispose()
    this.watchError.dispose()
  }

  // One path component identifies the entire facet. A link that appears
  // later cannot take over a directory of an already open local file.
  address(uri) {
    const path = uri.path.toString()
    if (uri.scheme !== 'sparrow' || uri.authority !== this.host || !pathOK(path)) {
      throw failure('Invalid project file address.', Code.FileNotFound)
    }
    const facets = this.env.model?.facets
    if (!facets) throw failure('Sign in before opening a project file.', Code.NoPermissions)
    const [segment, ...parts] = path.slice(1).split('/')
    let name
    try { name = decodeURIComponent(segment) } catch { throw failure('Invalid file service.', Code.FileNotFound) }
    const facet = facets[name]
    if (isFiles(facet)) return { facet, path: '/' + parts.join('/'), session: this.session.signal }
    throw failure('Project files unavailable.', Code.FileNotFound)
  }

  async call({ facet, path, session }, id, input = { path }, signal = session) {
    const method = facet.methods[id]
    if (!method || this.env.model?.facets[facet.name] !== facet) throw failure('Project files unavailable.', Code.NoPermissions)
    signal.throwIfAborted()
    try {
      const result = await this.env.call(method, input, signal, id === 7)
      signal.throwIfAborted()
      return result
    } catch (error) {
      throw providerError(error, id)
    }
  }

  async stat(uri) {
    const stat = await this.call(this.address(uri), 0)
    const mtime = Date.parse(stat.modified) || 0
    return {
      type: fileType(stat), size: Number(stat.size), mtime, ctime: Date.parse(stat.created) || mtime,
      permissions: stat.readonly ? FilePermission.Readonly : undefined,
    }
  }

  async readdir(uri) {
    const entries = await this.call(this.address(uri), 1)
    return entries.filter(e => nameOK(e.name)).map(e => [e.name, fileType(e)])
  }

  // A stat, a preview, or a read for comparison while the editor is dirty
  // cannot advance the precondition of a save.
  async readFile(uri) {
    const at = this.address(uri)
    const key = uri.toString()
    const previous = this.revisions.get(key)
    const protect = this.dirty(uri)
    const { revision } = await this.call(at, 0)
    const { bytes } = await this.call(at, 2)
    if (revision && revision !== (await this.call(at, 0)).revision) {
      throw failure('The file changed during the read. Open it again.', Code.Unknown)
    }
    at.session.throwIfAborted()
    if (!protect && !this.dirty(uri) && this.revisions.get(key) === previous) this.remember(key, revision)
    return bytes
  }

  remember(key, revision) {
    if (revision) this.revisions.set(key, revision)
    else this.revisions.delete(key)
  }

  async writeFile(uri, bytes, options) {
    const at = this.address(uri)
    try {
      await this.save(uri, at, bytes, options)
    } catch (error) {
      if (!at.session.aborted) this.notify?.('Could not save ' + uri.path.base + '. ' + error.message)
      throw error
    }
  }

  async save(uri, at, bytes, { create, overwrite }) {
    const key = uri.toString()
    const revision = overwrite ? this.revisions.get(key) : undefined
    if (overwrite && !revision && this.dirty(uri) && (await this.call(at, 0)).revision) {
      throw failure('The original revision is unknown. Use Save As to keep a copy.', Code.Unknown)
    }
    const result = await this.call(at, 3, { path: at.path, create, overwrite, data: toBase64(bytes), revision })
    at.session.throwIfAborted()
    this.remember(key, result.revision)
  }

  async mkdir(uri) {
    await this.call(this.address(uri), 4)
  }

  async delete(uri, { recursive }) {
    const at = this.address(uri)
    await this.call(at, 5, { path: at.path, recursive })
    at.session.throwIfAborted()
    this.moveRevisions(uri.toString())
  }

  async rename(from, to, { overwrite }) {
    const src = this.address(from)
    const dst = this.address(to)
    if (src.facet !== dst.facet) throw failure('Move files within the same file service.', Code.NoPermissions)
    await this.call(src, 6, { from: src.path, to: dst.path, overwrite })
    src.session.throwIfAborted()
    this.moveRevisions(from.toString(), to.toString())
  }

  moveRevisions(from, to) {
    for (const [file, revision] of [...this.revisions]) {
      if (file !== from && !file.startsWith(from + '/')) continue
      this.revisions.delete(file)
      if (to) this.revisions.set(to + file.slice(from.length), revision)
    }
  }

  watch(uri, options) {
    const controller = new AbortController()
    const signal = AbortSignal.any([controller.signal, this.session.signal])
    this.follow(uri, options, signal).catch(error => {
      if (!signal.aborted && error.code !== Code.FileNotFound && error.code !== Code.NoPermissions) this.watchError.fire()
    })
    return Disposable.create(() => controller.abort())
  }

  async follow(uri, { recursive, excludes = [] }, signal) {
    const at = this.address(uri)
    const changes = await this.call(at, 7, { path: at.path, recursive }, signal)
    for await (const { path, kind } of changes) {
      if (signal.aborted) return
      if (!pathOK(path) || !Object.hasOwn(changeTypes, kind)) continue
      const resource = fileUri(this.host, at.facet.name, path)
      if (!uri.isEqualOrParent(resource)) continue
      const relative = uri.relative(resource)?.toString() ?? ''
      if (!excludes.some(glob => match(glob, relative))) this.changed.fire([{ type: changeTypes[kind], resource }])
    }
    if (!signal.aborted) this.watchError.fire()
  }
}
