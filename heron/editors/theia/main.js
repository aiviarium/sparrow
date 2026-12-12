import '@theia/core/shared/reflect-metadata'
import { FrontendApplicationConfigProvider } from '@theia/core/lib/browser/frontend-application-config-provider'
FrontendApplicationConfigProvider.set({ applicationName: 'Sparrow', defaultTheme: 'dark' })
await import('./client.js')
