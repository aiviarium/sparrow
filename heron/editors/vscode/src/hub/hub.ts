// One hub the extension is a client of: its address, its login, its calls,
// and the model of its OpenAPI document, read when it's first needed and
// again on a refresh.
import { createHubConnection, HttpError, openChannel, type Channel as SessionChannel, type ChannelSink as SessionSink, type HubConnection, type HubConnectionOptions } from "@aiviarium/sparrow-client";
import WebSocket from "ws";
import type { Channel, ChannelSink } from "../../../../../go/cmd/sparrow/shell/code.js";
import { describe, lostAccess, openBody, patchView, renewing, reopening, viewsRoute, type Facet, type Method, type Model, type PatchJson, type ViewJson, type ViewUpdateJson } from "../../../../../go/cmd/sparrow/shell/view.js";
import { discover, HubLogin, pickIssuer, signIn, type Secrets } from "./auth";
import { Problem, Transport, type Fetch } from "./transport";
import { Watches, type ShowLog } from "./watches";

export type { Facet, Model };

/** The calls a view makes, against the model they were resolved with. */
export interface Calls {
  model: Model;
  watches?: Watches;
  /** The result of a call, or for a method that answers a stream an iterator of its items. With `reopen`, for a call a view keeps running, that stream goes on across what passes (hub_stream_reopen); a person's form or action isn't made again. */
  call(me: Method, input: unknown, signal: AbortSignal, reopen?: boolean | (() => unknown)): Promise<unknown>;
  /** A call of any shape, over a Sparrow session: the HTTP bridge, which `call` goes over, carries server streams alone. `facet` is the name the hub lists it under. */
  /** A call of any shape over a Sparrow session, by the method's name as the session's schema resolves it: a method HTTP can't carry, as a bidirectional byte stream, is there too. */
  stream?(facet: string, method: string, input: unknown, sink: ChannelSink, signal: AbortSignal): Promise<Channel> | Channel;
}

/** A view the hub served, with the calls it was resolved for: whole, or as `patch` made of the one before, which `view` is with the patch applied. */
export interface Served {
  view: ViewJson;
  patch?: PatchJson[];
  calls: Calls;
  /** Said above the view, where the hub's own view of a facet stands in for the facet's. */
  said?: string;
}

/** The refusals after which the hub's own view of a facet is asked for instead. */
const standIn = ["permission_denied", "not_found", "unimplemented"];

/**
 * A call of a method of a facet of a session, by the numbers of its service and method in the session's schema: an
 * interface fixes its numbers, and a facet that implements it names its services and methods as it likes
 * (sparrow.schema.interfaces).
 */
export function channelByNumbers(session: Parameters<typeof openChannel>[0], facet: string, service: number, method: number, input: unknown, sink: SessionSink, signal: AbortSignal): SessionChannel {
  const f = session.peerFacet(facet);
  if (!f) throw new Problem({ status: 501, code: "unimplemented", detail: `the hub has no facet ${JSON.stringify(facet)}` });
  const s = f.services.find((x) => x.id === service);
  const m = s?.methods.find((x) => x.id === method);
  if (!s || !m) throw new Problem({ status: 501, code: "unimplemented", detail: `facet ${facet} has no method ${method} of service ${service}` });
  return openChannel(session, facet, `${s.name}.${m.name}`, input, sink, signal);
}

/** What a hub's OpenAPI document says of its facets. */
export const readModel = (doc: unknown): Model => describe(doc);

/** How long the hub has to answer for its OpenAPI document. */
const loadTimeout = 15_000;

export class Hub {
  readonly login: HubLogin;
  readonly transport: Transport;
  private readonly watches: Watches;
  private loaded: Promise<Model> | undefined;
  private native: HubConnection | undefined;
  private caller = new AbortController();

  constructor(
    readonly url: string,
    secrets: Secrets,
    private readonly f: Fetch = fetch,
    /** The waits before a stream is opened again; the tests shorten them. */
    private readonly waits?: number[],
    showLog?: ShowLog,
  ) {
    this.login = new HubLogin(url, secrets, f);
    this.transport = new Transport(url, this.login, f);
    this.watches = new Watches(url, showLog);
  }

