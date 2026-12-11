// A facet's icon is the name of a Lucide icon (sparrow.views.descriptions); VS
// Code draws codicons, so each name a facet may use that has a close codicon
// maps to it (sparrow.heron.tools.vscode.hub_icons).

/** The codicon for a Lucide icon with none of its own. */
export const fallbackIcon = "symbol-misc";

const table: Record<string, string> = {
  activity: "pulse", archive: "archive", "at-sign": "mention", "bar-chart": "graph", "bar-chart-2": "graph", beaker: "beaker", bell: "bell",
  bolt: "zap", book: "book", "book-open": "book", bookmark: "bookmark", bot: "robot", box: "package", boxes: "package", brain: "lightbulb",
  building: "organization", "building-2": "organization", bug: "bug", calendar: "calendar", camera: "device-camera", check: "check",
  "chart-bar": "graph", "chart-line": "graph-line", "circle-alert": "warning", "circle-check": "pass", "circle-help": "question",
  "circle-x": "error", clipboard: "clippy", clock: "clock", cloud: "cloud", code: "code", cog: "gear", compass: "compass", copy: "copy",
  cpu: "chip", database: "database", download: "cloud-download", edit: "edit", ellipsis: "ellipsis", eye: "eye", "eye-off": "eye-closed",
  file: "file", "file-text": "file", files: "files", filter: "filter", flag: "flag", flame: "flame", "flask-conical": "beaker", folder: "folder",
  "folder-open": "folder-opened", gauge: "dashboard", "git-branch": "git-branch", "git-merge": "git-merge", "git-pull-request": "git-pull-request",
  globe: "globe", "hard-drive": "server-environment", hammer: "tools", heart: "heart", history: "history", home: "home", hourglass: "watch",
  house: "home", image: "file-media", inbox: "inbox", info: "info", key: "key", laptop: "device-desktop", "layout-grid": "layout", lightbulb: "lightbulb",
  "line-chart": "graph-line", link: "link", list: "list-unordered", "list-checks": "checklist", "list-todo": "tasklist", lock: "lock", "log-in": "sign-in",
  "log-out": "sign-out", mail: "mail", map: "map", "map-pin": "location", megaphone: "megaphone", "message-circle": "comment",
  "message-square": "comment", "messages-square": "comment-discussion", mic: "mic", monitor: "device-desktop", network: "type-hierarchy",
  notebook: "notebook", package: "package", pause: "debug-pause", pencil: "edit", pin: "pin", play: "play", plug: "plug", plus: "add", puzzle: "extensions",
  question: "question", radio: "broadcast", "refresh-cw": "refresh", repeat: "sync", rocket: "rocket", "rotate-cw": "refresh", rss: "rss", search: "search",
  server: "server", settings: "settings-gear", shield: "shield", "shield-check": "verified", "sliders-horizontal": "settings", smartphone: "device-mobile",
  sparkles: "sparkle", square: "stop-circle", star: "star-empty", table: "table", tag: "tag", tags: "tag", terminal: "terminal", timer: "watch",
  trash: "trash", "trash-2": "trash", "triangle-alert": "warning", unlock: "unlock", upload: "cloud-upload", user: "account", "user-round": "account",
  users: "organization", video: "device-camera-video", wrench: "tools", x: "close", zap: "zap",
};

/** The codicon a Lucide icon is drawn as, `symbol-misc` where the table has none. */
export function codicon(lucide: string | undefined): string {
  return (lucide && table[lucide]) || fallbackIcon;
}

/** The codicon of a command: the Lucide icon it names, or else one for what its method does. */
export function commandIcon(lucide: string | undefined, effect: string | undefined): string {
  if (lucide) return codicon(lucide);
  return ({ create: "add", update: "edit", delete: "trash", read: "eye", run: "play" } as Record<string, string>)[effect ?? ""] ?? "play";
}

/** The table, for the tests. */
export const iconTable: Readonly<Record<string, string>> = table;
