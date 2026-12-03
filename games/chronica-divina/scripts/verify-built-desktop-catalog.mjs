import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
export function verifyBuiltDesktopCatalog(root = fileURLToPath(new URL('../', import.meta.url))) {
  const walk = dir => {
    for (const e of fs.readdirSync(dir, { withFileTypes: true })) {
      const file = path.join(dir, e.name);
      if (e.isDirectory()) walk(file);
      else if (/\.(m?js|html)$/.test(e.name) && fs.readFileSync(file, 'utf8').includes('/api/portable/manifest')) {
        throw Error('Retired distribution URL in ' + file);
      }
    }
  };
  walk(path.join(root, 'dist'));
}
if (process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url)) verifyBuiltDesktopCatalog();
