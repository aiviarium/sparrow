// sparrow.heron.tools.theia.ide
import { ContainerModule, injectable } from '@theia/core/shared/inversify'
import { FrontendApplicationContribution } from '@theia/core/lib/browser/frontend-application-contribution'
import { BreadcrumbsService } from '@theia/core/lib/browser/breadcrumbs/breadcrumbs-service'
import { FilepathBreadcrumbType } from '@theia/filesystem/lib/browser/breadcrumbs/filepath-breadcrumbs-contribution'
import { OutlineBreadcrumbType } from '@theia/outline-view/lib/browser/outline-breadcrumbs-contribution'
import { ApplicationShellOptions } from '@theia/core/lib/browser/shell/application-shell'
import { TerminalFrontendContribution } from '@theia/terminal/lib/browser/terminal-frontend-contribution'
import { TerminalWidget } from '@theia/terminal/lib/browser/base/terminal-widget'
import { MonacoThemeRegistry } from '@theia/monaco/lib/browser/textmate/monaco-theme-registry'
import { workbenchColors } from './theme.js'
import { bindProjectWorkspace } from './virtual.js'
import { start } from './workbench.js'

// Apply the palette at registration, before the editor and native controls
// read their colours and the workbench writes them inline on the root.
class WorkbenchThemes extends MonacoThemeRegistry {
  setTheme(name, data) {
    const colors = workbenchColors(name)
    super.setTheme(name, colors ? { ...data, colors: { ...data.colors, ...colors } } : data)
  }
}
injectable()(WorkbenchThemes)

// sparrow.heron.tools.theia.editor_tabs
// Let Theia collapse the whole row. An array of outline nodes represents
// the picker for children, even when there is no selected symbol.
class EditorBreadcrumbs extends BreadcrumbsService {
  async getBreadcrumbs(uri) {
    const path = await super.getBreadcrumbs(uri)
    const addsContext = path.some(crumb => {
      if (crumb.type === FilepathBreadcrumbType) return !crumb.uri.isEqual(uri)
      if (crumb.type === OutlineBreadcrumbType) return !Array.isArray(crumb.node)
      return true
    })
    return addsContext ? path : []
  }
}
injectable()(EditorBreadcrumbs)

// The default terminal starts hidden behind Problems. Activating only the
// child leaves keyboard input in the editor on the first toggle.
class WorkspaceTerminals extends TerminalFrontendContribution {
  toggleTerminal() {
    if (!this.shell.isExpanded('bottom')) {
      const terminal = this.shell.getWidgets('bottom').find(widget => widget instanceof TerminalWidget)
      if (terminal) return this.shell.activateWidget(terminal.id)
    }
    return super.toggleTerminal()
  }
}
injectable()(WorkspaceTerminals)

export default new ContainerModule((bind, unbind, isBound, rebind) => {
  if (document.body.dataset.mode === 'workspace') {
    rebind(TerminalFrontendContribution).to(WorkspaceTerminals).inSingletonScope()
  }
  rebind(MonacoThemeRegistry).to(WorkbenchThemes).inSingletonScope()
  rebind(BreadcrumbsService).to(EditorBreadcrumbs).inSingletonScope()
  bindProjectWorkspace(rebind)
  const width = Math.min(380, Math.max(300, window.innerWidth * 0.255))
  rebind(ApplicationShellOptions).toConstantValue({
    leftPanel: { initialSizeRatio: Math.min(0.82, width / window.innerWidth) },
  })
  bind(FrontendApplicationContribution).toDynamicValue(({ container }) => ({
    onDidInitializeLayout: app => start(container, app.shell),
  })).inSingletonScope()
})
