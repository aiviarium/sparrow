// The places a person goes to (sparrow.heron.tools.vscode.hub_go_to, hub_uri): what `Sparrow: Go to…`, the links and the
// windows of a place reach of the hubs' navigation, as plain data. The navigation gives the extension its `Places`
// (`navigator.ts`); the facets of a model as places are what the tree's `Facets` node offers.
import { rank } from "../../../../../go/cmd/sparrow/shell/nav.js";
import type { Model } from "./hub";
import { FILES } from "./files";
import { formatLocation, type Location } from "./links";

/** A folder of a window: a path of a facet that implements `sparrow.files`, with the name the window shows. */
export interface Root {
  facet: string;
  path: string;
  label?: string;
}

/** Somewhere a person can go on a hub. */
export interface Place {
  hub: string;
  /** Its [location text](#sparrow.views.navigation.location_text). */
  at: string;
  title: string;
  /** The title of its facet. */
  facetTitle?: string;
  keywords?: string[];
  /** The name of a Lucide icon. */
  icon?: string;
  /** The titles of the places it stands under, from the root down. */
  parents?: string[];
  /** The folders of files that belong to it, where its node names `files`, as its window opens them. */
  roots?: Root[];
  /** The account-specific key when opened from Projects. */
  projectId?: string;
}

/** What the extension asks of the navigation. */
export interface Places {
  /** The places of every hub the person keeps; a hub that can't be read leaves out its own. */
  list(): Promise<Place[]>;
  /** Goes to a location of a hub, as a link to it does. It fails with what stops it, such as a hub that wants a sign-in. */
  open(hub: string, at: string): Promise<void>;
}

/** The facets of a model as places: each facet its main view, `/facet:main`, as the nodes derived for a facet name it (sparrow.views.navigation.derived). */
export function facetPlaces(hub: string, m: Model): Place[] {
  return Object.values(m.facets)
    .filter((f) => !f.unlisted)
    .map((f) => ({
      hub,
      at: formatLocation({ places: [{ facet: f.name, node: "main" }] }),
      title: f.title,
      facetTitle: f.title,
      keywords: [f.name],
      ...(f.icon ? { icon: f.icon } : {}),
      ...(f.iface === FILES ? { roots: [{ facet: f.name, path: "/", label: f.title }] } : {}),
    }));
}

/** A place a person opened, by its hub and location text. */
export interface Recent {
  hub: string;
  at: string;
}

/** The most recent places `Go to…` remembers. */
const RECENT = 8;

/** The places remembered with one opened now: it first, once. */
export const remember = (recent: Recent[], hub: string, at: string): Recent[] => [{ hub, at }, ...recent.filter((r) => r.hub !== hub || r.at !== at)].slice(0, RECENT);

/**
 * What `Go to…` lists for what was typed: the places ranked by their titles, keywords and facets' titles, the best first; and,
 * where nothing is typed, the places opened lately first (the ones of `recent` that are still places) and the rest after them.
 */
export function findPlaces(places: Place[], typed: string, recent: Recent[] = []): { recent: Place[]; rest: Place[] } {
  const found = rank(places.map((place) => ({ label: place.title, keywords: place.keywords, facetTitle: place.facetTitle, place })), typed).map((e) => e.place);
  if (typed.trim()) return { recent: [], rest: found };
  const lately = recent.flatMap((r) => places.find((p) => p.hub === r.hub && p.at === r.at) ?? []);
  return { recent: lately, rest: found.filter((p) => !lately.includes(p)) };
}

/** The location of a view that is open: its facet's main place, and the view where it isn't the main one, with its input. */
export const locationOfView = (k: { facet: string; view: string; input?: { value: unknown } }): Location => ({
  places: [{ facet: k.facet, node: "main" }],
  ...(k.view ? { view: { facet: k.facet, name: k.view, ...(k.input ? { input: k.input.value } : {}) } } : {}),
});
