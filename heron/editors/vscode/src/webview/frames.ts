// The frames of a view's embeds (sparrow.heron.tools.vscode.hub_embeds): each a sandboxed frame
// without `allow-same-origin`, so its code has no origin of its own to reach
// the webview or the editor's files from. Its bridge messages go through here
// to the extension host, which answers them and makes their calls.
import type { Block, ThemeV } from "../hub/protocol";
import { h, spinner } from "./dom";
import { themeOf } from "./theme";

const sandbox = "allow-scripts allow-forms allow-popups allow-modals";

/** The frame of each embed that is drawn, by block. */
const frames = new Map<string, HTMLIFrameElement>();

/** An embed: its frame where the asset runs, else what the view draws in its place. */
export function embed(b: Extract<Block, { t: "embed" }>, render: (b: Block) => HTMLElement): HTMLElement {
  const box = h("div", `embed${b.fill && b.src ? " fill" : ""}`);
  if (b.status.state === "loading") box.append(h("p", "status", spinner(), " Loading…"));
  else if (b.src) {
    const f = document.createElement("iframe");
    f.setAttribute("sandbox", sandbox);
    f.title = b.title;
    f.src = b.src;
    if (b.height !== undefined) f.style.height = `${b.height}px`;
    frames.set(b.id, f);
    box.append(f);
  } else box.append(...b.fallback.map(render));
  return box;
}

const live = (id: string) => {
  const f = frames.get(id);
  if (f && !f.isConnected) frames.delete(id);
  return f?.isConnected ? f : undefined;
};

/** The embed a message came from, where it came from one of its frames. */
export function embedOf(source: MessageEventSource | null): string | undefined {
  return source ? [...frames.keys()].find((id) => live(id)?.contentWindow === source) : undefined;
}

/** Passes what the host answered on to the code in a frame. */
export function toFrame(id: string, msg: unknown) {
  live(id)?.contentWindow?.postMessage(msg, "*");
}

/** The height the code in a frame asked for. */
export function resize(id: string, height: number) {
  const f = live(id);
  if (f) f.style.height = `${height}px`;
}

/** Tells `on` how VS Code looks, now and whenever its theme changes. */
export function watchTheme(on: (t: ThemeV) => void) {
  let last = "";
  const tell = () => {
    const t = themeOf(document.body.classList, (v) => getComputedStyle(document.documentElement).getPropertyValue(v));
    const now = JSON.stringify(t);
    if (now !== last) on(t);
    last = now;
  };
  tell();
  const watch = new MutationObserver(tell);
  watch.observe(document.body, { attributes: true, attributeFilter: ["class"] });
  watch.observe(document.documentElement, { attributes: true, attributeFilter: ["style"] });
}
