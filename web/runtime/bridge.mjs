// Lucid Games Public web runtime: runs a game's API routes inside the browser tab.
// The game's database is SQLite (sql.js, WebAssembly) and lives only in this browser's IndexedDB.
// There is no account and no server-side storage; the unified save file is the way to move progress.
const realFetch = globalThis.fetch.bind(globalThis);
const realStorage = globalThis.localStorage;
const boot = globalThis.__PORTABLE__, BASE = boot.base, slug = boot.slug, mode = boot.mode;
const SITE = '/_site/';
const json = (obj, status = 200) => Response.json(obj, { status });
const hex = b => Array.from(new Uint8Array(b), n => n.toString(16).padStart(2, '0')).join('');
const say = key => globalThis.lgpI18n ? globalThis.lgpI18n.t(key) : key;
const fail = e => { const o = document.createElement('pre'); o.style.cssText = 'position:fixed;inset:0;margin:0;padding:24px;background:#fbf8f1;color:#8a2c14;font:15px/1.6 system-ui;white-space:pre-wrap;z-index:99999'; o.textContent = say('startFailed') + '\n\n' + (e?.userMessage || e?.stack || e); document.body.append(o); };
const notify = state => { try { if (!boot.transfer) parent.postMessage({ lgpSave: state }, location.origin); } catch {} };
const script = src => new Promise((res, rej) => { const s = document.createElement('script'); s.src = src; s.onload = res; s.onerror = () => rej(Error('Failed to load ' + src)); document.head.append(s); });
const reply = out => parent.postMessage({ lgpTransfer: 'done', ...out }, location.origin);
try {
// One tab at a time per game and mode: a second copy would overwrite the first one's database.
const NAME = 'lgp-game-' + slug + '-' + mode;
if (navigator.locks) {
  const got = await new Promise(resolve => { navigator.locks.request(NAME, { ifAvailable: true }, lock => { resolve(!!lock); return lock ? new Promise(() => {}) : undefined; }); });
  if (!got) throw Object.assign(Error('Open in another tab'), { userMessage: say('openElsewhere') });
}
await script(SITE + 'sql-wasm.js');
const idb = await new Promise((res, rej) => { const r = indexedDB.open(NAME, 1); r.onupgradeneeded = () => { r.result.createObjectStore('kv'); r.result.createObjectStore('objects'); }; r.onsuccess = () => res(r.result); r.onerror = () => rej(r.error); });
const tx = (store, m, fn) => new Promise((res, rej) => { const t = idb.transaction(store, m), q = fn(t.objectStore(store)); t.oncomplete = () => res(q?.result); t.onabort = t.onerror = () => rej(t.error); });
const SQL = await globalThis.initSqlJs({ locateFile: f => SITE + f });
const manifest = await (await realFetch(BASE + '/../manifest.json', { cache: 'no-cache' })).json();
const saved = await tx('kv', 'readonly', s => s.get('sqlite'));
const db = new SQL.Database(saved ? new Uint8Array(saved) : undefined);
const pragma = () => db.run('PRAGMA foreign_keys=ON');
pragma();
db.run('CREATE TABLE IF NOT EXISTS _portable_migrations (name TEXT PRIMARY KEY, sha TEXT NOT NULL)');
for (const m of manifest.migrations) {
  const digest = hex(await crypto.subtle.digest('SHA-256', new TextEncoder().encode(m.sql)));
  const row = db.exec('SELECT sha FROM _portable_migrations WHERE name=?', [m.name])[0];
  if (row) { if (row.values[0][0] !== digest) throw Error('Migration changed: ' + m.name); continue; }
  db.run('BEGIN'); try { db.exec(m.sql); db.run('INSERT INTO _portable_migrations VALUES (?,?)', [m.name, digest]); db.run('COMMIT'); } catch (e) { db.run('ROLLBACK'); throw e; }
}
let dirty = !saved, saving = Promise.resolve(), timer = 0, failed = false;
// Another tab's Sports Empire re-reads linked careers when a manager game saves (sent only by the manager games).
const channel = typeof BroadcastChannel === 'function' ? new BroadcastChannel('lgp-saves') : null;
const announce = () => { try { if (['touchline-manager', 'dugout-manager', 'gridiron-manager', 'pit-manager', 'e-champion-manager'].includes(slug) && !boot.transfer) channel?.postMessage({ slug, mode }); } catch {} };
if (slug === 'sports-empire' && channel) channel.onmessage = () => dispatchEvent(new Event('lgp:careers-changed'));
const persist = () => saving = saving.then(async () => {
  if (!dirty) return; dirty = false; notify('stSaving');
  const snapshot = db.export(); pragma();
  await tx('kv', 'readwrite', s => { s.put(snapshot, 'sqlite'); s.put(Date.now(), 'time'); });
  failed = false; notify('stSaved'); announce();
}).catch(e => { dirty = true; failed = true; notify('stFailed'); console.error(e); });
const touch = () => { dirty = true; clearTimeout(timer); timer = setTimeout(persist, 300); };
// A save imported before the import kept the stored revision at or above the state's action guard
// (saveControl.lastActionRevision) refuses every action as stale. Raise such a revision to the guard on load; a row at
// or above it is left alone, so this runs once per stuck row and changes nothing afterwards.
{
  let lifted = 0;
  for (const [table] of db.exec("SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'")[0]?.values || []) {
    const q = '"' + String(table).replace(/"/g, '""') + '"', cols = (db.exec('PRAGMA table_info(' + q + ')')[0]?.values || []).map(r => r[1]);
    if (!cols.includes('state') || !cols.includes('revision')) continue;
    const rows = db.exec('SELECT rowid, revision, state FROM ' + q + " WHERE typeof(revision)='integer' AND typeof(state)='text' AND instr(state, '\"lastActionRevision\"') > 0")[0]?.values || [];
    for (const [rowid, revision, state] of rows) {
      let guard; try { guard = JSON.parse(state)?.saveControl?.lastActionRevision; } catch { continue; }
      if (Number.isSafeInteger(guard) && guard > revision) { db.run('UPDATE ' + q + ' SET revision=? WHERE rowid=? AND revision=?', [guard, rowid, revision]); lifted++; }
    }
  }
  if (lifted) { console.info('lgp: raised ' + lifted + ' saved revision(s) to the game\'s action guard'); touch(); }
}
const bind = v => v === undefined ? null : typeof v === 'boolean' ? (v ? 1 : 0) : v instanceof ArrayBuffer ? new Uint8Array(v) : ArrayBuffer.isView(v) && !(v instanceof Uint8Array) ? new Uint8Array(v.buffer, v.byteOffset, v.byteLength) : typeof v === 'bigint' ? Number(v) : v;
function runOne(sql, args) {
  const st = db.prepare(sql);
  try {
    if (args.length) st.bind(args.map(bind));
    const columns = st.getColumnNames(), results = [];
    while (st.step()) results.push(st.getAsObject());
    const changes = db.getRowsModified(), id = db.exec('SELECT last_insert_rowid()')[0].values[0][0];
    if (!/^\s*(select|pragma|explain)\b/i.test(sql) || changes) touch();
    return { success: true, columns, results, meta: { changes, last_row_id: id, duration: 0, rows_read: results.length, rows_written: changes } };
  } finally { st.free(); }
}
class Statement {
  constructor(sql, args = []) { this.sql = sql; this.args = args; }
  bind(...args) { return new Statement(this.sql, args); }
  async all() { return runOne(this.sql, this.args); }
  run() { return this.all(); }
  async first(column) { const row = (await this.all()).results[0]; return column ? row?.[column] ?? null : row ?? null; }
  async raw(options = {}) { const res = await this.all(); const rows = res.results.map(r => res.columns.map(c => r[c])); return options.columnNames ? [res.columns, ...rows] : rows; }
}
const d1 = {
  prepare: q => new Statement(q),
  async batch(ops) { db.run('BEGIN'); try { const out = ops.map(o => runOne(o.sql, o.args)); db.run('COMMIT'); touch(); return out; } catch (e) { db.run('ROLLBACK'); throw e; } },
  async exec(sqlText) { db.exec(sqlText); touch(); return { duration: 0, count: 1 }; },
};
// Large save bodies are kept as separate IndexedDB records.
async function getObject(key, head = false) {
  const rec = await tx('objects', 'readonly', s => s.get(key)); if (!rec) return null;
  const bytes = rec.bytes, blob = () => new Response(bytes);
  return { key, size: bytes.byteLength, etag: rec.etag, httpEtag: '"' + rec.etag + '"', uploaded: new Date(rec.time || 0), body: head ? null : blob().body,
    text: () => blob().text(), json: () => blob().json(), arrayBuffer: () => blob().arrayBuffer(), writeHttpMetadata(h) { h.set('Content-Type', 'application/json'); } };
}
const bucket = {
  get: key => getObject(key), head: key => getObject(key, true),
  async put(key, value) { const bytes = await new Response(value).arrayBuffer(), etag = hex(await crypto.subtle.digest('SHA-256', bytes)); notify('stSaving'); await tx('objects', 'readwrite', s => s.put({ bytes, etag, time: Date.now() }, key)); notify('stSaved'); return { key, size: bytes.byteLength, etag, httpEtag: '"' + etag + '"' }; },
  async delete(keys) { const list = Array.isArray(keys) ? keys : [keys]; await tx('objects', 'readwrite', s => { for (const k of list) s.delete(k); }); },
  async list(options = {}) { const prefix = options.prefix || '', names = await tx('objects', 'readonly', s => s.getAllKeys()); return { objects: names.filter(k => String(k).startsWith(prefix)).map(key => ({ key })), truncated: false }; },
};
// The game modules take the player from request headers and environment bindings.
// Offline there is exactly one local player per mode.
const localMail = 'sandbox@portable.local';
const PLAYER = 'x-lucid-player-';
// Sports Empire links the owner careers of the other manager games. They live in this same browser storage, so their
// saves are read here directly, read-only: each game's stored database snapshot is opened in memory (never written back)
// and its save objects are only read. The result is the unified-save data the home page exports for those games.
const CAREER_GAMES = ['touchline-manager', 'dugout-manager', 'gridiron-manager', 'pit-manager', 'e-champion-manager'];
function peerDatabase(name) {
  return new Promise(resolve => {
    let r; try { r = indexedDB.open(name); } catch { return resolve(null); }
    r.onupgradeneeded = () => { r.transaction.abort(); };   // that game has no saves here: do not create its database
    r.onsuccess = () => { const peer = r.result; if (!peer.objectStoreNames.contains('kv') || !peer.objectStoreNames.contains('objects')) { peer.close(); resolve(null); } else resolve(peer); };
    r.onerror = r.onblocked = () => resolve(null);
  });
}
async function localCareers() {
  const { transfer } = await import(SITE + 'saves.mjs'), games = {};
  for (const game of CAREER_GAMES) for (const peerMode of ['player', 'sandbox']) {
    const peer = await peerDatabase('lgp-game-' + game + '-' + peerMode); if (!peer) continue;
    let mem;
    try {
      const get = (store, key) => new Promise((res, rej) => { const q = peer.transaction(store, 'readonly').objectStore(store).get(key); q.onsuccess = () => res(q.result); q.onerror = () => rej(q.error); });
      const image = await get('kv', 'sqlite'); if (!image) continue;
      mem = new SQL.Database(new Uint8Array(image));
      const select = (sql, args = []) => { if (!/^\s*select\b/i.test(sql)) throw Error('Read-only'); const st = mem.prepare(sql); try { if (args.length) st.bind(args.map(bind)); const results = []; while (st.step()) results.push(st.getAsObject()); return { success: true, results, meta: { changes: 0 } }; } finally { st.free(); } };
      class Peer { constructor(sql, args = []) { this.sql = sql; this.args = args; } bind(...a) { return new Peer(this.sql, a); } async all() { return select(this.sql, this.args); } async first(c) { const row = select(this.sql, this.args).results[0]; return c ? row?.[c] ?? null : row ?? null; } }
      const peerD1 = { prepare: q => new Peer(q) };
      const peerBucket = { async get(key) { const rec = await get('objects', key); if (!rec) return null; return { arrayBuffer: async () => rec.bytes, text: () => new Response(rec.bytes).text(), json: () => new Response(rec.bytes).json() }; } };
      const { saves } = await transfer({ action: 'export' }, { boot: { slug: game, mode: peerMode, title: game }, d1: peerD1, bucket: peerBucket });
      if (saves.length) (games[game] ||= { saves: [] }).saves.push(...saves);
    } catch (e) { console.warn('lgp: careers of ' + game + ' not read: ' + (e?.message || e)); }
    finally { try { mem?.close(); } catch {} peer.close(); }
  }
  return games;
}
const context = { headers: new Headers(), mode, env: { ...(slug === 'sports-empire' ? { LOCAL_CAREERS: localCareers } : {}), DB: d1, BUCKET: bucket, DEVELOPER_BOOTSTRAP_EMAIL: localMail, AZURE_DEVELOPER_EMAIL: localMail, CHRONICA_DEVELOPER_EMAIL: localMail, DEVELOPER_EMAILS: localMail } };
globalThis.__portableContext = { getStore: () => context, run: (_s, fn) => fn() };
const api = await import(BASE + '/../routes.mjs');
let queue = Promise.resolve(), flush = async () => {};
globalThis.lucidDesktop = { onBeforeClose: fn => { flush = fn; } };
globalThis.lgpDrain = async () => { await flush(); await queue; clearTimeout(timer); await persist(); await saving; if (failed) throw Error(say('stFailed')); };
const prefsKey = 'lgp.prefs.' + slug + '.' + mode;
async function dispatch(req) {
  const url = new URL(req.url), h = new Headers(req.headers);
  // the local player, in the x-lucid-player-* headers the game modules read (anything a page sent under that prefix is replaced)
  for (const key of [...h.keys()]) if (key.startsWith(PLAYER)) h.delete(key);
  const who = { 'id': 'portable-' + mode, 'email': mode === 'sandbox' ? localMail : 'player@portable.local', 'full-name': encodeURIComponent('Local player'), 'full-name-encoding': 'percent-encoded-utf-8' };
  for (const [k, v] of Object.entries(who)) h.set(PLAYER + k, v);
  context.headers = h;
  if (url.pathname.startsWith('/api/portable') || url.pathname === '/api/bridge' || url.pathname === '/api/empire' && slug !== 'sports-empire' || url.pathname.startsWith('/api/pvp')) return json({ error: 'Online feature' }, 409);
  if (url.pathname === '/api/config') return json({ googleClientId: '' });
  if (['azure-voyage', 'chronica-divina'].includes(slug)) url.searchParams.set('mode', mode);
  if (slug === 'sports-empire') url.searchParams.set('mode', mode === 'sandbox' ? 'sandbox' : 'normal');
  let body;
  if (!['GET', 'HEAD'].includes(req.method)) {
    body = await req.arrayBuffer();
    if (h.get('x-touchline-encoding') === 'gzip') { body = await new Response(new Blob([body]).stream().pipeThrough(new DecompressionStream('gzip'))).arrayBuffer(); h.delete('x-touchline-encoding'); }
    if (body.byteLength && h.get('content-type')?.includes('application/json')) {
      const value = JSON.parse(new TextDecoder().decode(body)), career = slug === 'e-champion-manager' && url.pathname === '/api/careers' ? value.state : value.format === 'touchline-columns-1' ? value.game : value;
      const flag = career?.career?.sandbox ?? career?.sandbox;
      if ((url.pathname.startsWith('/api/saves') || url.pathname === '/api/careers') && typeof flag === 'boolean' && flag !== (mode === 'sandbox')) return json({ error: 'Save mode mismatch' }, 409);
      if (slug === 'sports-empire') value.mode = mode === 'sandbox' ? 'sandbox' : 'normal';
      if (slug === 'pit-manager' && url.pathname === '/api/saves' && req.method === 'POST') value.sandbox = mode === 'sandbox';
      if (slug === 'bluewater-command' && value.action === 'sandbox') value.enabled = mode === 'sandbox';
      body = JSON.stringify(value); h.delete('content-length');
    }
  }
  if (api.bootstrap) await api.bootstrap(mode);
  // A page cannot put Origin on a Request it builds, but the game routes reject writes without a same-origin
  // Origin (their CSRF guard). Every call reaching this point came from this page, so supply it here.
  h.set('origin', location.origin);
  const out = new Request(url, { method: req.method, headers: h, body });
  Object.defineProperty(out, 'headers', { value: h });
  return api.dispatch(out);
}
// Requests the game makes with a root address (/images/x, /locales/y) belong to this game's own folder.
const shared = p => p.startsWith(SITE) || p.startsWith('/play/');
globalThis.fetch = (input, init) => {
  const req = new Request(input instanceof Request ? input : new URL(input, location.href), init), u = new URL(req.url);
  if (u.origin !== location.origin) return Promise.reject(new Error('Offline game boundary'));
  if (u.pathname.endsWith('/__portable/preferences')) { return req.text().then(text => { try { if (req.method === 'POST') realStorage.setItem(prefsKey, text); } catch {} return json({ ok: true }); }); }
  if (u.pathname.startsWith('/api/') || slug === 'azure-voyage' && u.pathname.startsWith('/data/')) { const job = queue.then(() => dispatch(req)); queue = job.catch(() => {}); return job; }
  if (shared(u.pathname)) return realFetch(req);
  u.pathname = BASE + u.pathname; return realFetch(new Request(u, req));
};
navigator.sendBeacon = (u, data) => { try { if (String(u).includes('/__portable/preferences')) new Response(data).text().then(text => realStorage.setItem(prefsKey, text)); } catch {} return true; };
addEventListener('visibilitychange', () => { if (document.visibilityState === 'hidden') { clearTimeout(timer); persist(); } });
addEventListener('pagehide', () => { clearTimeout(timer); persist(); });
addEventListener('beforeunload', e => { if (dirty) { clearTimeout(timer); persist(); e.preventDefault(); e.returnValue = ''; } });
try { navigator.storage?.persist?.(); } catch {}
globalThis.__lgpWeb = { ready: true, db, drain: globalThis.lgpDrain };
if (boot.transfer) {
  const { transfer } = await import(SITE + 'saves.mjs');
  const job = await new Promise(res => { addEventListener('message', e => { if (e.origin === location.origin && e.source === parent && e.data?.lgpJob) res(e.data.lgpJob); }); parent.postMessage({ lgpTransfer: 'ready' }, location.origin); });
  let out;
  const near = name => new URL(BASE + '/../' + name, location.href).href, progress = p => parent.postMessage({ lgpTransfer: 'progress', ...p }, location.origin);
  try { out = { result: await transfer(job, { boot, api, d1, bucket, hook: near('migrate-private.mjs'), routes: near('routes.mjs'), progress }) }; if (job.action === 'import' || job.apply) await globalThis.lgpDrain(); } catch (e) { out = { error: String(e?.message || e) }; }
  reply(out);
} else {
  // the play page asks for this to mirror the saves into the visitor's save folder
  globalThis.lgpExport = async () => { const { transfer } = await import(SITE + 'saves.mjs'), near = name => new URL(BASE + '/../' + name, location.href).href; return transfer({ action: 'export' }, { boot, api, d1, bucket, hook: near('migrate-private.mjs'), routes: near('routes.mjs') }); };
  notify('stSaved'); if (boot.locales?.length) await script(SITE + 'translate.js'); await import(BASE + '/_portable/game.js'); }
} catch (e) { console.error(e); if (boot?.transfer) reply({ error: String(e?.userMessage || e?.message || e) }); else fail(e); }
