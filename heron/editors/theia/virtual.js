// Project folders belong to the current account and scope. The native
// workspace file, history and reload still belong to the local workspace.
// sparrow.heron.tools.virtual.roots
import { injectable } from '@theia/core/shared/inversify'
import { open } from '@theia/core/lib/browser/opener-service'
import { ApplicationShell } from '@theia/core/lib/browser/shell/application-shell'
import { ShellLayoutRestorer } from '@theia/core/lib/browser/shell/shell-layout-restorer'
import { MessageService, URI } from '@theia/core/lib/common'
import { DEFAULT_WINDOW_HASH } from '@theia/core/lib/common/window'
import { EditorManager } from '@theia/editor/lib/browser/editor-manager'
import { FileService } from '@theia/filesystem/lib/browser/file-service'
import { FileStat } from '@theia/filesystem/lib/common/files'
import { createFileNavigatorContainer } from '@theia/navigator/lib/browser/navigator-container'
import { FileNavigatorModel } from '@theia/navigator/lib/browser/navigator-model'
import { WorkspaceNode } from '@theia/navigator/lib/browser/navigator-tree'
import { FILE_NAVIGATOR_ID, FileNavigatorWidget } from '@theia/navigator/lib/browser/navigator-widget'
import { WorkspaceData, WorkspaceService } from '@theia/workspace/lib/browser/workspace-service'
import { ProjectFiles, projectFolders } from './virtual-files.js'

const projectFile = uri => uri?.scheme === 'sparrow'

export class ProjectWorkspaceService extends WorkspaceService {
  folders = []

  // The fragment is a hub route (possibly a one-use sign-in). Use Theia's
  // default, including the folder from the CLI, unless opening a chosen path.
  getDefaultWorkspaceUri() {
    if (location.hash === '#' + DEFAULT_WINDOW_HASH) {
      history.replaceState(history.state, '', location.pathname + location.search)
      return undefined
    }
    const path = new URL(location.href).searchParams.get('workspace')
    if (path === null) return this.server.getMostRecentlyUsedWorkspace()
    if (!path) return undefined
    return new URI().withScheme('file').withPath(path).toString()
  }

  setURLFragment(path) {
    const url = new URL(location.href)
    if (path) url.searchParams.set('workspace', path)
    else url.searchParams.delete('workspace')
    history.replaceState(history.state, '', url)
  }

  openNewWindow(path) {
    const url = new URL(location.href)
    url.hash = ''
    url.searchParams.set('workspace', path)
    this.windowService.openNewWindow(url.toString())
  }

  get opened() { return super.opened || this.folders.length > 0 }

  async setProjectFolders(folders) {
    if (folders.length === this.folders.length && folders.every(({ uri, label }, i) =>
      uri.isEqual(this.folders[i].uri) && label === this.folders[i].label)) return
    this.folders = folders
    await this.updateWorkspace()
  }

  async computeRoots() {
    const roots = (await super.computeRoots()).filter(root => !projectFile(root.resource))
    for (const { uri, label } of this.folders) {
      if (label) this.computedRootNames.set(WorkspaceData.normalizeFolderUri(uri.toString()), label)
      roots.push(FileStat.dir(uri))
    }
    return roots
  }

  writeWorkspaceFile(file, data) {
    const folders = data.folders.filter(folder => !projectFile(new URI(folder.path)))
    return super.writeWorkspaceFile(file, { ...data, folders })
  }
}
injectable()(ProjectWorkspaceService)

// Explorer hides the folder in a single-directory window. Show the real
// roots when project folders join it, without creating a workspace file.
class ProjectNavigator extends FileNavigatorModel {
  // A double-click can arrive while a single-click preview is still
  // fetching the file. Let Theia attach that editor before promoting it,
  // so its tab and the extension host keep the same widget id.
  previews = new Map()

  previewNode(node) {
    if (!projectFile(node.uri) || !node.fileStat?.isFile) return super.previewNode(node)
    if (this.previews.has(node.id)) return
    const preview = open(this.openerService, node.uri, { mode: 'reveal', preview: true })
      .catch(error => console.warn('Project file preview', error))
      .finally(() => this.previews.delete(node.id))
    this.previews.set(node.id, preview)
  }

