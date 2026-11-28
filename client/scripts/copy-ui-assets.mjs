// Copies the hub UI's stylesheet and brand marks next to the compiled module, which loads them by URL.
import { cpSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';

const root = join(dirname(fileURLToPath(import.meta.url)), '..');
const from = join(root, 'src', 'ui');
const to = join(root, 'dist', 'ui');
cpSync(join(from, 'sparrow-ui.css'), join(to, 'sparrow-ui.css'));
cpSync(join(from, 'brand'), join(to, 'brand'), { recursive: true });
