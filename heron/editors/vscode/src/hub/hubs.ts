// The hubs a person has added (sparrow.editor_extension.hubs_setting): their
// web addresses, as the `sparrow.hubs` setting keeps them.

/**
 * A hub's web address as `sparrow login` names it: the origin and the path
 * without a trailing slash. Undefined for text that is no http or https
 * address, or names a session endpoint.
 */
export function hubUrl(text: string): string | undefined {
  let u: URL;
  try {
    u = new URL(text.trim());
  } catch {
    return undefined;
  }
  if ((u.protocol !== "http:" && u.protocol !== "https:") || u.pathname.startsWith("/sparrow/")) return undefined;
  return (u.origin + u.pathname).replace(/\/+$/, "");
}

/** What Add Hub says of an address it can't take, or undefined for one it can. */
export function hubUrlProblem(text: string): string | undefined {
  return hubUrl(text) ? undefined : "Give the hub's web address, such as https://hub.example.com";
}

/** The hubs of the setting's value: its valid addresses, each once, in order. */
export function readHubs(value: unknown): string[] {
  const list = Array.isArray(value) ? value : [];
  const urls = list.flatMap((v) => (typeof v === "string" ? [hubUrl(v)] : [])).filter((u): u is string => !!u);
  return [...new Set(urls)];
}

/** The setting's value with a hub added, once. */
export const withHub = (hubs: string[], url: string): string[] => (hubs.includes(url) ? hubs : [...hubs, url]);

/** The setting's value without a hub. */
export const withoutHub = (hubs: string[], url: string): string[] => hubs.filter((h) => h !== url);
