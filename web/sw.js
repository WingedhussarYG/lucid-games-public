// Lucid Games Public: the service worker for user mods (runtime/mods.js). It is only registered in a browser that has a
// mod installed, and goes away again when the last one is removed.
// It answers two addresses, for game pages only, from this browser's own IndexedDB:
//   /api/mods                          the mods switched on for the game that asks (checked again), as on the desktop launcher
//   /__lucid_mods/<id>/assets/<path>   an image that one of those mods lists for that game: PNG, WebP or JPEG, sent with
//                                      Content-Security-Policy: sandbox and nosniff. mod.json and every other file: 404.
// Every other request (pages, game files, saves, Google Drive) is not touched: the handler returns without answering
// and the browser fetches it as if there were no worker. Nothing is cached and nothing is sent anywhere.
importScripts('/_site/mods.js');
const M = self.lgpMods;
self.addEventListener('install', () => self.skipWaiting());
self.addEventListener('activate', e => e.waitUntil(self.clients.claim()));
const HEAD = { 'Cache-Control': 'no-store', 'X-Content-Type-Options': 'nosniff', 'Content-Security-Policy': "sandbox; default-src 'none'", 'Cross-Origin-Resource-Policy': 'same-origin', 'Referrer-Policy': 'no-referrer' };
const reply = (status, body = null, more = {}) => new Response(body, { status, headers: { ...HEAD, ...more } });
const slugOf = url => { try { const u = new URL(url); return u.origin === self.location.origin ? /^\/play\/([a-z0-9-]+)\//.exec(u.pathname)?.[1] || '' : ''; } catch { return ''; } };
// the game whose page asks: the client (the game's frame), else the referrer
async function asker(event) {
  let slug = '';
  try { const c = event.clientId && await self.clients.get(event.clientId); if (c) slug = slugOf(c.url); } catch {}
  slug ||= slugOf(event.request.referrer);
  return M.GAMES.includes(slug) ? slug : '';
}
// the manifest of a game and the set of image addresses it may load, kept until the mods change (state.rev)
const cache = new Map();
async function modsOf(slug) {
  const rev = await M.revision(), hit = cache.get(slug);
  if (hit && hit.rev === rev && Date.now() - hit.at < 60000) return hit;
  const manifest = await M.active(slug), allowed = new Set();
  for (const mod of manifest?.mods || []) for (const a of mod.assets) allowed.add(a);
  if (manifest) delete manifest.rev;
  const entry = { rev, at: Date.now(), manifest, allowed }; cache.set(slug, entry); return entry;
}
async function answer(event, url) {
  try {
    const head = event.request.method === 'HEAD';
    if (!['GET', 'HEAD'].includes(event.request.method)) return reply(405);
    const slug = await asker(event); if (!slug) return reply(404);
    const { manifest, allowed } = await modsOf(slug);
    if (url.pathname === '/api/mods') return reply(200, head ? null : JSON.stringify(manifest || { schema: 1, game: slug, mods: [] }), { 'Content-Type': 'application/json; charset=utf-8' });
    // only an address exactly as the manifest lists it (no escapes, no query games)
    const m = /^\/__lucid_mods\/([a-z0-9][a-z0-9-]{1,46}[a-z0-9])\/(assets\/[A-Za-z0-9._\/-]{1,200})$/.exec(url.pathname);
    if (!m || !allowed.has(url.pathname)) return reply(404);
    const file = await M.image(m[1], m[2]); if (!file) return reply(404);
    return reply(200, head ? null : file.bytes, { 'Content-Type': file.type, 'Content-Length': String(file.bytes.length) });
  } catch (e) { console.warn(e); return reply(404); }
}
self.addEventListener('fetch', event => {
  let url; try { url = new URL(event.request.url); } catch { return; }
  if (url.origin !== self.location.origin || (url.pathname !== '/api/mods' && !url.pathname.startsWith('/__lucid_mods/'))) return;
  event.respondWith(answer(event, url));
});
