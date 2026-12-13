// The generated server must never have a second, unauthenticated TCP port.
// Theia passes its listen address to node:http, which accepts a local socket.
import { ContainerModule, injectable } from '@theia/core/shared/inversify'
import { ConnectionHandler, RpcConnectionHandler } from '@theia/core/lib/common/messaging'
import { streamPath, streamsFor } from './streams.js'
import { BackendApplication } from '@theia/core/lib/node/backend-application'

class PrivateBackend extends BackendApplication {
  start() {
    const path = process.env.HERON_IDE_SOCKET
    if (!path?.startsWith('/')) throw new Error('Start the IDE through workspace.mjs')
    return super.start(path)
  }
}
injectable()(PrivateBackend)

export default new ContainerModule((bind, unbind, isBound, rebind) => {
  bind(ConnectionHandler).toDynamicValue(() => new RpcConnectionHandler(streamPath, client => {
    const hub = process.env.SPARROW_HUB
    const streams = streamsFor(hub && new URL(hub).origin)
    client.onDidCloseConnection(() => streams.dispose())
    return streams
  })).inSingletonScope()
  rebind(BackendApplication).to(PrivateBackend).inSingletonScope()
})
