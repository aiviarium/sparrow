// End-to-end test against real sparrow hub, sparrow admin, and sparrow echo processes:
// - Hub starts with Web Profile enabled and two concurrent users (alice & bob).
// - Dial-in node "shell" is visible to both; both connect concurrently and call it.
// - Dynamically register & dial in a second node "feat" via sparrow.hub.admin. alice (group:beta) receives the
//   SchemaUpdate and calls it; bob (no grant on "feat") does not see it.
// - alice opens a duplex call whose input holds a byte stream over her native session, as the code bridge does for
//   code a view brings (sparrow.views.code.channel_session): bytes go in, and come back before the input ends.
// - alice sees "feat" offline when its node dies and online when it dials in again (sparrow.nodes).
// - Disabling "feat" via sparrow.hub.admin removes it from alice's schema.
import { spawn, execFileSync, type ChildProcess } from 'node:child_process';
import { mkdtempSync, mkdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { afterAll, beforeAll, describe, expect, it } from 'vitest';
import WebSocket from 'ws';
import { createHubConnection, openChannel } from '../src/index.js';
import { eventually } from './helpers.js';

const ROOT_DIR = join(dirname(fileURLToPath(import.meta.url)), '..', '..', '..');
const GO_DIR = join(ROOT_DIR, 'go');
const skip = Boolean(process.env.SPARROW_SKIP_GO);

describe.skipIf(skip)('E2E with sparrow hub, sparrow admin, and sparrow echo', () => {
  let workDir = '';
  let hubBin = '';
  let adminBin = '';
  let echoBin = '';
  const procs: ChildProcess[] = [];

  beforeAll(() => {
    workDir = mkdtempSync(join(tmpdir(), 'sparrow-client-e2e-'));
    const binDir = join(workDir, 'bin');
    mkdirSync(binDir, { recursive: true });
    hubBin = join(binDir, 'sparrow');
    adminBin = join(binDir, 'sparrow');
    echoBin = join(binDir, 'sparrow');
    execFileSync('go', ['build', '-o', hubBin, './cmd/sparrow'], { cwd: GO_DIR, stdio: 'inherit' });
  }, 180_000);

  afterAll(async () => {
    for (const p of procs) {
      if (!p.killed && p.exitCode === null) {
        p.kill('SIGTERM');
      }
    }
    await new Promise((r) => setTimeout(r, 200));
    for (const p of procs) {
      if (p.exitCode === null) p.kill('SIGKILL');
    }
    if (workDir) rmSync(workDir, { recursive: true, force: true });
  });

  function spawnManaged(bin: string, args: string[]): { proc: ChildProcess; stderr: () => string } {
    const child = spawn(bin, args, { stdio: ['ignore', 'pipe', 'pipe'] });
    let errLog = '';
    child.stderr?.on('data', (d) => {
      errLog += d.toString();
    });
    procs.push(child);
    return { proc: child, stderr: () => errLog };
  }

  function runAdmin(wsUrl: string, args: string[]): string {
    return execFileSync(adminBin, ['admin', '-url', wsUrl, '-token', 'admin-secret', ...args], {
      encoding: 'utf8',
    });
  }

  it('keeps two concurrent users on their own schemas as nodes come, go and are disabled', async () => {
    const dataDir = join(workDir, 'data');
    mkdirSync(dataDir, { recursive: true });

    // 1. Start sparrow hub with plain HTTP/WebSocket listener and Web Profile enabled.
    const hubCfgPath = join(workDir, 'hub.json');
    const addrPath = join(workDir, 'addrs.json');
    writeFileSync(
      hubCfgPath,
      JSON.stringify({
        websocket: '127.0.0.1:0',
        websocketPlain: true,
        dataDir,
        bootstrap: [{ principal: 'user:admin', credential: 'admin-secret' }],
        tokens: [
          { token: 'alice-token', principal: 'user:alice', groups: ['group:all', 'group:beta'] },
          { token: 'bob-token', principal: 'user:bob', groups: ['group:all'] },
        ],
        web: true,
        allowedOrigins: ['*'],
        log: 'warn',
        shutdownGraceMs: 2000,
        connectTimeoutMs: 5000,
      }),
    );

    const hubProc = spawnManaged(hubBin, ['hub', '-config', hubCfgPath, '-addr-file', addrPath]);
    await eventually(() => {
      try {
        JSON.parse(readFileSync(addrPath, 'utf8'));
        return true;
      } catch {
        return false;
      }
    }, `sparrow hub addr file (${hubProc.stderr()})`, 15_000);

    const addrs = JSON.parse(readFileSync(addrPath, 'utf8')) as { websocket: string; web: string };

    // 2. Configure secrets and initial node "shell" (visible to group:all).
    runAdmin(addrs.websocket, ['set-secret', 'shell-cred', 'shell-secret']);
    runAdmin(addrs.websocket, ['set-secret', 'feat-cred', 'feat-secret']);

    const doc1Path = join(workDir, 'doc1.json');
    writeFileSync(
      doc1Path,
      JSON.stringify({
        nodes: {
          shell: { link: { credential: 'shell-cred' } },
        },
        grants: [
          { principal: 'group:all', target: 'shell', level: 'use' },
          { principal: 'group:beta', target: 'feat', level: 'use' },
        ],
      }),
    );
    const commit1 = JSON.parse(runAdmin(addrs.websocket, ['commit', '-confirm-within', '10000', '-confirm', doc1Path]));
    expect(commit1.revision).toBe(1);

    // Start "shell" dial-in node.
    spawnManaged(echoBin, [
      'echo',
      '-id', 'shell',
      '-hub', addrs.websocket,
      '-credential', 'shell-secret',
      '-backoff', '50ms',
      '-backoff-max', '200ms',
    ]);

    // 3. Connect two concurrent users (alice & bob).
    const connectUser = (token: string) =>
      createHubConnection({
        baseUrl: addrs.web,
        authorize: ({ headers }) => {
          headers.Authorization = `Bearer ${token}`;
        },
        WebSocket: WebSocket as unknown as new (url: string, p?: string | string[]) => any,
        reconnect: false,
      });

    const alice = connectUser('alice-token');
    const bob = connectUser('bob-token');
    await Promise.all([alice.start(), bob.start()]);

    const facetNames = (c: typeof alice) => c.schema.facets.map((f) => f.name).filter((n) => !n.startsWith('sparrow'));
    await eventually(() => facetNames(alice).includes('shell') && facetNames(bob).includes('shell'), 'both users see shell', 15_000);
    expect(await alice.session!.call('shell', 'echo', 'hello-alice')).toBe('hello-alice');
    expect(await bob.session!.call('shell', 'echo', 'hello-bob')).toBe('hello-bob');
    expect(facetNames(alice)).toEqual(['shell']);
    expect(facetNames(bob)).toEqual(['shell']);

    // A duplex call over alice's session, written in JSON with its input's byte stream at a pointer: the node
    // answers the first bytes before the rest are sent, and the call ends once the input does.
    const heard: number[] = [];
    let ended!: (r?: { value?: unknown; error?: string }) => void;
    const over = new Promise<{ value?: unknown; error?: string } | undefined>((done) => (ended = done));
    const sink = { item() {}, data: (_path: string, bytes: Uint8Array) => void heard.push(...bytes), end: ended };
    const tunnel = await openChannel(alice.session!, 'shell', 'tunnel', { port: 5900 }, sink, new AbortController().signal);
    await tunnel.write('/data', new TextEncoder().encode('ping'), false);
    await eventually(() => new TextDecoder().decode(new Uint8Array(heard)) === 'port 5900: ping', 'the first bytes come back', 15_000);
    await tunnel.write('/data', new TextEncoder().encode(' pong'), true);
    await tunnel.close();
    expect(await over).toBeUndefined();
    expect(new TextDecoder().decode(new Uint8Array(heard))).toBe('port 5900: ping pong');

    // 4. Dynamically install a new feature node "feat" via sparrow.hub.admin and dial it in.
    const doc2Path = join(workDir, 'doc2.json');
    writeFileSync(
      doc2Path,
      JSON.stringify({
        nodes: {
          shell: { link: { credential: 'shell-cred' } },
          feat: { link: { credential: 'feat-cred' } },
        },
        grants: [
          { principal: 'group:all', target: 'shell', level: 'use' },
          { principal: 'group:beta', target: 'feat', level: 'use' },
        ],
      }),
    );
    const commit2 = JSON.parse(runAdmin(addrs.websocket, ['commit', '-confirm-within', '10000', '-confirm', doc2Path]));
    expect(commit2.revision).toBe(2);

    const featArgs = [
      'echo',
      '-id', 'feat',
      '-hub', addrs.websocket,
      '-credential', 'feat-secret',
      '-backoff', '50ms',
      '-backoff-max', '200ms',
    ];
    const featNode = spawnManaged(echoBin, featArgs);

    // alice (in group:beta) receives the SchemaUpdate and calls feat; bob (not in group:beta) never sees it.
    await eventually(() => facetNames(alice).includes('feat'), 'alice sees feat', 15_000);
    expect(await alice.session!.call('feat', 'echo', 'hello-alice')).toBe('hello-alice');
    expect(facetNames(bob)).toEqual(['shell']);

    // 5. sparrow.nodes: alice sees "feat" go offline when its node dies, and online when it dials in again.
    // Bob cannot see feat, so it is never offline to him.
    const featFacetId = alice.schema.facets.find((f) => f.name === 'feat')!.id;
    const aliceStatus: number[][] = [];
    const stopStatus = alice.onNodeStatusChange((s) => aliceStatus.push([...s]));
    expect(alice.isOffline('feat')).toBe(false);
    featNode.proc.kill('SIGKILL');
    await eventually(() => alice.isOffline('feat'), 'alice sees feat offline', 15_000);
    expect(alice.isOffline(featFacetId)).toBe(true);
    expect(alice.isOffline('shell')).toBe(false);
    expect(bob.isOffline('shell')).toBe(false);
    spawnManaged(echoBin, featArgs);
    await eventually(() => !alice.isOffline('feat'), 'alice sees feat online again', 15_000);
    expect(aliceStatus[0]).toEqual([featFacetId]);
    expect(aliceStatus[aliceStatus.length - 1]).toEqual([]);
    stopStatus();

    // 6. Disable "feat" via sparrow.hub.admin -> alice's schema loses it.
    const doc3Path = join(workDir, 'doc3.json');
    writeFileSync(
      doc3Path,
      JSON.stringify({
        nodes: {
          shell: { link: { credential: 'shell-cred' } },
          feat: { link: { credential: 'feat-cred' }, enabled: false },
        },
        grants: [
          { principal: 'group:all', target: 'shell', level: 'use' },
          { principal: 'group:beta', target: 'feat', level: 'use' },
        ],
      }),
    );
    runAdmin(addrs.websocket, ['commit', doc3Path]);

    await eventually(() => !facetNames(alice).includes('feat'), 'feat leaves alice\'s schema on disable', 15_000);
    expect(facetNames(alice)).toEqual(['shell']);

    await Promise.all([alice.stop(), bob.stop()]);
  }, 60_000);
});
