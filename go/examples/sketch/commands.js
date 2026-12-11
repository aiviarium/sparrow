// The VS Code module of acme.sketch (sparrow.views.code): a command that makes
// a board and opens it, and a status bar item that counts the boards and runs
// the command. The extension calls activate with the bridge and the vscode
// API, and disposes of what it returns.
export function activate(bridge, vscode) {
  const item = vscode.window.createStatusBarItem(vscode.StatusBarAlignment.Left, 100)
  item.command = 'acme.sketch.newBoard'
  item.tooltip = 'New sketch board'

  async function count() {
    const boards = await bridge.call('listBoards')
    item.text = `$(edit) ${boards.length} ${boards.length === 1 ? 'board' : 'boards'}`
    item.show()
  }

  const command = vscode.commands.registerCommand('acme.sketch.newBoard', async () => {
    const title = await vscode.window.showInputBox({ prompt: 'Title of the new board', placeHolder: 'Whiteboard' })
    if (!title) return
    const board = await bridge.call('createBoard', { title })
    await count()
    await bridge.open({ view: 'board', input: board.id })
  })

  void count()
  const timer = setInterval(() => void count().catch(() => {}), 15000)
  return {
    dispose() {
      clearInterval(timer)
      command.dispose()
      item.dispose()
    },
  }
}
