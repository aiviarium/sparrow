// sparrow.nodes in the client: the interface hash, the decoder, the watch, and the hull's offline set (isOffline and
// onNodeStatusChange) over a hub whose status the test sets.
import { readFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { describe, expect, it } from 'vitest';
import { FacetBuilder, cbor, makeSchema, memPair, schema as spSchema, Session } from '@aiviarium/sparrow';
import {
  NODES_INTERFACE_HASH,
  createHull,
  decodeNodeStatus,
  watchNodeStatus,
  type Hull,
  type ModuleHost,
} from '../src/index.js';
import { FakeClock, flush } from './fake-clock.js';
import { eventually } from './helpers.js';
import { buildTestServer, makeSignedModule, nodeStatusSource, nodesFacet, rootKeys } from './hub-fixtures.js';

const VECTORS = join(dirname(fileURLToPath(import.meta.url)), '..', '..', '..', 'test-vectors', 'hubfacets.json');

function featFacet(id: number, name: string) {
  return new FacetBuilder(name, '1.0.0', { id }).build();
}

function setup(facets = [featFacet(17, 'feat.a'), featFacet(18, 'feat.b'), nodesFacet(21)]) {
  const { pub } = rootKeys();
  const mod = makeSignedModule('shell.app', '1.0.0');
  const shell = new FacetBuilder('shell.app', '1.0.0', { id: 16, annotations: { 'web.modules': [mod.rawEntry] } }).build();
  const srv = buildTestServer([shell, ...facets]);
  srv.addFile(mod.hash, mod.bytes);
  const hosts: ModuleHost[] = [];
  const clock = new FakeClock();
  const hull: Hull = createHull({
    baseUrl: 'https://mock.local',
    hostApi: '3.2.0',
    rootKeys: [pub],
    fetch: srv.fetchMock,
    connectTransport: srv.connectTransport,
    importer: async () => (host: ModuleHost) => {
      hosts.push(host);
    },
    clock,
    random: () => 0,
    reconnect: { minDelayMs: 100, maxDelayMs: 1000 },
  });
  const seen: number[][] = [];
  hull.onNodeStatusChange((s) => seen.push([...s].sort((a, b) => a - b)));
  return { hull, srv, clock, hosts, seen };
}

describe('sparrow.nodes constants and decoding', () => {
  it('takes the interface hash from the test vectors', () => {
    const doc = JSON.parse(readFileSync(VECTORS, 'utf8'));
    const v = doc.vectors.find((x: { name: string }) => x.name === 'hubfacets/nodes/interface');
    expect(cbor.toHex(NODES_INTERFACE_HASH)).toBe(v.hash);
  });

  it('decodes a status and refuses anything else', () => {
    expect(decodeNodeStatus({ offline: [] })).toEqual([]);
    expect(decodeNodeStatus({ offline: [17, 40] })).toEqual([17, 40]);
    for (const bad of [null, undefined, [], {}, { offline: 3 }, { offline: ['a'] }, { offline: [-1] }, { offline: [1.5] }]) {
      expect(() => decodeNodeStatus(bad)).toThrow(TypeError);
    }
  });
});

describe('watchNodeStatus', () => {
  async function pair(facet: ReturnType<typeof nodesFacet>) {
    const src = nodeStatusSource();
    const sc = makeSchema('app', '1.0.0', [facet]);
    const [a, b] = memPair();
    const [srv, cli] = await Promise.all([
      Session.accept(b, { schema: sc, handlers: { 'sparrow.nodes': { watch: src.handler } } }),
      Session.connect(a, {}),
    ]);
    return { src, srv, cli, sc };
  }

  it('delivers the first status at once and each change after it, until stopped', async () => {
    const { src, cli, sc } = await pair(nodesFacet(21));
    const got: number[][] = [];
    const stop = watchNodeStatus(cli, sc, (ids) => got.push(ids));
    await eventually(() => got.length === 1, 'the first status');
    expect(got).toEqual([[]]);
    src.set([30, 20]);
    await eventually(() => got.length === 2, 'a change');
    expect(got[1]).toEqual([20, 30]);
    stop();
    await eventually(() => src.watches === 0, 'the hub to see the cancel');
    src.set([]);
    expect(got).toHaveLength(2);
    await cli.close();
  });

  it('does nothing without a sparrow.nodes facet that implements the interface', async () => {
    const wrong = new FacetBuilder('sparrow.nodes', '1.0.0', { id: 21 }).build();
    const { src, cli, sc } = await pair(wrong);
    const got: number[][] = [];
    watchNodeStatus(cli, sc, (ids) => got.push(ids))();
    watchNodeStatus(cli, makeSchema('app', '1.0.0', []), (ids) => got.push(ids))();
    expect(src.watches).toBe(0);
    expect(got).toEqual([]);
    await cli.close();
  });
});

describe('the hull keeps the offline set', () => {
  it('follows facets going down and up, by ID and by name', async () => {
    const { hull, srv, hosts, seen } = setup();
    await hull.start();
    const host = hosts[0];
    await eventually(() => srv.nodes.watches === 1, 'the watch');
    expect(host.isOffline(17)).toBe(false);
    srv.nodes.set([17]);
    await eventually(() => host.isOffline(17), 'feat.a offline');
    expect(host.isOffline('feat.a')).toBe(true);
    expect(host.isOffline('feat.b')).toBe(false);
    expect(host.isOffline('nope')).toBe(false);
    srv.nodes.set([17, 18]);
    await eventually(() => host.isOffline(18), 'feat.b offline');
    srv.nodes.set([]);
    await eventually(() => !host.isOffline('feat.a') && !host.isOffline(18), 'both online');
    expect(seen).toEqual([[17], [17, 18], []]);
    await hull.stop();
  });

  it('tells a module listener, and stops telling it once it unsubscribes', async () => {
    const { hull, srv, hosts } = setup();
    await hull.start();
    const got: number[][] = [];
    const off = hosts[0].onNodeStatusChange((s) => got.push([...s]));
    srv.nodes.set([18]);
    await eventually(() => got.length === 1, 'the listener');
    expect(got).toEqual([[18]]);
    off();
    srv.nodes.set([]);
    await eventually(() => !hull.isOffline(18), 'the set to clear');
    expect(got).toHaveLength(1);
    await hull.stop();
  });

  it('keeps IDs the schema does not list yet, and the set across a schema update', async () => {
    const { hull, srv, hosts } = setup();
    await hull.start();
    srv.nodes.set([19, 17]);
    await eventually(() => hull.isOffline(19), 'an unlisted ID');
    expect(hull.isOffline(17)).toBe(true);
    await srv.updateSchema([featFacet(17, 'feat.a'), featFacet(18, 'feat.b'), featFacet(19, 'feat.c'), nodesFacet(21)]);
    await eventually(() => hull.schema.facets.some((f) => f.id === 19), 'the schema update');
    expect(hosts[0].isOffline('feat.c')).toBe(true);
    expect(hosts[0].isOffline(17)).toBe(true);
    expect(srv.nodes.watches).toBe(1);
    await hull.stop();
  });

  it('clears the set and tells listeners when the link drops, and starts again on reconnect', async () => {
    const { hull, srv, clock, seen } = setup();
    await hull.start();
    srv.nodes.set([17]);
    await eventually(() => hull.isOffline(17), 'feat.a offline');
    await srv.dropLink();
    await flush();
    await eventually(() => hull.state.status === 'disconnected', `the drop (${hull.state.status})`);
    expect(hull.isOffline(17)).toBe(false);
    expect(seen).toEqual([[17], []]);
    await eventually(() => srv.nodes.watches === 0, 'the old watch to end');
    srv.nodes.set([18]);
    for (let i = 0; i < 20 && hull.state.status !== 'connected'; i++) {
      await clock.advance(1000);
      if (hull.state.status === 'connecting') await eventually(() => hull.state.status !== 'connecting', 'the attempt');
    }
    await eventually(() => hull.isOffline(18), 'the new status');
    expect(hull.isOffline(17)).toBe(false);
    await hull.stop();
  });

  it('has nothing offline, and starts no watch, against a hub without sparrow.nodes', async () => {
    const { hull, srv, seen } = setup([featFacet(17, 'feat.a')]);
    await hull.start();
    expect(srv.nodes.watches).toBe(0);
    expect(hull.isOffline(17)).toBe(false);
    expect(seen).toEqual([]);
    await hull.stop();
  });

  it('starts the watch when a schema update adds the facet', async () => {
    const { hull, srv } = setup([featFacet(17, 'feat.a')]);
    await hull.start();
    srv.nodes.set([17]);
    await srv.updateSchema([featFacet(17, 'feat.a'), nodesFacet(21)]);
    await eventually(() => hull.isOffline(17), 'the watch after the update');
    await hull.stop();
  });
});
