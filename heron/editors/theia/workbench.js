import { ViewContainer, ViewContainerIdentifier } from '@theia/core/lib/browser/view-container'
import './workbench.css'

export let container
export let shell
export async function start(services, applicationShell) {
  container = services
  shell = applicationShell
  // The gaps belong to the native split handles, including after layout restore.
  const vertical = shell.bottomPanel.parent
  vertical.spacing = 9
  const horizontal = vertical.parent
  horizontal.spacing = vertical.spacing
  horizontal.node.style.setProperty('--split-gap', horizontal.spacing + 'px')
  await import('./client.js')
}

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
  const local = container.createChild()
  local.bind(ViewContainerIdentifier).toConstantValue(options)
  local.bind(ViewContainer).to(Area).inSingletonScope()
  return local.get(ViewContainer)
}
