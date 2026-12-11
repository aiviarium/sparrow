// How VS Code looks, for the code an embed runs (sparrow.views.code.theme): the
// CSS values of its theme the webview is given, by the names `sparrow.views.code` lists.
import type { ThemeV } from "../hub/protocol";

/** The CSS variable of each token. */
export const tokenVars: Record<string, string> = {
  background: "--vscode-editor-background",
  foreground: "--vscode-foreground",
  muted: "--vscode-descriptionForeground",
  accent: "--vscode-focusBorder",
  border: "--vscode-panel-border",
  danger: "--vscode-errorForeground",
  warning: "--vscode-editorWarning-foreground",
  success: "--vscode-testing-iconPassed",
  font: "--vscode-font-family",
  mono: "--vscode-editor-font-family",
};

/** The theme from the classes of the webview's body, where VS Code names its kind, and from the CSS value of a variable. */
export function themeOf(classes: { contains(name: string): boolean }, css: (variable: string) => string): ThemeV {
  const kind = classes.contains("vscode-high-contrast") || classes.contains("vscode-high-contrast-light") ? "contrast" : classes.contains("vscode-light") ? "light" : "dark";
  const tokens: Record<string, string> = {};
  for (const [name, variable] of Object.entries(tokenVars)) {
    const value = css(variable).trim();
    if (value) tokens[name] = value;
  }
  return { kind, tokens };
}
