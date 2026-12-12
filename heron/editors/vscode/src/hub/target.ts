// What an editor of a view opens, and where it stands among the places of a hub's navigation
// (sparrow.heron.tools.vscode.hub_open, sparrow.views.navigation.drawing): the contract between the navigation, which
// knows the places, and the editors, which draw the views.
import type { Typed, ViewJson } from "../../../../../go/cmd/sparrow/shell/view.js";
import type { Step } from "./links";

/** Where a place opens among the editors (sparrow.views.navigation.drawing.open_modes). */
export type OpenMode = "tab" | "keep" | "split";

/** A view to open in an editor: one the hub serves, or one built here, with where it stands. */
export interface OpenTarget {
  hub: string;
  facet: string;
  /** The view's name; empty for the facet's main view. */
  view: string;
  /** Typed where a link built it; code opens a view with the value alone, which is the view's own type. */
  input?: { type?: number; value: unknown };
  /** A view built here rather than served by the hub: a collection node's list, or the page of a thing its collection opens no view for (nav.js `opens`). `id` names it among the editors. */
  built?: { id: string; view: ViewJson; item?: Typed };
  /** The places from the root down to the one the view is, for its trail and its link; none for a view opened by its facet alone. */
  places?: Step[];
  /** The title to show until the view has one of its own, such as the thing's. */
  title?: string;
  /** The named entry this view opens, ahead of the generic page title. */
  itemTitle?: string;
  /** The area owning a home view, to distinguish editors of different instances. */
  area?: string;
  /** How it opens among the editors: in the tab the next place replaces, in one of its own, or in the group beside. */
  opens?: OpenMode;
  /** The values of the view's state to start from, as a location's text holds them. */
  state?: Record<string, unknown>;
}

/** Keep the area visible even when the initial page title already matches the view. */
export function editorTitle(area: string | undefined, title: string): string {
  return area && title !== area ? `${area} · ${title}` : title;
}

/** One place of a trail, with its siblings to switch to. */
export interface Crumb {
  title: string;
  /** A project choice. Its name opens the switcher with its own page first. */
  project?: boolean;
  /** A codicon's name. */
  icon?: string;
  /** Its location text, which `go` opens. */
  at: string;
  siblings: { title: string; icon?: string; at: string }[];
}

/** What the editors ask the navigation: the trail of a place, and going to a location. */
export interface Trails {
  /** The titles of the places down to the last, each with its siblings; none where the hub's navigation doesn't have them. */
  trail(hub: string, places: Step[]): Promise<Crumb[]>;
  /** Goes to a location of a hub, as a link to it does. */
  go(hub: string, at: string): Promise<void>;
}
