// A download can name the current file, including when its bytes are an
// earlier version. Only explicit, unambiguous fields can name a path.
import { members, namedFacet, roleOf, shape, type FormNode, type Model } from "../../../../../go/cmd/sparrow/shell/view.js";
import { addressOf, filesFacets, uriPathOf } from "./files";

export interface FileTarget {
  hub: string;
  facet: string;
  path: string;
  revision: string;
}

export function downloadTarget(hub: string, model: Model, node: FormNode, rest: unknown): FileTarget | undefined {
  if (!node.me?.downloadField || !rest || typeof rest !== "object") return;
  const fields = members(model, shape(model, node.me.output));
  function field(role: string) {
    const matches = fields.filter(([, , s]) => roleOf(model, s) === role);
    if (matches.length !== 1) return;
    const value = (rest as Record<string, unknown>)[matches[0][0]];
    return typeof value === "string" ? value : undefined;
  }
  const facet = namedFacet(model, node.f, field("facet"));
  const path = field("file_path");
  const revision = field("file_revision");
  const media = field("media_type") ?? node.me.download;
  if (!media || !/^text\/[^;\s]+/i.test(media) || !facet || !revision || !path?.startsWith("/")) return;
  if (path.includes("\0") || path.split("/").slice(1).some((step) => !step || step === "." || step === "..")) return;
  if (addressOf(uriPathOf(facet, path), filesFacets(model))?.facet !== facet) return;
  return { hub, facet, path, revision };
}
