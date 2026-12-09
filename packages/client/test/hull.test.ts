import { describe, expect, it } from 'vitest';
import {
  FacetBuilder,
  Status,
  T,
  cbor,
  makeSchema,
} from '@aiviarium/sparrow';
import {
  createHull,
  type ModuleFactory,
  type ModuleHost,
  type ModuleImporter,
} from '../src/index.js';
import { buildTestServer, makeModule } from './hub-fixtures.js';
import { eventually } from './helpers.js';
import { assetHash, encodeHash, encodeManifest, type AssetEntry } from '../src/index.js';

describe('Hull empty shell & module lifecycle', () => {
  it('boots primary shell module + dependent feature modules, handles hot add/remove and RPC', async () => {
    const shellMod = makeModule('shell.app', '1.0.0');
    const notesMod = makeModule('feat.notes.ui', '1.0.0', ['shell.app']);

    const shellFacet = new FacetBuilder('shell.app', '1.0.0', {
      id: 16,
      annotations: { 'sparrow.assets': shellMod.ref },
    }).build();

    const notesFb = new FacetBuilder('feat.notes', '1.0.0', {
      id: 17,
      annotations: { 'sparrow.assets': notesMod.ref },
    });
    notesFb.service('Notes').method('list', T.unit, [0, T.string]);
    const notesFacet = notesFb.build();

    const srv = buildTestServer([shellFacet]);
    srv.serve(shellMod);
    srv.serve(notesMod);

    const events: string[] = [];
    const contributions = new Map<string, { items: string[] }>();

    const factories: Record<string, ModuleFactory> = {
      'shell.app': (host: ModuleHost) => {
        events.push(`boot:${host.module.id}`);
        expect(host.shared.solid).toBe('solid2-mock');
        expect(host.props.appName).toBe('Sparrow Test');
        const api = {
          registerItem(id: string, items: string[]) {
            contributions.set(id, { items });
            return () => contributions.delete(id);
          },
        };
        host.provide('shell.ui', api);
        return () => {
          events.push(`dispose:${host.module.id}`);
        };
      },
      'feat.notes.ui': async (host: ModuleHost) => {
        events.push(`boot:${host.module.id}`);
        const items = (await host.session!.call('feat.notes', 'list')) as string[];
        const ui = host.get<{ registerItem(id: string, items: string[]): () => void }>('shell.ui')!;
        expect(ui).toBeDefined();
        const stop = ui.registerItem(host.module.id, items);
        host.onDispose(() => {
          stop();
          events.push(`dispose:${host.module.id}`);
        });
      },
    };

    const importer: ModuleImporter = async (entry) => factories[entry.id];

    const hull = createHull({
      baseUrl: 'https://mock.local',
      hostApi: '3.2.0',
      shared: { solid: 'solid2-mock' },
      fetch: srv.fetchMock,
      connectTransport: srv.connectTransport,
      importer,
      reconnect: false,
    });

    await hull.start();
    expect(hull.loadedModules().map((m) => m.id)).toEqual(['shell.app']);
    expect(events).toEqual(['boot:shell.app']);

    // Dynamically dial in feat.notes -> SchemaUpdate arrives -> feat.notes.ui loads after shell.app.
    await srv.updateSchema([shellFacet, notesFacet]);
    await eventually(() => hull.loadedModules().length === 2, 'feat.notes.ui loaded');
    expect(contributions.get('feat.notes.ui')).toEqual({ items: ['note-1', 'note-2'] });

    // Trigger AuthStatus warning -> Hull refreshes ticket over /sparrow/connect and sends AuthRefresh.
    srv.session!.sendAuthStatus(Status.ok, Math.floor(Date.now() / 1000) + 30);
    await eventually(() => srv.authRefreshCalls.length === 1, 'AuthRefresh delivered');
    expect(srv.authRefreshCalls[0]).toBe('refreshed-2');

    // Remove feat.notes -> feat.notes.ui disposes cleanly and removes its UI contribution.
    await srv.updateSchema([shellFacet]);
    await eventually(() => hull.loadedModules().length === 1, 'feat.notes.ui disposed');
    expect(contributions.has('feat.notes.ui')).toBe(false);
    expect(events).toContain('dispose:feat.notes.ui');

    await hull.stop();
    expect(events).toContain('dispose:shell.app');
    await srv.closeServer();
  });

  it('reports rejected modules through onModulesRejected and honors web.apply="prompt"', async () => {
    const shellMod = makeModule('shell.app', '1.0.0');
    const badHostMod = makeModule('feat.bad.ui', '1.0.0', [], { hostApi: '^9.0' });
    const goodMod = makeModule('feat.good.ui', '1.0.0', ['shell.app']);

    const shellFacet = new FacetBuilder('shell.app', '1.0.0', {
      id: 16,
      annotations: { 'sparrow.assets': shellMod.ref },
    }).build();
    const badFacet = new FacetBuilder('feat.bad', '1.0.0', {
      id: 17,
      annotations: { 'sparrow.assets': badHostMod.ref },
    }).build();
    const goodFacet = new FacetBuilder('feat.good', '1.0.0', {
      id: 18,
      annotations: { 'sparrow.assets': goodMod.ref },
    }).build();

    const srv = buildTestServer([shellFacet, badFacet], { 'web.apply': 'prompt' });
    srv.serve(shellMod);
    srv.serve(badHostMod);
    srv.serve(goodMod);

    let pendingCount = 0;
    const rejections: string[] = [];
    const hull = createHull({
      baseUrl: 'https://mock.local',
      hostApi: '3.2.0',
      fetch: srv.fetchMock,
      connectTransport: srv.connectTransport,
      importer: async () => () => {},
      reconnect: false,
      onModulesRejected: (r) => rejections.push(...r.map((x) => `${x.id}:${x.reason}`)),
      onUpdateAvailable: () => {
        pendingCount++;
      },
    });

    await hull.start();
    expect(hull.loadedModules().map((m) => m.id)).toEqual(['shell.app']);
    expect(rejections).toEqual(['feat.bad.ui:host_api_mismatch']);

    // Update schema while web.apply == 'prompt': new module waits until applyPendingUpdate().
    const running = hull.schema;
    await srv.updateSchema([shellFacet, goodFacet], { 'web.apply': 'prompt' });
    await eventually(() => pendingCount === 1, 'onUpdateAvailable fired');
    expect(hull.loadedModules().map((m) => m.id)).toEqual(['shell.app']);
    // The waiting update is not the hull's schema until it is applied.
    expect(hull.schema).toBe(running);

    await hull.applyPendingUpdate();
    expect(hull.loadedModules().map((m) => m.id)).toEqual(['shell.app', 'feat.good.ui']);
    expect(hull.schema).not.toBe(running);

    await hull.stop();
    await srv.closeServer();
  });
});

