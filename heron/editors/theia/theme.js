// The built-in themes feed both Monaco and Theia's CSS variables. Keep
// extension themes, high contrast, token colours and diagnostics intact.
export function workbenchColors(name) {
  if (name !== 'dark-theia' && name !== 'light-theia') return
  const dark = name === 'dark-theia'
  const accent = dark ? '#b59afa' : '#6548c7'
  const ink = dark ? '#c3abff' : '#6041bd'
  const onAccent = dark ? '#211830' : '#ffffff'
  const selected = dark ? '#403a54' : '#e2dff4'
  const foreground = dark ? '#eeeef0' : '#202020'
  const colors = {}
  function set(value, ...roles) {
    for (const role of roles) colors[role] = value
  }

  set(accent, 'focusBorder', 'sash.hoverBorder', 'sash.activeBorder', 'list.focusOutline',
    'list.focusAndSelectionOutline', 'inputOption.activeBorder', 'radio.activeBorder',
    'progressBar.background', 'settings.modifiedItemIndicator', 'tab.activeModifiedBorder',
    'peekView.border', 'activityBar.activeBorder', 'button.background', 'activityBarBadge.background',
    'badge.background', 'statusBarItem.remoteBackground')
  set(onAccent, 'button.foreground', 'activityBarBadge.foreground', 'badge.foreground', 'statusBarItem.remoteForeground')
  set(dark ? '#c5b0ff' : '#5237aa', 'button.hoverBackground')
  set(ink, 'textLink.foreground', 'textLink.activeForeground', 'notificationLink.foreground',
    'editorLink.activeForeground', 'pickerGroup.foreground', 'list.highlightForeground',
    'list.focusHighlightForeground', 'quickInputList.focusHighlightForeground',
    'editorSuggestWidget.highlightForeground', 'editorSuggestWidget.focusHighlightForeground',
    'editorHoverWidget.highlightForeground', 'editorLineNumber.activeForeground')
  set(dark ? '#282531' : '#f5f3fc', 'peekViewEditor.background')
  set(selected, 'list.activeSelectionBackground', 'list.dropBackground', 'quickInputList.focusBackground',
    'menu.selectionBackground', 'editorSuggestWidget.selectedBackground', 'editorActionList.focusBackground',
    'inputOption.activeBackground', 'radio.activeBackground')
  set(foreground, 'list.activeSelectionForeground', 'list.activeSelectionIconForeground', 'menu.selectionForeground',
    'quickInputList.focusForeground', 'quickInputList.focusIconForeground', 'editorSuggestWidget.selectedForeground',
    'editorActionList.focusForeground', 'inputOption.activeForeground', 'radio.activeForeground')
  set(accent + '52', 'selection.background', 'editor.selectionBackground', 'minimap.selectionHighlight')
  set(accent + '29', 'editor.inactiveSelectionBackground', 'editor.selectionHighlightBackground', 'list.inactiveSelectionBackground')
  set(dark ? '#161617' : '#e9e9ec', 'statusBar.background', 'statusBar.noFolderBackground')
  set(dark ? '#b0afb6' : '#616161', 'statusBar.foreground', 'statusBar.noFolderForeground', 'editorLineNumber.foreground')
  return colors
}
