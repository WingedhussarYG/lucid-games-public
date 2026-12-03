// Lucid Games Public: the Worker behind the static site.
// Every page and game file is a static asset and is served without running this code.
// The Worker only sees requests that matched no asset. It has no secrets, accounts or storage.
const SITE_PREFIX = /^\/(play|_site|wiki|launcher)\//;
const page = (status, text) => new Response(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Lucid Games Public</title><body style="font:16px/1.6 system-ui,sans-serif;background:#f6f2e9;color:#1d2733;display:grid;place-content:center;min-height:100vh;margin:0;text-align:center"><p>${text}</p><p><a href="/" style="color:#0b6b6b">Lucid Games Public</a></p>`, { status, headers: { 'Content-Type': 'text/html; charset=utf-8', 'Cache-Control': 'no-store' } });
export default {
  async fetch(request) {
    const url = new URL(request.url);
    if (!['GET', 'HEAD'].includes(request.method)) return new Response('Method not allowed', { status: 405 });
    const game = /^\/play\/([a-z0-9-]+)$/.exec(url.pathname);
    if (game) return Response.redirect(new URL(url.pathname + '/' + url.search, url), 302);
    if (url.pathname === '/wiki') return Response.redirect(new URL('/wiki/' + url.search, url), 302);
    // A game asked for a root address such as /images/x.webp: the file is in that game's own folder.
    if (!SITE_PREFIX.test(url.pathname)) {
      let from = null;
      try { const r = new URL(request.headers.get('referer') || ''); if (r.origin === url.origin) from = /^\/play\/([a-z0-9-]+)\//.exec(r.pathname)?.[1]; } catch {}
      if (from) return Response.redirect(new URL('/play/' + from + '/app' + url.pathname + url.search, url), 307);
    }
    return page(404, 'Page not found.');
  },
};
