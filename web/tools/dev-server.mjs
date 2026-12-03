// Local preview: serves dist/assets like Cloudflare static assets and runs dist/worker.mjs for unmatched requests.
//   node tools/dev-server.mjs [port] [dist folder]
import http from 'node:http';
import fs from 'node:fs';
import path from 'node:path';
import { pathToFileURL, fileURLToPath } from 'node:url';
const port = Number(process.argv[2] || 8788), dist = path.resolve(process.argv[3] || path.join(path.dirname(fileURLToPath(import.meta.url)), '../dist'));
const assets = path.join(dist, 'assets'), worker = (await import(pathToFileURL(path.join(dist, 'worker.mjs')).href)).default;
const mime = { html: 'text/html; charset=utf-8', css: 'text/css', js: 'text/javascript', mjs: 'text/javascript', json: 'application/json', svg: 'image/svg+xml', png: 'image/png', jpg: 'image/jpeg', jpeg: 'image/jpeg', webp: 'image/webp', gif: 'image/gif', ico: 'image/x-icon', woff2: 'font/woff2', woff: 'font/woff', ttf: 'font/ttf', wasm: 'application/wasm', mp3: 'audio/mpeg', ogg: 'audio/ogg', mp4: 'video/mp4', txt: 'text/plain; charset=utf-8' };
http.createServer(async (req, res) => {
  try {
    const url = new URL(req.url, 'http://' + req.headers.host); let name;
    try { name = decodeURIComponent(url.pathname); } catch { res.writeHead(400).end(); return; }
    if (name.endsWith('/')) name += 'index.html';
    const file = path.join(assets, name);
    if (file.startsWith(assets + path.sep) && !name.startsWith('/_headers') && fs.statSync(file, { throwIfNoEntry: false })?.isFile()) {
      res.writeHead(200, { 'Content-Type': mime[file.split('.').pop().toLowerCase()] || 'application/octet-stream', 'Content-Length': fs.statSync(file).size, 'X-Content-Type-Options': 'nosniff', 'Referrer-Policy': 'same-origin', 'Cache-Control': 'no-cache' });
      if (req.method === 'HEAD') res.end(); else fs.createReadStream(file).pipe(res); return;
    }
    const out = await worker.fetch(new Request(url, { method: req.method, headers: req.headers, redirect: 'manual' }), {});
    res.writeHead(out.status, Object.fromEntries(out.headers)); res.end(Buffer.from(await out.arrayBuffer()));
  } catch (e) { res.writeHead(500).end(String(e)); }
}).listen(port, '127.0.0.1', () => console.log('http://127.0.0.1:' + port));
