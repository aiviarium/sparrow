// Locations as text, and the links that carry them to an editor
// (sparrow.views.navigation.location_text, sparrow.heron.tools.vscode.hub_uri): pure, with no VS Code.

import { formatLocation as format, parseLocation as parse, type Location as Address, type PlaceRef } from "../../../../../go/cmd/sparrow/shell/nav.js";

export type Step = PlaceRef;
export type Location = Pick<Address, "places" | "view"> & { state?: Record<string, unknown> };

export class LocationError extends Error {}

/** A link with no places starts at its query. The shell uses a slash for its home page. */
export function formatLocation(l: Location): string {
  const text = format(l);
  return l.places.length ? text : text.slice(1);
}

export function parseLocation(text: string): Location {
  const { places, view, state, bad, api } = parse(text);
  if (bad) throw new LocationError(bad);
  if (api !== undefined) throw new LocationError("The API explorer opens in the web shell.");
  return { places, ...(view ? { view } : {}), ...(Object.keys(state).length ? { state } : {}) };
}

/** The link that opens a location of a hub in the editor (sparrow.heron.tools.vscode.hub_uri). */
export const linkOf = (hub: string, at: string): string => `vscode://aiviarium.heron/open?hub=${encodeURIComponent(hub)}&at=${encodeURIComponent(at)}`;

/**
 * The hub and the location of a link's query as VS Code reads it, which is decoded: `at` is the rest of it, as a
 * location's own query holds `&`s, which the decoding can't tell from the link's.
 */
export function readLink(query: string): { hub: string; at: string } | undefined {
  const m = /^hub=([^&]*)&at=(.*)$/s.exec(query);
  return m ? { hub: m[1], at: m[2] } : undefined;
}
