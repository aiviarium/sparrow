// Copies the hub UI's stylesheets (sparrow-ui.css imports tokens.css) and brand marks next to the compiled module, which loads them by URL.
import { cpSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';

const root = join(dirname(fileURLToPath(import.meta.url)), '..');
const from = join(root, 'src', 'ui');
const to = join(root, 'dist', 'ui');
for (const css of ['sparrow-ui.css', 'tokens.css']) cpSync(join(from, css), join(to, css));
cpSync(join(from, 'brand'), join(to, 'brand'), { recursive: true });
// sparrow.terminal@1 loads its emulator's stylesheet next to itself when it mounts.
cpSync(join(root, 'node_modules', '@xterm', 'xterm', 'css', 'xterm.css'), join(to, 'kit', 'xterm.css'));
// The playground's page and stylesheet; whoever serves the page fills in its import map.
for (const f of ['index.html', 'playground.css']) cpSync(join(from, 'playground', f), join(to, 'playground', f));