describe('Hull local modules', () => {
  function setup() {
    const shellMod = makeModule('shell.app', '1.0.0');
    const shellFacet = new FacetBuilder('shell.app', '1.0.0', {
      id: 16,
      annotations: { 'sparrow.assets': shellMod.ref },
    }).build();
    const otherFacet = new FacetBuilder('acme.other', '1.0.0', { id: 18 }).build();
    const srv = buildTestServer([shellFacet]);
    srv.serve(shellMod);
    const events: string[] = [];
    const hull = createHull({
      baseUrl: 'https://mock.local',
      hostApi: '3.2.0',
      fetch: srv.fetchMock,
      connectTransport: srv.connectTransport,
      importer: async () => (host: ModuleHost) => {
        host.provide('shell.ui', { from: 'hub' });
        return () => {
          events.push('dispose:shell.app');
        };
      },
      reconnect: false,
    });
    return { srv, hull, events, shellFacet, otherFacet };
  }

  it('runs a page module with a host, keeps it across schema changes and disposes it on stop', async () => {
    const { srv, hull, events, shellFacet, otherFacet } = setup();
    await hull.start();
    let seen: ModuleHost | undefined;
    await hull.mountLocal({
      id: 'desk.acme',
      version: '1.2.3',
      facet: 'peer/acme.other',
      register: (host) => {
        seen = host;
        expect(host.get('shell.ui')).toEqual({ from: 'hub' });
        host.onSchemaChange(() => {
          events.push('schema');
        });
        return () => {
          events.push('dispose:desk.acme');
        };
      },
    });
    expect(seen!.module).toMatchObject({ id: 'desk.acme', version: '1.2.3', facet: 'peer/acme.other' });
    expect(seen!.session).toBeDefined();
    expect(hull.localModules()).toEqual([
      { id: 'desk.acme', version: '1.2.3', facet: 'peer/acme.other', hash: new Uint8Array(), load: 'eager', source: 'local' },
    ]);
    expect(hull.loadedModules().map((m) => `${m.id} ${m.source}`)).toEqual(['shell.app hub', 'desk.acme local']);
    await expect(seen!.assets.get('x.png')).rejects.toThrow(/unknown asset/);

    await srv.updateSchema([shellFacet, otherFacet]);
    await eventually(() => seen!.facet('acme.other') !== undefined, 'schema applied');
    await srv.updateSchema([]);
    await eventually(() => !hull.loadedModules().some((m) => m.source === 'hub'), 'shell.app removed');
    expect(events).not.toContain('dispose:desk.acme');
    expect(hull.localModules()).toHaveLength(1);

    await hull.stop();
    expect(events).toContain('dispose:desk.acme');
    expect(hull.localModules()).toEqual([]);
    await srv.closeServer();
  });

  it('serves host.loadLazy from its own lazy table, once, and falls back to the hub', async () => {
    const { srv, hull, events } = setup();
    await hull.start();
    let loads = 0;
    let host: ModuleHost | undefined;
    const unmount = await hull.mountLocal({
      id: 'desk.acme',
      version: '1.0.0',
      facet: 'acme.other',
      register: (h) => {
        host = h;
      },
      lazy: {
        'desk.acme.editor': async () => {
          loads++;
          return {
            default: (h: ModuleHost) => {
              events.push(`boot:${h.module.id}:${h.module.facet}`);
              return () => {
                events.push('dispose:editor');
              };
            },
          };
        },
      },
    });
    const [a, b] = await Promise.all([host!.loadLazy('desk.acme.editor'), host!.loadLazy('desk.acme.editor')]);
    expect(a).toEqual(b);
    expect(a).toMatchObject({ id: 'desk.acme.editor', facet: 'acme.other', load: 'lazy' });
    expect(loads).toBe(1);
    expect(events).toEqual(['boot:desk.acme.editor:acme.other']);
    await expect(host!.loadLazy('nope')).rejects.toThrow(/not present in the current schema/);

    await expect(
      hull.mountLocal({ id: 'desk.acme', version: '1.0.0', facet: 'acme.other', register: () => {} }),
    ).rejects.toThrow(/already mounted/);
    await hull.mountLocal({ id: 'desk.acme', version: '1.0.0', facet: 'peer/acme.other', register: () => {} });

    await unmount();
    expect(events).toContain('dispose:editor');
    expect(hull.localModules().map((m) => m.facet)).toEqual(['peer/acme.other']);
    await hull.stop();
    await srv.closeServer();
  });

  it('does not keep a module whose register throws', async () => {
    const { srv, hull } = setup();
    await hull.start();
    await expect(
      hull.mountLocal({
        id: 'bad',
        version: '1.0.0',
        facet: 'x',
        register: (h) => {
          h.provide('bad.cap', 1);
          throw new Error('boom');
        },
      }),
    ).rejects.toThrow('boom');
    expect(hull.localModules()).toEqual([]);
    await hull.stop();
    await srv.closeServer();
  });
  it('lists the page\'s modules with the hub\'s, and tells when either comes or goes', async () => {
    const { srv, hull } = setup();
    const seen: string[][] = [];
    hull.onModulesChange((ms) => seen.push(ms.map((m) => `${m.id} ${m.source}`)));
    await hull.start();
    const unmount = await hull.mountLocal({ id: 'desk.acme', version: '1.0.0', facet: 'acme.other', register: () => {} });
    await unmount();
    expect(seen).toEqual([['shell.app hub'], ['shell.app hub', 'desk.acme local'], ['shell.app hub']]);
    await hull.stop();
    expect(seen.at(-1)).toEqual([]);
    await srv.closeServer();
  });

  it('runs the hub\'s module in place of a page module of the same identity, and the page\'s again when it goes', async () => {
    const { srv, hull, events, shellFacet, otherFacet } = setup();
    const page = {
      id: 'shell.app',
      version: '0.9.0',
      facet: 'shell.app',
      register: () => {
        events.push('boot:page');
        return () => {
          events.push('dispose:page');
        };
      },
    };
    // Mounted before the hub's arrives: the hub's replaces it.
    await hull.mountLocal(page);
    expect(events).toEqual(['boot:page']);
    await hull.start();
    expect(events).toEqual(['boot:page', 'dispose:page']);
    expect(hull.loadedModules().map((m) => `${m.id}@${m.version} ${m.source}`)).toEqual(['shell.app@1.0.0 hub']);

    // The hub stops offering it: the page's runs again.
    await srv.updateSchema([otherFacet]);
    await eventually(() => hull.loadedModules().some((m) => m.source === 'local'), 'the page module back');
    expect(events).toEqual(['boot:page', 'dispose:page', 'dispose:shell.app', 'boot:page']);
    expect(hull.loadedModules().map((m) => `${m.id}@${m.version} ${m.source}`)).toEqual(['shell.app@0.9.0 local']);

    // And it comes back: the page's goes once more.
    await srv.updateSchema([shellFacet, otherFacet]);
    await eventually(() => hull.loadedModules().some((m) => m.source === 'hub'), 'the hub module back');
    expect(hull.loadedModules().map((m) => `${m.id} ${m.source}`)).toEqual(['shell.app hub']);
    expect(events.at(-1)).toBe('dispose:page');
    await hull.stop();
    await srv.closeServer();
  });

  it('mounts a page module that the hub replaces only once the hub stops offering it', async () => {
    const { srv, hull, events, otherFacet } = setup();
    await hull.start();
    const unmount = await hull.mountLocal({
      id: 'shell.app',
      version: '0.9.0',
      facet: 'shell.app',
      register: () => {
        events.push('boot:page');
      },
    });
    expect(events).toEqual([]);
    expect(hull.localModules()).toEqual([]);
    await unmount();
    await srv.updateSchema([otherFacet]);
    await eventually(() => hull.loadedModules().length === 0, 'shell.app removed');
    expect(events).toEqual(['dispose:shell.app']);
    await hull.stop();
    await srv.closeServer();
  });

  it('leaves nothing mounted when a module goes while its lazy part loads', async () => {
    const { srv, hull, events } = setup();
    await hull.start();
    let host: ModuleHost | undefined;
    let release = () => {};
    const imported = new Promise<void>((resolve) => {
      release = resolve;
    });
    const unmount = await hull.mountLocal({
      id: 'desk.acme',
      version: '1.0.0',
      facet: 'acme.other',
      register: (h) => {
        host = h;
      },
      lazy: {
        'desk.acme.editor': async () => {
          await imported;
          return () => {
            events.push('boot:editor');
          };
        },
      },
    });
    const loading = host!.loadLazy('desk.acme.editor');
    await unmount();
    release();
    await expect(loading).rejects.toThrow(/unmounted while desk\.acme\.editor loaded/);
    expect(events).not.toContain('boot:editor');
    expect(hull.localModules()).toEqual([]);
    await hull.stop();
    await srv.closeServer();
  });
});