  async doOpenNode(node) {
    const preview = this.previews.get(node.id)
    if (preview) {
      const widget = await preview
      if (!widget || widget.isDisposed) return
    }
    super.doOpenNode(node)
  }

  async createRoot() {
    const root = await super.createRoot()
    if (root?.name === WorkspaceNode.name && root.children.some(child => projectFile(child.uri))) {
      root.name = 'Folders'
      for (const child of root.children) child.visible = true
    }
    return root
  }

  async updateRoot() {
    await super.updateRoot()
    for (const child of this.root?.children ?? []) {
      if (!child.expanded && (child.visible === false || projectFile(child.uri))) void this.expandNode(child)
    }
  }
}
injectable()(ProjectNavigator)

// Layout restoration precedes sign-in. Keep only the address and editor
// identity, so even a custom editor's saved draft cannot cross accounts.
class ProjectLayout extends ShellLayoutRestorer {
  pending = []

  async convertToWidget(desc, context) {
    const { factoryId, options } = desc.constructionOptions ?? {}
    if (typeof options?.uri === 'string' && options.uri.startsWith('sparrow://')) {
      const { uri, kind, counter } = options
      const editor = { constructionOptions: { factoryId, options: { uri, kind, counter } } }
      this.pending.push({ editor, context, uri: new URI(uri) })
      return
    }
    // Let Explorer build from the current roots. A saved tree can contain
    // the previous account's project names and file paths.
    if (factoryId === FILE_NAVIGATOR_ID && desc.innerWidgetState?.includes?.('sparrow://')) {
      desc = { ...desc, innerWidgetState: undefined }
    }
    return super.convertToWidget(desc, context)
  }

  async reopen(shell, files, signal) {
    for (const { editor, context, uri } of this.pending.splice(0).reverse()) {
      if (signal.aborted) return
      if (uri.authority !== location.host || !await files.exists(uri)) continue
      if (signal.aborted) return
      const widget = await super.convertToWidget(editor, context)
      if (!widget) continue
      if (signal.aborted) { widget.dispose(); return }
      await shell.addWidget(widget, { area: 'main' })
      if (!location.hash && context.layout.activeWidgetId === widget.id) await shell.activateWidget(widget.id)
    }
  }
}
injectable()(ProjectLayout)

export function bindProjectWorkspace(rebind) {
  rebind(WorkspaceService).to(ProjectWorkspaceService).inSingletonScope()
  rebind(ShellLayoutRestorer).to(ProjectLayout).inSingletonScope()
  rebind(FileNavigatorWidget).toDynamicValue(({ container }) => {
    const navigator = createFileNavigatorContainer(container)
    navigator.rebind(FileNavigatorModel).to(ProjectNavigator).inSingletonScope()
    return navigator.get(FileNavigatorWidget)
  })
}

export function createVirtualWorkspace(container, env) {
  const workspace = container.get(WorkspaceService)
  const editors = container.get(EditorManager)
  const layout = container.get(ShellLayoutRestorer)
  const files = container.get(FileService)
  const dirty = uri => editors.all.some(widget => widget.getResourceUri()?.isEqual(uri) && widget.saveable.dirty)
  const provider = new ProjectFiles(env, location.host, dirty, text => container.get(MessageService).error(text))
  const registration = files.registerProvider('sparrow', provider)
  const select = selected => {
    if (env.model && layout.pending.length) {
      layout.reopen(container.get(ApplicationShell), files, provider.session.signal)
        .catch(error => console.warn('Restoring project files', error))
    }
    const folders = projectFolders(env.model, location.host, selected)
    workspace.setProjectFolders(folders).catch(error => console.error('Project folders', error))
  }
  const reset = () => {
    layout.pending.length = 0
    provider.reset()
    for (const widget of editors.all) if (projectFile(widget.getResourceUri())) widget.dispose()
    select()
  }
  return {
    select, reset,
    hasChanges: () => editors.all.some(widget => projectFile(widget.getResourceUri()) && widget.saveable.dirty),
    dispose() {
      reset()
      registration.dispose()
      provider.dispose()
    },
  }
}
