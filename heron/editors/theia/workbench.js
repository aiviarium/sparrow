import keyboardModule from '@theia/core/lib/browser/keyboard/browser-keyboard-module'
import { Container } from '@theia/core/shared/inversify'
import { frontendApplicationModule } from '@theia/core/lib/browser/frontend-application-module'
import { loggerFrontendModule } from '@theia/core/lib/browser/logger-frontend-module'
import windowModule from '@theia/core/lib/browser/window/browser-window-module'
import menuModule from '@theia/core/lib/browser/menu/browser-menu-module'
import { IconThemeService } from '@theia/core/lib/browser/icon-theme-service'
import { Disposable } from '@theia/core/lib/common/disposable'
import { ApplicationShell, ApplicationShellOptions } from '@theia/core/lib/browser/shell/application-shell'
import { ViewContainer, ViewContainerIdentifier } from '@theia/core/lib/browser/view-container'
import { Widget } from '@theia/core/lib/browser/widgets'
import { ILoggerServer } from '@theia/core/lib/common/logger-protocol'
import { LocalConnectionProvider, RemoteConnectionProvider } from '@theia/core/lib/browser/messaging/service-connection-provider'
import { WebSocketConnectionProvider } from '@theia/core/lib/browser/messaging/ws-connection-provider'
import { PreferenceService, PreferenceScope, ValidPreferenceScopes } from '@theia/core/lib/common/preferences'
import './workbench.css'

const c = new Container()
c.load(frontendApplicationModule, windowModule, menuModule, keyboardModule, loggerFrontendModule)
c.rebind(ValidPreferenceScopes).toConstantValue([PreferenceScope.Default, PreferenceScope.Session])
c.rebind(ApplicationShellOptions).toConstantValue({ leftPanel: { initialSizeRatio: Math.max(0.20, Math.min(0.46, 325 / window.innerWidth)) } })
c.rebind(ILoggerServer).toConstantValue({
  async child() {}, async getLogLevel() { return 40 }, async log(name, level, msg) { console.warn(name, msg) }
})
// Sparrow is the only backend. Core services can register handlers locally.
const local = { createProxy(path, target) { return target } }
for (const key of [LocalConnectionProvider, RemoteConnectionProvider, WebSocketConnectionProvider]) c.bind(key).toConstantValue(local)
// Theia's fallback theme suppresses even the glyphs supplied on tab titles.
// This browser workbench has view icons only, no local file associations.
const themes = c.get(IconThemeService)
themes.register({ id: 'views', label: 'View icons', hasFileIcons: false, hasFolderIcons: false,
  activate: () => Disposable.NULL })
const preferences = c.get(PreferenceService)
void preferences.ready.then(() => preferences.set('workbench.iconTheme', 'views', PreferenceScope.Session))
export const shell = c.get(ApplicationShell)

Widget.attach(shell, document.body)
window.addEventListener('resize', () => shell.update())
// A scope can disappear between showing a part and Theia's next layout frame.
class Area extends ViewContainer {
  get enableAnimation() { return false }

  // A single section also needs its header for commands. Theia normally
  // merges its title into the area and hides that header.
  updateTitle() {
    super.updateTitle()
    const parts = this.getParts()
    if (parts.length === 1 && this.titleOptions) {
      this.title.label = this.titleOptions.label
      parts[0].showTitle()
    }
  }

  addSection(widget, options) {
    this.addWidget(widget, options)
    const part = this.getPartFor(widget)
    part.onCollapsed(collapsed => {
      if (collapsed) widget.fold()
      // SplitLayout remembers absolute heights, including a temporarily
      // stretched pane. Share the next split once, then allow manual resizing.
      this.containerLayout.setRelativeSizes(this.getParts().map(p => p.collapsed || p.isHidden ? 0 : 1))
    })
    return part
  }

  applyPendingPartSizes() {
    if (!this.isDisposed) super.applyPendingPartSizes()
  }
}

export function createContainer(options) {
  const local = c.createChild()
  local.bind(ViewContainerIdentifier).toConstantValue(options)
  local.bind(ViewContainer).to(Area).inSingletonScope()
  return local.get(ViewContainer)
}
