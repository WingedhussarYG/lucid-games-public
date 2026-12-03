import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

export function verifyDesktopSync(root = fileURLToPath(new URL('../', import.meta.url))) {
  for (const relative of ['lib/portable-previous.json', 'lib/portable-releases.json', 'app/api/portable/[asset]/route.ts', 'app/api/portable-upload/[part]/route.ts']) {
    if (fs.existsSync(path.join(root, relative))) throw Error('Retired game distribution route or catalog in public source: ' + relative);
  }
}
if (process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url)) verifyDesktopSync();
