// The web extension host pulls in several server-backed packages transitively.
// Keep their API bindings for extensions while removing the workbench actions
// that require a backend. sparrow.heron.tools.theia_languages.browser_services
import { ContainerModule } from '@theia/core/shared/inversify'
import { FilterContribution } from '@theia/core/lib/common/contribution-filter'
import { FrontendOnlyServiceConnectionProvider, FrontendOnlyRpcProxyFactory } from '@theia/core/lib/browser-only/messaging/frontend-only-service-connection-provider'
import { CliPreferencesPath } from '@theia/preferences/lib/common/cli-preferences'
import { DebugPath } from '@theia/debug/lib/common/debug-service'
import { DebugFrontendApplicationContribution } from '@theia/debug/lib/browser/debug-frontend-application-contribution'
import { DebugPrefixConfiguration } from '@theia/debug/lib/browser/debug-prefix-configuration'
import { DebugConsoleContribution } from '@theia/debug/lib/browser/console/debug-console-contribution'
import { DisassemblyViewContribution } from '@theia/debug/lib/browser/disassembly-view/disassembly-view-contribution'
import { TaskFrontendContribution } from '@theia/task/lib/browser/task-frontend-contribution'
import { taskPath } from '@theia/task/lib/common/task-protocol'
import { TerminalFrontendContribution } from '@theia/terminal/lib/browser/terminal-frontend-contribution'
import { TerminalQuickOpenContribution } from '@theia/terminal/lib/browser/terminal-quick-open-service'
import { shellTerminalPath } from '@theia/terminal/lib/common/shell-terminal-protocol'
import { ScmContribution } from '@theia/scm/lib/browser/scm-contribution'
import { ScmHistoryGraphContribution } from '@theia/scm/lib/browser/scm-history-graph-contribution'
import { TestViewContribution } from '@theia/test/lib/browser/view/test-view-contribution'
import { TestResultViewContribution } from '@theia/test/lib/browser/view/test-result-view-contribution'
import { TestRunViewContribution } from '@theia/test/lib/browser/view/test-run-view-contribution'
import { TestOutputViewContribution } from '@theia/test/lib/browser/view/test-output-view-contribution'
import { McpFrontendApplicationContribution } from '@theia/ai-mcp/lib/browser/mcp-frontend-application-contribution'
import { MCPConfigurationCommandContribution } from '@theia/ai-mcp/lib/browser/mcp-configuration-command-contribution'
import { VSXExtensionsContribution } from '@theia/vsx-registry/lib/browser/vsx-extensions-contribution'
import { VSXExtensionsFilterContribution } from '@theia/vsx-registry/lib/browser/vsx-extensions-filter-contribution'

const workspaceOnly = [
  DebugFrontendApplicationContribution, DebugPrefixConfiguration, DebugConsoleContribution, DisassemblyViewContribution,
  TaskFrontendContribution, TerminalFrontendContribution, TerminalQuickOpenContribution,
  ScmContribution, ScmHistoryGraphContribution, TestViewContribution, TestResultViewContribution,
  TestRunViewContribution, TestOutputViewContribution, McpFrontendApplicationContribution,
  MCPConfigurationCommandContribution, VSXExtensionsContribution, VSXExtensionsFilterContribution,
]

// The editor and extension host enumerate backend capabilities even without
// a terminal, tasks or debuggers. Only answer those specific list requests.
// Theia still rejects unavailable operations.
const emptyLists = new Map([
  [CliPreferencesPath, ['getPreferences', 'getSessionPreferences']],
  [DebugPath, ['debugTypes', 'getDebuggersForLanguage']],
  [taskPath, ['getTasks', 'getRegisteredTaskTypes']],
  [shellTerminalPath, ['getEnvVarCollections']],
])

class BrowserProxy extends FrontendOnlyRpcProxyFactory {
  get(target, key, receiver) {
    if (emptyLists.get(this.path)?.includes(key)) return async () => []
    return super.get(target, key, receiver)
  }
}

class BrowserConnections extends FrontendOnlyServiceConnectionProvider {
  createProxy(path, target) {
    return emptyLists.has(path) ? new BrowserProxy(path, target).createProxy() : super.createProxy(path, target)
  }
}

export default new ContainerModule((bind, unbind, isBound, rebind) => {
  rebind(FrontendOnlyServiceConnectionProvider).to(BrowserConnections).inSingletonScope()
  bind(FilterContribution).toConstantValue({
    registerContributionFilters(registry) {
      registry.addFilters('*', [item => !workspaceOnly.some(type => item instanceof type)])
    },
  })
})