  /** The hub's facets for the caller, read once until `reload`. A failure is kept as well, so a refresh asks again. */
  model(): Promise<Model> {
    if (!this.loaded) {
      const request = this.transport.openapi(AbortSignal.timeout(loadTimeout)).then(readModel);
      this.loaded = request;
      void request.then((m) => {
        if (this.loaded === request) this.watches.clear(m);
      }, (e) => {
        if (this.loaded === request && e instanceof Problem && lostAccess(e.problem)) this.watches.clear();
      });
    }
    return this.loaded;
  }

  reload(): void {
    this.loaded = undefined;
  }

  /**
   * The person's Sparrow session at the hub, as the Web Profile connects one (sparrow.views.code.channel_session):
   * opened when a call of any shape first needs it, with the token of the login and a new one whenever the hub
   * asks for it, and kept until the person signs in or out. The ext host's Node may have no WebSocket of its own.
   */
  private session(signal: AbortSignal, timeoutMs?: number) {
    if (!this.native) {
      this.native = createHubConnection({ baseUrl: this.url, fetch: (url, init) => this.transport.send(url, init as RequestInit), WebSocket: WebSocket as unknown as HubConnectionOptions["WebSocket"] });
      void this.native.start();
    }
    const c = this.native;
    // A hub that refuses the connection for want of a login is no hub to wait for: the call fails as `unauthenticated`, which `Sparrow: Sign In` answers.
    const refused = new AbortController();
    return new Promise<Awaited<ReturnType<typeof c.waitReady>>>((ok, no) => {
      const off = c.onConnectionChange((st) => {
        const e = st.status === "disconnected" ? st.error : undefined;
        if (!(e instanceof HttpError) || (e.status !== 401 && e.status !== 403)) return;
        no(new Problem({ status: e.status, code: e.status === 401 ? "unauthenticated" : "permission_denied", detail: `the hub refused the connection (${e.status})` }));
        refused.abort();
      });
      c.waitReady({ signal: AbortSignal.any([signal, refused.signal]), timeoutMs }).then(ok, no).finally(off);
      c.wake(); // a refusal that stands from before is tried again at once, with the token the login has now
    });
  }

  private async closeSession(): Promise<void> {
    this.caller.abort();
    this.caller = new AbortController();
    this.watches.clear();
    const c = this.native;
    this.native = undefined;
    await c?.stop();
  }

  /**
   * A stream of the hub that goes on across what passes (hub_stream_reopen): where the hub ends it as `going_away` or
   * `unavailable`, or the connection drops, it opens again after a wait and its reader sees the items alone; and
   * where the hub ends it as `unauthenticated` once the token that opened it runs out, it opens again with a renewed
   * token, once between two items (hub_tokens).
   */
  private keepOpen<T>(open: () => Promise<unknown>, signal: AbortSignal): AsyncGenerator<T> {
    let used: string | undefined;
    return reopening<T>(
      async () => {
        used = await this.login.token();
        return (await open()) as AsyncIterable<T>;
      },
      { signal, waits: this.waits, again: renewing(() => used, (was) => this.login.renew(was)) },
    );
  }

  /**
   * A call of a method of a facet over the person's session, by the numbers of its service and method (`channelByNumbers`).
   * A hub that isn't there within `readyMs` fails it as an `unavailable` problem, which says the call never started.
   */
  async channel(facet: string, service: number, method: number, input: unknown, sink: SessionSink, signal: AbortSignal, readyMs = 10_000): Promise<SessionChannel> {
    const session = await this.session(signal, readyMs).catch((e) => {
      throw e instanceof Problem ? e : new Problem({ status: 503, code: "unavailable", detail: (e as { rawMessage?: string }).rawMessage || (e as Error).message });
    });
    return channelByNumbers(session, facet, service, method, input, sink, signal);
  }

  callsOf(model: Model): Calls {
    // A delayed confirmation or reconnect must not use a later login.
    const caller = this.caller.signal;
    return {
      model,
      watches: this.watches,
      call: async (me, input, signal, reopen) => {
        signal = AbortSignal.any([signal, caller]);
        signal.throwIfAborted();
        const call = () => this.transport.call(model, me, typeof reopen === "function" ? reopen() : input, signal);
        return reopen && me.outStream ? Promise.resolve(this.keepOpen(call, signal)) : call();
      },
      stream: async (facet, method, input, sink, signal) => {
        signal = AbortSignal.any([signal, caller]);
        signal.throwIfAborted();
        return openChannel(await this.session(signal), facet, method, input, sink, signal);
      },
    };
  }