describe('Hull assets', () => {
  function start(srv: ReturnType<typeof buildTestServer>, extra: Partial<Parameters<typeof createHull>[0]> = {}) {
    return createHull({
      baseUrl: 'https://mock.local',
      hostApi: '3.2.0',
      fetch: srv.fetchMock,
      connectTransport: srv.connectTransport,
      importer: async () => () => {},
      reconnect: false,
      ...extra,
    });
  }

  it('gives a module the files its manifest names, with their media types', async () => {
    const mod = makeModule('shell.app', '1.0.0', [], {}, { 'a.css': { text: 'a { color: red }', mediaType: 'text/css' } });
    const facet = new FacetBuilder('shell.app', '1.0.0', { id: 16, annotations: { 'sparrow.assets': mod.ref } }).build();
    const srv = buildTestServer([facet]);
    srv.serve(mod);
    const got: Array<[string, string]> = [];
    const hull = start(srv, {
      importer: async () => async (host: ModuleHost) => {
        got.push(['text', new TextDecoder().decode(await host.assets.get('a.css'))]);
        await expect(host.assets.get('missing.css')).rejects.toThrow(/unknown asset/);
      },
    });
    await hull.start();
    expect(got).toEqual([['text', 'a { color: red }']]);
    await hull.stop();
    await srv.closeServer();
  });

  it('refuses bytes that do not have the size its entry names', async () => {
    const mod = makeModule('shell.app', '1.0.0');
    const wrong: AssetEntry = { ...mod.entry, size: mod.entry.size + 1 };
    const manifest = encodeManifest({ assets: [wrong] });
    const facet = new FacetBuilder('shell.app', '1.0.0', {
      id: 16,
      annotations: { 'sparrow.assets': assetHash(manifest) },
    }).build();
    const srv = buildTestServer([facet]);
    srv.serveRaw(manifest);
    srv.serve(mod);
    const errors: string[] = [];
    const hull = start(srv, { onModuleError: (e) => errors.push(e.reason) });
    await hull.start();
    expect(hull.loadedModules()).toEqual([]);
    expect(errors.some((r) => r.startsWith('fetch_failed'))).toBe(true);
    await hull.stop();
    await srv.closeServer();
  });

  it('rejects a facet whose manifest is not valid, and loads the others', async () => {
    const good = makeModule('shell.app', '1.0.0');
    const goodFacet = new FacetBuilder('shell.app', '1.0.0', { id: 16, annotations: { 'sparrow.assets': good.ref } }).build();
    const notManifest = new TextEncoder().encode('not a manifest');
    const badRef = assetHash(notManifest);
    const badFacet = new FacetBuilder('feat.bad', '1.0.0', { id: 17, annotations: { 'sparrow.assets': badRef } }).build();
    const srv = buildTestServer([goodFacet, badFacet]);
    srv.serve(good);
    srv.serveRaw(notManifest);
    const rejections: string[] = [];
    const hull = start(srv, { onModulesRejected: (r) => rejections.push(...r.map((x) => `${x.facet}:${x.reason.split(':')[0]}`)) });
    await hull.start();
    expect(hull.loadedModules().map((m) => m.id)).toEqual(['shell.app']);
    expect(rejections).toEqual(['feat.bad:invalid_manifest']);
    await hull.stop();
    await srv.closeServer();
  });

  it('fetches only the hashes a schema update brings', async () => {
    const shell = makeModule('shell.app', '1.0.0');
    const feat = makeModule('feat.ui', '1.0.0', ['shell.app']);
    const shellFacet = new FacetBuilder('shell.app', '1.0.0', { id: 16, annotations: { 'sparrow.assets': shell.ref } }).build();
    const featFacet = new FacetBuilder('feat.ui', '1.0.0', { id: 17, annotations: { 'sparrow.assets': feat.ref } }).build();
    const srv = buildTestServer([shellFacet]);
    srv.serve(shell);
    srv.serve(feat);
    const hull = start(srv);
    await hull.start();
    expect(srv.assetFetches.length).toBe(2); // shell's manifest and module
    srv.assetFetches.length = 0;
    await srv.updateSchema([shellFacet, featFacet]);
    await eventually(() => hull.loadedModules().length === 2, 'feat.ui loaded');
    expect(srv.assetFetches.sort()).toEqual([encodeHash(feat.ref), encodeHash(feat.hash)].sort());
    await hull.stop();
    await srv.closeServer();
  });

  it('ignores a facet 1 an old hub still lists', async () => {
    const mod = makeModule('shell.app', '1.0.0');
    const shellFacet = new FacetBuilder('shell.app', '1.0.0', { id: 16, annotations: { 'sparrow.assets': mod.ref } }).build();
    const old = new FacetBuilder('sparrow.web', '1.0.0', { id: 1 }).build();
    const srv = buildTestServer([old, shellFacet]);
    srv.serve(mod);
    let seen: string[] = [];
    const hull = start(srv, {
      importer: async () => async (host: ModuleHost) => {
        seen = host.facets().map((f) => f.name);
        expect(host.facet('sparrow.web')).toBeUndefined();
        expect(host.facet(1)).toBeUndefined();
      },
    });
    await hull.start();
    expect(seen).toEqual(['shell.app']);
    expect(hull.schema.facets.map((f) => f.name)).toEqual(['sparrow.web', 'shell.app']);
    await hull.stop();
    await srv.closeServer();
  });
});
