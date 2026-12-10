// Real headless Chromium browser E2E test (set SPARROW_BROWSER=1 to run).
// Exercises the full browser runtime against real sparrow hub, sparrow admin,
// and sparrow echo processes:
//   - real window.fetch (CORS + Authorization), real WebCrypto Ed25519
//   - real HTTP/3 WebTransport (default, with serverCertificateHashes) + leased streams
//   - real WebSocket fallback when WebTransport is disabled
//   - a reload that connects again
//   - live SchemaUpdates as a node is disabled and enabled, plus Alice/Bob policy isolation
import { execFileSync, spawn, type ChildProcess } from 'node:child_process';
import { existsSync, mkdirSync, mkdtempSync, readdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import http from 'node:http';
import { homedir, tmpdir } from 'node:os';
import { dirname, extname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { afterAll, beforeAll, describe, expect, it } from 'vitest';

import { eventually } from './helpers.js';

const ROOT_DIR = join(dirname(fileURLToPath(import.meta.url)), '..', '..', '..');
const GO_DIR = join(ROOT_DIR, 'go');

function findChromium(): string | undefined {
  if (process.env.SPARROW_CHROMIUM && existsSync(process.env.SPARROW_CHROMIUM)) {
    return process.env.SPARROW_CHROMIUM;
  }
  const pwDir = join(homedir(), '.cache', 'ms-playwright');
  if (existsSync(pwDir)) {
    for (const d of readdirSync(pwDir).filter((x) => x.startsWith('chromium-')).sort().reverse()) {
      const candidate = join(pwDir, d, 'chrome-linux64', 'chrome');
      if (existsSync(candidate)) return candidate;
    }
  }
  for (const p of ['/usr/bin/google-chrome', '/usr/bin/chromium', '/usr/bin/chromium-browser']) {
    if (existsSync(p)) return p;
  }
  return undefined;
}

const chromeBin = findChromium();
const runBrowser = Boolean(process.env.SPARROW_BROWSER) && Boolean(chromeBin) && !process.env.SPARROW_SKIP_GO;

async function launchCDP(bin: string, profileDir: string) {
  const proc = spawn(
    bin,
    ['--headless=new', '--no-sandbox', '--disable-gpu', '--remote-debugging-port=0', `--user-data-dir=${profileDir}`, 'about:blank'],
    { stdio: ['ignore', 'pipe', 'pipe'] },
  );
  let wsUrl = '';
  await new Promise<void>((resolve, reject) => {
    const t = setTimeout(() => reject(new Error('Chrome did not print DevTools URL')), 15_000);
    proc.stderr.on('data', (d) => {
      const m = d.toString().match(/DevTools listening on (ws:\/\/\S+)/);
      if (m) {
        wsUrl = m[1];
        clearTimeout(t);
        resolve();
      }
    });
    proc.on('exit', (code) => {
      clearTimeout(t);
      reject(new Error(`Chrome exited early (${code})`));
    });
  });
  const port = new URL(wsUrl).port;
  const targets = (await fetch(`http://127.0.0.1:${port}/json/list`).then((r) => r.json())) as Array<{
    type: string;
    webSocketDebuggerUrl: string;
  }>;
  const page = targets.find((t) => t.type === 'page')!;
  const ws = new WebSocket(page.webSocketDebuggerUrl);
  await new Promise<void>((resolve) => {
    ws.onopen = () => resolve();
  });

  let seq = 0;
  const pending = new Map<number, { resolve: (v: any) => void; reject: (e: Error) => void }>();
  const errors: string[] = [];

  ws.onmessage = (ev) => {
    const msg = JSON.parse(String(ev.data));
    if (msg.id && pending.has(msg.id)) {
      const p = pending.get(msg.id)!;
      pending.delete(msg.id);
      if (msg.error) p.reject(new Error(msg.error.message));
      else p.resolve(msg.result);
      return;
    }
    if (msg.method === 'Runtime.exceptionThrown') {
      const d = msg.params.exceptionDetails;
      errors.push(`${d.text} ${d.exception?.description ?? ''}`.trim());
    } else if (msg.method === 'Log.entryAdded' && msg.params.entry.level === 'error') {
      errors.push(String(msg.params.entry.text));
    }
  };

  const send = (method: string, params: Record<string, unknown> = {}) => {
    const id = ++seq;
    ws.send(JSON.stringify({ id, method, params }));
    return new Promise<any>((resolve, reject) => pending.set(id, { resolve, reject }));
  };

  const evalJS = async <T = any>(expression: string): Promise<T> => {
    const r = await send('Runtime.evaluate', { expression, awaitPromise: true, returnByValue: true });
    if (r.exceptionDetails) {
      throw new Error(r.exceptionDetails.exception?.description ?? r.exceptionDetails.text);
    }
    return r.result.value as T;
  };

  await send('Page.enable');
  await send('Runtime.enable');
  await send('Log.enable');

  return {
    send,
    evalJS,
    errors,
    close() {
      ws.close();
      proc.kill('SIGTERM');
    },
  };
}

describe.skipIf(!runBrowser)('real Chromium browser E2E (WebTransport + WebSocket)', () => {
  let workDir = '';
  let hubBin = '';
  let adminBin = '';
  let echoBin = '';
  const procs: ChildProcess[] = [];

  beforeAll(() => {
    workDir = mkdtempSync(join(tmpdir(), 'sparrow-browser-e2e-'));
    const binDir = join(workDir, 'bin');
    mkdirSync(binDir, { recursive: true });
    hubBin = join(binDir, 'sparrow');
    adminBin = join(binDir, 'sparrow');
    echoBin = join(binDir, 'sparrow');
    execFileSync('go', ['build', '-o', hubBin, './cmd/sparrow'], { cwd: GO_DIR, stdio: 'inherit' });
  }, 180_000);

  afterAll(async () => {
    for (const p of procs) {
      if (!p.killed && p.exitCode === null) p.kill('SIGTERM');
    }
    await new Promise((r) => setTimeout(r, 200));
    for (const p of procs) {
      if (p.exitCode === null) p.kill('SIGKILL');
    }
    if (workDir) rmSync(workDir, { recursive: true, force: true });
  });

  it('connects over WebTransport by default, falls back to WebSocket, and follows live SchemaUpdates', async () => {
    const dataDir = join(workDir, 'data');
    mkdirSync(dataDir, { recursive: true });

    const hubCfg = join(workDir, 'hub.json');
    const addrFile = join(workDir, 'addrs.json');
    writeFileSync(
      hubCfg,
      JSON.stringify({
        webtransport: '127.0.0.1:0',
        websocket: '127.0.0.1:0',
        websocketPlain: true,
        selfSigned: true,
        dataDir,
        bootstrap: [{ principal: 'user:admin', credential: 'admin-secret' }],
        tokens: [
          { token: 'alice-token', principal: 'user:alice', groups: ['group:all', 'group:beta'] },
          { token: 'bob-token', principal: 'user:bob', groups: ['group:all'] },
        ],
        web: true,
        allowedOrigins: ['*'],
        log: 'warn',
      }),
    );

    procs.push(spawn(hubBin, ['hub', '-config', hubCfg, '-addr-file', addrFile], { stdio: 'ignore' }));
    await eventually(() => existsSync(addrFile), 'hub addr file', 15_000);
    const addrs = JSON.parse(readFileSync(addrFile, 'utf8')) as { websocket: string; webtransport: string; web: string };

    const runAdmin = (args: string[]) =>
      execFileSync(adminBin, ['admin', '-url', addrs.websocket, '-token', 'admin-secret', ...args], { encoding: 'utf8' });
    runAdmin(['set-secret', 'shell-cred', 'shell-secret']);
    runAdmin(['set-secret', 'feat-cred', 'feat-secret']);

    const commit = (featEnabled: boolean) => {
      const p = join(workDir, `doc-${Date.now()}.json`);
      writeFileSync(
        p,
        JSON.stringify({
          nodes: {
            shell: { link: { credential: 'shell-cred' } },
            feat: { link: { credential: 'feat-cred' }, enabled: featEnabled },
          },
          grants: [
            { principal: 'group:all', target: 'shell', level: 'use' },
            { principal: 'group:beta', target: 'feat', level: 'use' },
          ],
        }),
      );
      runAdmin(['commit', p]);
    };
    commit(true);

    procs.push(spawn(echoBin, ['echo', '-id', 'shell', '-hub', addrs.websocket, '-credential', 'shell-secret', '-backoff', '50ms'], { stdio: 'ignore' }));
    const featArgs = ['echo', '-id', 'feat', '-hub', addrs.websocket, '-credential', 'feat-secret', '-backoff', '50ms'];
    const featNode = spawn(echoBin, featArgs, { stdio: 'ignore' });
    procs.push(featNode);

    const html = `<!doctype html><html><head><meta charset="utf-8" />
      <script type="importmap">{"imports":{"@aiviarium/sparrow":"/packages/sparrow/dist/index.js","@aiviarium/sparrow-client":"/packages/client/dist/index.js"}}</script>
      </head><body><script type="module">
        import { createHubConnection } from '@aiviarium/sparrow-client';
        window.connectAs = async ({ token, disableWT }) => {
          if (window._conn) await window._conn.stop();
          const conn = createHubConnection({
            baseUrl: ${JSON.stringify(addrs.web)},
            WebTransport: disableWT ? undefined : globalThis.WebTransport,
            connectTransport: disableWT
              ? async (ep, opts) => {
                  const { connectBrowserTransport } = await import('@aiviarium/sparrow-client');
                  return connectBrowserTransport({ websocket: ep.websocket }, opts);
                }
              : undefined,
            authorize: ({ headers }) => { headers.Authorization = 'Bearer ' + token; },
            reconnect: false,
          });
          window._conn = conn;
          await conn.start();
          return { binding: conn.state.binding, facets: window.facetNames() };
        };
        window.facetNames = () => window._conn.schema.facets.map((f) => f.name).filter((n) => !n.startsWith('sparrow')).sort();
      </script></body></html>`;

    const MIME: Record<string, string> = { '.js': 'text/javascript', '.html': 'text/html', '.map': 'application/json' };
    const srv = http.createServer((req, res) => {
      const u = (req.url || '/').split('?')[0];
      if (u === '/favicon.ico') {
        res.writeHead(204);
        res.end();
        return;
      }
      if (u === '/') {
        res.writeHead(200, { 'Content-Type': 'text/html' });
        res.end(html);
        return;
      }
      if (u.startsWith('/packages/sparrow/dist/') || u.startsWith('/packages/client/dist/')) {
        const fp = join(ROOT_DIR, u);
        if (existsSync(fp)) {
          res.writeHead(200, { 'Content-Type': MIME[extname(fp)] ?? 'application/octet-stream' });
          res.end(readFileSync(fp));
          return;
        }
      }
      res.writeHead(404);
      res.end();
    });
    await new Promise<void>((r) => srv.listen(0, '127.0.0.1', () => r()));
    const pagePort = (srv.address() as { port: number }).port;

    const cdp = await launchCDP(chromeBin!, join(workDir, 'chrome-profile'));
    try {
      await cdp.send('Page.navigate', { url: `http://127.0.0.1:${pagePort}/` });
      await new Promise((r) => setTimeout(r, 400));

      const waitFor = async (expr: string, what: string, ms = 15_000) => {
        const deadline = Date.now() + ms;
        while (Date.now() < deadline) {
          if (await cdp.evalJS<boolean>(expr)) return;
          await new Promise((r) => setTimeout(r, 50));
        }
        throw new Error(`timed out waiting for ${what}`);
      };

      // 1. Alice connects over WebTransport (default), sees shell and feat, and calls feat.
      const r1 = await cdp.evalJS<{ binding: string; facets: string[] }>(`window.connectAs({ token: 'alice-token', disableWT: false })`);
      expect(r1.binding).toBe('webtransport');
      await waitFor(`window.facetNames().includes('feat')`, 'feat in the page');
      expect(await cdp.evalJS<string>(`window._conn.session.call('feat', 'whoami')`)).toBe('user:alice');
      expect(await cdp.evalJS<string>(`window._conn.session.call('feat', 'reverse', 'Sparrow')`)).toBe('worrapS');

      // 2. Disable feat on the hub -> it leaves the page's schema.
      commit(false);
      await waitFor(`!window.facetNames().includes('feat')`, 'feat to leave the schema');
      expect(await cdp.evalJS<string[]>(`window.facetNames()`)).toEqual(['shell']);

      // 3. Re-enable feat -> it is back, and callable.
      commit(true);
      await waitFor(`window.facetNames().includes('feat')`, 'feat back in the schema');
      expect(await cdp.evalJS<string>(`window._conn.session.call('feat', 'reverse', 'Sparrow')`)).toBe('worrapS');

      // 3b. sparrow.nodes: the feat node dies -> the page sees it offline, and online again when it dials back in.
      expect(await cdp.evalJS<boolean>(`window._conn.isOffline('feat')`)).toBe(false);
      featNode.kill('SIGKILL');
      await waitFor(`window._conn.isOffline('feat')`, 'feat offline in the page');
      expect(await cdp.evalJS<boolean>(`window._conn.isOffline('shell')`)).toBe(false);
      const featAgain = spawn(echoBin, featArgs, { stdio: 'ignore' });
      procs.push(featAgain);
      await waitFor(`!window._conn.isOffline('feat')`, 'feat online again in the page');

      // 4. Bob connects over the WebSocket fallback -> only sees shell.
      const rBob = await cdp.evalJS<{ binding: string; facets: string[] }>(`window.connectAs({ token: 'bob-token', disableWT: true })`);
      expect(rBob.binding).toBe('websocket');
      expect(rBob.facets).toEqual(['shell']);

      // 5. Alice reconnects over WebTransport.
      const rReload = await cdp.evalJS<{ binding: string; facets: string[] }>(`window.connectAs({ token: 'alice-token', disableWT: false })`);
      expect(rReload.binding).toBe('webtransport');
      expect(rReload.facets).toEqual(['feat', 'shell']);

      expect(cdp.errors).toEqual([]);
    } finally {
      cdp.close();
      srv.close();
    }
  }, 60_000);
});