  /**
   * The views of a facet as the hub serves them: the first, and each that
   * follows it while the stream stays open, read with the schema as it is by
   * then. It falls back to the hub's own view of the facet where the facet's
   * own aren't available. A stream that ends for a reason that passes is open
   * again (hub_stream_reopen), and a view it says again isn't served twice.
   */
  async *views(listed: string, name: string, input: { type?: number; value: unknown } | undefined, signal: AbortSignal): AsyncGenerator<Served> {
    signal = AbortSignal.any([signal, this.caller.signal]);
    let model = await this.model();
    signal.throwIfAborted();
    if (!model.facets[listed]) throw new Problem({ status: 404, code: "not_found", detail: "The facet is no longer available." });
    let route = viewsRoute(model, listed);
    let said: string | undefined;
    let shown: string | undefined;
    let view: ViewJson | undefined;
    for (;;) {
      try {
        const me = route.me;
        if (!me) throw new Problem({ code: "unimplemented", detail: "the hub has no views facet" });
        for await (const u of this.keepOpen<ViewUpdateJson>(() => this.transport.call(model, me, openBody(route, name, input), signal), signal)) {
          if ("patch" in u && Array.isArray(u.patch)) {
            // Changes to the view drawn (sparrow.views.rendering.patches): applied where they stand, the rest of the view kept.
            if (!view) continue;
            view = patchView(view, u.patch).view;
            shown = JSON.stringify([view, model]);
            yield { view, patch: u.patch, calls: this.callsOf(model), said };
            continue;
          }
          if (!("view" in u) || !u.view) continue;
          if (shown !== undefined) {
            this.reload();
            model = await this.model();
          }
          // A stream that opened again says the view it had: drawn again, it would start what the person sees over.
          const now = JSON.stringify([u.view, model]);
          if (now === shown) continue;
          shown = now;
          view = u.view;
          yield { view, calls: this.callsOf(model), said };
        }
        return;
      } catch (e) {
        if (!shown && route.fallback && e instanceof Problem && standIn.includes(e.problem.code ?? "")) {
          route = route.fallback;
          said = "The facet's own views aren't available; this is the hub's view of it.";
          shown = undefined;
          continue;
        }
        throw e;
      }
    }
  }

  /** Optional sign-in must not prevent anonymous browsing if discovery fails. */
  async offersSignIn(): Promise<boolean> {
    if (await this.login.current()) return false;
    return discover(this.f, this.url, AbortSignal.timeout(3000)).then((d) => !!pickIssuer(d), () => false);
  }

  /** Signs in at the hub's issuer, with `open` showing the person its page. */
  async signIn(open: (url: string) => PromiseLike<unknown>, signal?: AbortSignal): Promise<void> {
    const issuer = pickIssuer(await discover(this.f, this.url, signal));
    if (!issuer) throw new Error("This hub offers no sign-in.");
    await this.login.keep(await signIn(this.f, issuer, open, signal));
    await this.closeSession();
    this.reload();
  }

  /** Lets go of the hub's session. */
  close(): Promise<void> {
    return this.closeSession();
  }

  async signOut(): Promise<void> {
    await this.login.signOut();
    await this.closeSession();
    this.reload();
  }
}

/** Whether a failure is the hub's refusal of the caller, which `Sparrow: Sign In` answers. */
export const unauthenticated = (e: unknown): boolean => e instanceof Problem && (e.problem.code === "unauthenticated" || e.problem.status === 401);

/** The hubs of the `sparrow.hubs` setting, each made once. */
export class Hubs {
  private byUrl = new Map<string, Hub>();

  constructor(
    private readonly secrets: Secrets,
    private readonly f: Fetch = fetch,
    private readonly waits?: number[],
    private readonly showLog?: ShowLog,
  ) {}

  /** The hub at an address. */
  at(url: string): Hub {
    let h = this.byUrl.get(url);
    if (!h) this.byUrl.set(url, (h = new Hub(url, this.secrets, this.f, this.waits, this.showLog)));
    return h;
  }

  /** Keeps the hubs of these addresses, and lets go of the others. */
  sync(urls: string[]): Hub[] {
    for (const [url, hub] of this.byUrl) {
      if (urls.includes(url)) continue;
      this.byUrl.delete(url);
      hub.close().catch(() => undefined);
    }
    return urls.map((u) => this.at(u));
  }
}
