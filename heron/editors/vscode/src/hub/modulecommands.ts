// An approved module runs once per hub. A VS Code command runs once per
// invocation, with the bridge of the chosen hub (hub_module_commands).
import type { Host, Target } from "./commands";

interface Scope {
  hub: string;
  facet: string;
}

type CommandTarget = Scope & Partial<Pick<Target, "view" | "input">>;
type Handler = (target: CommandTarget) => unknown;
interface Options {
  title?: string;
  view?: string;
  /** Offer the command on matching entries of this facet. */
  entry?(item: unknown): boolean;
}

interface Binding extends Scope, Options {
  run: Handler;
}

type Disposable = { dispose(): void };
interface Command {
  registration: Disposable;
  bindings: Set<Binding>;
}

export interface EntryAction {
  label: string;
  run(): unknown;
}

export class ModuleCommands {
  private all = new Map<string, Command>();

  constructor(
    private readonly host: Host,
    private readonly register: (id: string, handler: (arg?: unknown) => unknown) => Disposable,
    private readonly active: () => Target | undefined,
    private readonly changed: (hasMenu: boolean) => void,
  ) {}

  /** The registerCommand given to one module. Its lifetime bounds even a forgotten registration. */
  forModule(scope: Scope, signal: AbortSignal) {
    return (id: string, run: Handler, options: Options = {}): Disposable => {
      if (signal.aborted) throw new Error("The module has stopped.");
      let c = this.all.get(id);
      if (!c) {
        const bindings = new Set<Binding>();
        const registration = this.register(id, (arg) => this.dispatch(bindings, arg));
        this.all.set(id, c = { registration, bindings });
      }
      if ([...c.bindings].some((b) => b.hub === scope.hub && b.facet === scope.facet)) throw new Error("Already registered: " + id);
      const b = { ...options, ...scope, run };
      c.bindings.add(b);
      const dispose = () => {
        signal.removeEventListener("abort", dispose);
        if (!c.bindings.delete(b)) return;
        if (!c.bindings.size) {
          this.all.delete(id);
          c.registration.dispose();
        }
        this.changed(this.items().length > 0);
      };
      signal.addEventListener("abort", dispose, { once: true });
      this.changed(this.items().length > 0);
      return { dispose };
    };
  }

  private items() {
    return [...this.all.values()].flatMap(({ bindings }) => {
      const title = [...bindings].find((b) => b.title && !b.entry)?.title;
      return title ? [{ label: title, value: bindings }] : [];
    });
  }

  async menu() {
    const items = this.items();
    const selected = items.length <= 1 ? items[0] : await this.host.pick({ title: "Facet Commands", items });
    if (selected) return this.dispatch(selected.value as Set<Binding>);
  }

  private async dispatch(bindings: Set<Binding>, arg?: unknown) {
    let choices = [...bindings];
    let to: Partial<CommandTarget> | undefined;
    if (arg !== undefined) {
      if (!arg || typeof arg !== "object" || !("hub" in arg) || typeof arg.hub !== "string") return;
      to = arg as Partial<CommandTarget>;
      if (to.input !== undefined && (!to.input || typeof to.input !== "object" || !("value" in to.input) || !to.view)) return;
    } else {
      const active = this.active();
      if (active && !active.built && choices.some((b) => b.facet === active.facet && b.view === active.view)) to = active;
    }
    if (to) choices = choices.filter((b) => b.hub === to.hub && (to.facet === undefined || b.facet === to.facet) && (to.view === undefined || b.view === to.view));
    const b = choices.length <= 1 ? choices[0] : (await this.host.pick({
      title: "Choose a Hub",
      items: choices.map((value) => ({ label: value.hub, description: value.facet, value })),
    }))?.value as Binding | undefined;
    if (!b || !bindings.has(b)) return;
    return b.run({ hub: b.hub, facet: b.facet, ...(to?.view !== undefined ? { view: to.view, input: to.input } : {}) });
  }

  /** Only the module of the collection itself sees its items. A cross-facet link stays a link. */
  actions(facet: string, to: Target, item: unknown): EntryAction[] {
    const { hub, view, input } = to;
    if (facet !== to.facet || input?.type === undefined || to.built) return [];
    const actions: EntryAction[] = [];
    for (const { bindings } of this.all.values()) for (const b of bindings) {
      if (b.hub !== hub || b.facet !== facet || b.view !== view || !b.title || !b.entry) continue;
      try {
        if (b.entry(item) === true) actions.push({ label: b.title, run: () => bindings.has(b) && b.run({ hub, facet, view, input }) });
      } catch {
        // Keep the ordinary actions even when a module can't read this entry.
      }
    }
    return actions;
  }
}
