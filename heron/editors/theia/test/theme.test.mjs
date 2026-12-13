import { test } from 'node:test'
import assert from 'node:assert/strict'
import { workbenchColors } from '../theme.js'

test('built-in themes share the workbench accent with native controls and editor selections', () => {
  for (const name of ['light-theia', 'dark-theia']) {
    const colors = workbenchColors(name)
    assert.match(colors.focusBorder, /^#[0-9a-f]{6}$/i)
    for (const role of ['button.background', 'list.focusOutline', 'sash.hoverBorder', 'activityBarBadge.background']) {
      assert.equal(colors[role], colors.focusBorder)
    }
    assert.equal(colors['editor.selectionBackground'].slice(0, 7), colors.focusBorder)
    assert.equal(colors['editorLink.activeForeground'], colors['textLink.foreground'])
    assert.equal(colors['menu.selectionBackground'], colors['list.activeSelectionBackground'])
    assert.equal(colors['editorInfo.foreground'], undefined)
    assert.equal(colors['terminal.ansiBlue'], undefined)
  }
})

test('custom and high contrast themes supply their own palette', () => {
  for (const name of ['sample-dark', 'hc-theia', 'hc-theia-light']) assert.equal(workbenchColors(name), undefined)
})
