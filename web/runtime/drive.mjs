// Lucid Games Public: an optional copy of the saves in the visitor's own Google Drive (only when site.config.json names a
// googleClientId). Google Identity Services token model, scope drive.file: the site sees only the files it created.
// The access token is kept for its lifetime (about an hour) in this tab's sessionStorage, so the home page and the game
// pages share one sign-in; it is removed on disconnect and when it runs out, and never sent anywhere but Google.
// Drive holds the same files as the save folder (save-folder.mjs): a "Lucid Games Public" folder with one unified save
// file per game and mode, <game>.lpsave.json (sandbox: <game>.sandbox.lpsave.json). Each file carries appProperties
// { lgp: 'save', game, mode, sig, savedAt }: sig identifies the saves it holds, so a listing shows what changed.
// Backups live in a subfolder "백업" (appProperties lgp='backups'): at most one per game and mode, none older than 7 days.
// A Drive file is never replaced when it holds a slot newer than this browser's unless the visitor confirmed it, and the
// replaced content is kept as a backup first whenever it held progress this browser had not seen.
import { FORMAT, fileName } from '/_site/save-folder.mjs';
export { fileName };
import { sha256hex } from '/_site/saves.mjs';
export const SCOPE = 'https://www.googleapis.com/auth/drive.file';
const API = 'https://www.googleapis.com/drive/v3/', UPLOAD = 'https://www.googleapis.com/upload/drive/v3/', GIS = 'https://accounts.google.com/gsi/client';
const FOLDER = 'Lucid Games Public', BACKUPS = '백업', FOLDER_TYPE = 'application/vnd.google-apps.folder', KEY = 'lgp.drive', TOKEN = 'lgp.drive.token';
export const BACKUP_DAYS = 7;
const fail = (code, status = 0) => Object.assign(Error('drive: ' + code + (status ? ' ' + status : '')), { code, status });
// What this browser remembers (never the token): { folder: <Drive folder id>, synced: { <file name>: <sig both sides had> }, at: <last sync> }
export function memory() { try { const m = JSON.parse(localStorage.getItem(KEY) || 'null'); return m && typeof m === 'object' && typeof m.folder === 'string' ? m : null; } catch { return null; } }
function remember(m) { try { m ? localStorage.setItem(KEY, JSON.stringify(m)) : localStorage.removeItem(KEY); } catch {} }
export const linked = () => !!memory();
function note(name, sig) { const m = memory(); if (!m) return; (m.synced ||= {})[name] = sig; delete m.force; m.at = new Date().toISOString(); remember(m); }
export const touched = () => { const m = memory(); if (m) { m.at = new Date().toISOString(); remember(m); } };
// the token: in this tab's sessionStorage until it runs out (a minute early, so no request goes out with a dying token)
let token = '', expires = 0, timer = 0, script = null;
export const live = () => !!token && Date.now() < expires;
const drop = () => { token = ''; expires = 0; clearTimeout(timer); try { sessionStorage.removeItem(TOKEN); } catch {} dispatchEvent(new Event('lgp:drive')); };
function hold(t, until) {
  token = t; expires = until; clearTimeout(timer); timer = setTimeout(drop, Math.max(0, expires - Date.now()));
  try { sessionStorage.setItem(TOKEN, JSON.stringify({ token, expires })); } catch {}
}
(() => {
  let t = null; try { t = JSON.parse(sessionStorage.getItem(TOKEN) || 'null'); } catch {}
  if (t && typeof t.token === 'string' && t.token && Number(t.expires) > Date.now() && linked()) { token = t.token; expires = Number(t.expires); timer = setTimeout(drop, expires - Date.now()); }
  else try { sessionStorage.removeItem(TOKEN); } catch {}
})();
// Google's script is loaded only once the visitor connects (or connected before): nothing goes to Google before that.
export function load() {
  return script ||= new Promise((resolve, reject) => {
    if (window.google?.accounts?.oauth2) return resolve();
    const s = document.createElement('script'); s.src = GIS; s.async = true;
    s.onload = () => window.google?.accounts?.oauth2 ? resolve() : (script = null, reject(fail('script')));
    s.onerror = () => { script = null; s.remove(); reject(fail('script')); };
    document.head.append(s);
  });
}
// Asks Google for a token. Call it straight from a click: Google opens a window, which browsers allow only then.
// again: the visitor agreed before, so Google may answer without asking again.
export async function connect(clientId, again) {
  await load();
  const o = window.google.accounts.oauth2;
  return new Promise((resolve, reject) => {
    const client = o.initTokenClient({ client_id: clientId, scope: SCOPE,
      callback: r => {
        if (r?.error || !r?.access_token) return reject(fail(r?.error === 'access_denied' ? 'denied' : 'blocked'));
        if (!o.hasGrantedAllScopes(r, SCOPE)) return reject(fail('denied'));
        const life = (Number(r.expires_in) || 3600) * 1000;
        hold(r.access_token, Date.now() + life - Math.min(60000, life / 2)); dispatchEvent(new Event('lgp:drive'));
        resolve();
      },
      // popup_failed_to_open: blocked by the browser; popup_closed: closed before finishing; anything else: usually blocked
      // third-party cookies or sign-in for this site
      error_callback: e => reject(fail(e?.type === 'popup_failed_to_open' ? 'popup' : e?.type === 'popup_closed' ? 'closed' : 'blocked')) });
    client.requestAccessToken(again ? { prompt: '' } : {});
  });
}
// Disconnect: Google revokes the token (when this tab holds one) and this browser forgets the folder. Drive keeps the files.
// Returns false when there was no token to revoke (the visitor can still remove access in their Google Account).
export async function disconnect() {
  const t = live() ? token : ''; drop(); remember(null);
  if (!t) return false;
  try { await load(); } catch { return false; }
  await new Promise(done => { setTimeout(done, 5000); try { window.google.accounts.oauth2.revoke(t, () => done()); } catch { done(); } });
  return true;
}
async function call(url, init = {}) {
  if (!live()) throw fail('expired');
  let r; try { r = await fetch(url, { ...init, headers: { ...init.headers, Authorization: 'Bearer ' + token } }); } catch { throw fail('network'); }
  if (r.status === 401) { drop(); throw fail('expired'); }
  if (!r.ok) {
    // a full Drive answers 403 storageQuotaExceeded
    let reason = ''; try { const e = (await r.json())?.error; reason = e?.errors?.[0]?.reason || e?.status || ''; } catch {}
    throw fail(/storageQuotaExceeded/i.test(reason) ? 'quota' : 'http', r.status);
  }
  return r;
}
const json = async (url, init) => (await call(url, init)).json();
async function list(q) {
  const out = []; let page = '';
  do {
    const r = await json(API + 'files?spaces=drive&pageSize=1000&fields=nextPageToken,files(id,name,appProperties,size,createdTime)&q=' + encodeURIComponent(q) + (page ? '&pageToken=' + encodeURIComponent(page) : ''));
    out.push(...(r.files || [])); page = r.nextPageToken || '';
  } while (page);
  return out;
}
const mkdir = async (name, appProperties, parent) => (await json(API + 'files?fields=id', { method: 'POST', headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({ name, mimeType: FOLDER_TYPE, appProperties, ...(parent ? { parents: [parent] } : {}) }) })).id;
// The app's folder: the one this browser remembers, else the one marked with appProperties, else a new one.
export async function folder() {
  const m = memory();
  if (m?.folder) {
    try { const f = await json(API + 'files/' + encodeURIComponent(m.folder) + '?fields=id,trashed'); if (!f.trashed) return f.id; }
    catch (e) { if (e.status !== 404) throw e; }
  }
  const found = (await list(`mimeType='${FOLDER_TYPE}' and appProperties has { key='lgp' and value='public-saves' } and trashed=false`))[0];
  const id = found ? found.id : await mkdir(FOLDER, { lgp: 'public-saves' });
  remember({ folder: id, synced: m?.folder === id ? m.synced || {} : {}, at: m?.at || '' });
  return id;
}
// The backup subfolder "백업" inside the app's folder, found by its appProperties (a rename does not lose it);
// made only when a backup is first needed (create).
async function backupFolder(dir, create) {
  const found = (await list(`'${dir}' in parents and mimeType='${FOLDER_TYPE}' and appProperties has { key='lgp' and value='backups' } and trashed=false`))[0];
  return found ? found.id : create ? mkdir(BACKUPS, { lgp: 'backups' }, dir) : '';
}
// the save files in the folder: [{ id, name, appProperties, size }]
export const files = dir => list(`'${dir}' in parents and trashed=false and appProperties has { key='lgp' and value='save' }`);
export async function read(file) {
  const data = await json(API + 'files/' + encodeURIComponent(file.id) + '?alt=media');
  if (data?.format !== FORMAT || data.edition !== 'public' || !data.games || typeof data.games !== 'object') throw fail('invalid');
  return data;
}
// one game and mode out of a unified save file (null when it holds none)
export function entryOf(data, id, mode) {
  const e = data?.games?.[id]; if (!e || typeof e !== 'object') return null;
  if (e.files && typeof e.files === 'object') return Object.keys(e.files).length ? e : null;
  const saves = Array.isArray(e.saves) ? e.saves.filter(s => (s?.payload?.mode || 'player') === mode) : [];
  return saves.length ? { saves } : null;
}
const slotKey = s => String(s.payload.slot ?? s.payload.id ?? '');
const iso = v => typeof v === 'string' && /^\d{4}-\d\d-\d\dT[\d:.]+Z$/.test(v) ? v : '';
// What a game's saves are, for telling whether two copies differ: each slot and when it was saved, or the files' contents.
export async function sig(entry) {
  const key = entry.files ? Object.entries(entry.files).sort(([a], [b]) => a < b ? -1 : a > b ? 1 : 0)
    : entry.saves.map(s => [slotKey(s), s.payload.savedAt]).sort(([a], [b]) => a < b ? -1 : a > b ? 1 : 0);
  return (await sha256hex(JSON.stringify(key))).slice(0, 40);
}
// The slots of an entry: a portable game's save slots (by slot number, compared by savedAt), or a strategy game's save
// files (by name, compared by content; when each was written comes from entry.times, see rts-storage.js).
export function slots(entry) {
  const m = new Map(); if (!entry) return m;
  if (entry.files) for (const [n, b] of Object.entries(entry.files)) m.set(n, { at: iso(entry.times?.[n]), same: b, value: b });
  else for (const s of entry.saves || []) m.set(slotKey(s), { at: iso(s.payload.savedAt), same: s.payload.savedAt || '', value: s });
  return m;
}
// the newest slot time of an entry ('' when none is known)
export const newest = entry => [...slots(entry).values()].map(s => s.at).filter(Boolean).sort().pop() || '';
// Per slot: which side saved it more recently. local/remote: newer there (or only there); tied: different content with
// the same (or an unknown) time, so it is not known which is newer.
export function compare(local, remote) {
  const L = slots(local), R = slots(remote), out = { local: [], remote: [], tied: [] };
  for (const k of new Set([...L.keys(), ...R.keys()])) {
    const l = L.get(k), r = R.get(k);
    if (l && r && l.same === r.same) continue;
    if (!r || (l && l.at > r.at)) out.local.push(k); else if (!l || r.at > l.at) out.remote.push(k); else out.tied.push(k);
  }
  return out;
}
function build(like, rows) {
  if (like.files) { const files = {}, times = {}; for (const [k, s] of rows) { files[k] = s.value; if (s.at) times[k] = s.at; } return { files, times }; }
  return { saves: rows.map(([, s]) => s.value) };
}
// The outcome for one game file (p: from look). take: 'merge' (each slot from the side that saved it later; a tied slot
// stays as on this device) or 'local' (this device's saves as they are, after the visitor confirmed the overwrite).
// Returns the result, whether this browser (toLocal) or Drive (toDrive) has to change, and the backup to keep first:
// every slot version the result replaces, plus the rest, or null when none is needed. A backup is kept when a replaced
// version was newer, or came from a side that changed since both sides last agreed.
export function outcome(p, take = 'merge') {
  const L = slots(p.local), R = slots(p.remote), keys = [...new Set([...L.keys(), ...R.keys()])].sort();
  const fromRemote = new Set(take === 'merge' ? p.diff.remote : []);
  const chosen = keys.map(k => [k, fromRemote.has(k) ? R.get(k) : take === 'local' ? L.get(k) : L.get(k) || R.get(k)]).filter(([, s]) => s);
  const won = new Map(chosen), lost = (s, k) => s && won.get(k)?.same !== s.same;
  let lostLocal = false, lostRemote = false, lostNewer = false;
  const backup = keys.map(k => {
    const l = L.get(k), r = R.get(k);
    if (lost(l, k)) lostLocal = true;
    if (lost(r, k)) { lostRemote = true; if (p.diff.remote.includes(k) || p.diff.tied.includes(k)) lostNewer = true; }
    return [k, lost(l, k) ? l : lost(r, k) ? r : won.get(k)];
  }).filter(([, s]) => s);
  const toLocal = keys.some(k => won.get(k) && L.get(k)?.same !== won.get(k).same);
  const toDrive = chosen.length > 0 && (!p.file || keys.some(k => R.get(k)?.same !== won.get(k)?.same));
  const need = lostNewer || (lostRemote && p.remoteSig !== p.base) || (lostLocal && p.localSig !== p.base);
  const like = p.local || p.remote;
  return { result: chosen.length ? build(like, chosen) : null, incoming: build(like, chosen.filter(([k, s]) => L.get(k)?.same !== s.same)),
    toLocal, toDrive, backup: need ? build(like, backup) : null };
}
export const synced = name => memory()?.synced?.[name];
// What was last seen of each game file, for the status on the home page: { <file name>: { id, mode, drive, local, side } }
// (drive, local: the newest slot time on each side; side: 'drive' or 'local' when that side is newer, else 'same').
export function record(id, mode, local, remote) {
  const m = memory(); if (!m) return; const d = compare(local, remote);
  (m.rows ||= {})[fileName(id, mode)] = { id, mode, drive: remote ? newest(remote) || '?' : '', local: local ? newest(local) || '?' : '',
    side: d.remote.length || d.tied.length ? 'drive' : d.local.length ? 'local' : 'same' };
  remember(m);
}
export function recordUsage(o) { const m = memory(); if (!m) return; m.usage = { bytes: o.bytes, backups: o.backups.map(({ game, mode, at }) => ({ game, mode, at })) }; remember(m); }
// Looks at one game file: local is this browser's entry (null: none), file its Drive listing row (null: none on Drive).
// newer: Drive holds a slot newer than (or possibly newer than) this browser's; same: nothing to do.
export async function look(id, mode, local, file) {
  const name = fileName(id, mode), base = synced(name), localSig = local ? await sig(local) : '', remoteSig = file?.appProperties?.sig || '';
  const p = { id, mode, name, local, file, base, localSig, remoteSig, remote: null, diff: { local: [], remote: [], tied: [] }, same: false, newer: false };
  if (file && localSig === remoteSig) return Object.assign(p, { same: true, remote: local });
  if (file) p.remote = entryOf(await read(file), id, mode);
  p.diff = compare(local, p.remote); p.newer = p.diff.remote.length + p.diff.tied.length > 0;
  p.same = !!file && !p.diff.local.length && !p.newer;
  return p;
}
const stamp = (d = new Date()) => d.toISOString().replace(/[-:]/g, '').replace(/\.\d+Z$/, 'Z');
const body = (id, entry) => JSON.stringify({ format: FORMAT, version: 1, edition: 'public', savedAt: new Date().toISOString(), games: { [id]: entry } });
async function upload(file, meta, content) {
  const b = 'lgp-' + crypto.randomUUID();
  return json(UPLOAD + 'files' + (file ? '/' + encodeURIComponent(file.id) : '') + '?uploadType=multipart&fields=id', { method: file ? 'PATCH' : 'POST',
    headers: { 'Content-Type': 'multipart/related; boundary=' + b },
    body: `--${b}\r\nContent-Type: application/json; charset=UTF-8\r\n\r\n${JSON.stringify(meta)}\r\n--${b}\r\nContent-Type: application/json\r\n\r\n${content}\r\n--${b}--` });
}
const remove = id => call(API + 'files/' + encodeURIComponent(id), { method: 'DELETE' });
// when a backup was made: its appProperties, else the time in its name (old conflict copies), else when Drive made it
const madeAt = f => iso(f.appProperties?.at) || (/\.(?:conflict|backup)-(\d{4})(\d\d)(\d\d)T(\d\d)(\d\d)(\d\d)Z\./.exec(f.name) || []).slice(1).reduce((s, v, i) => s + v + ['-', '-', 'T', ':', ':', 'Z'][i], '') || f.createdTime || '';
const backupOf = f => { const m = /^(.+?)(\.sandbox)?\.(?:conflict|backup)-/.exec(f.name) || []; return { game: f.appProperties?.game || m[1] || '', mode: f.appProperties?.mode || (m[2] ? 'sandbox' : 'player') }; };
const backupList = bdir => list(`'${bdir}' in parents and trashed=false and appProperties has { key='lgp' and value='backup' }`);
// Keeps an entry as the backup of one game and mode in the backup folder, and removes the previous one (and any older
// than BACKUP_DAYS). Returns the backup's name.
export async function keepBackup(dir, id, mode, entry) {
  const bdir = await backupFolder(dir, true), now = new Date();
  const name = fileName(id, mode).replace(/\.lpsave\.json$/, '') + '.backup-' + stamp(now) + '.lpsave.json';
  const made = await upload(null, { name, parents: [bdir], mimeType: 'application/json', appProperties: { lgp: 'backup', game: id, mode, at: now.toISOString() } }, body(id, entry));
  await prune(bdir, made.id);
  return name;
}
// Retention in the backup folder: only the newest backup of each game and mode (or the one just made), none older than BACKUP_DAYS.
async function prune(bdir, fresh = '') {
  const all = await backupList(bdir), best = new Map(), old = Date.now() - BACKUP_DAYS * 864e5, key = f => JSON.stringify(backupOf(f));
  for (const f of all) { const b = best.get(key(f)); if (!b || (b.id !== fresh && (f.id === fresh || madeAt(f) > madeAt(b)))) best.set(key(f), f); }
  for (const f of all) if (best.get(key(f)) !== f || (f.id !== fresh && !(Date.parse(madeAt(f)) >= old))) await remove(f.id);
}
// Moves the conflict copies made by earlier versions of the site (<game>.conflict-<time>.lpsave.json in the main folder)
// into the backup folder, then applies the retention there.
export async function tidy(dir) {
  const old = await list(`'${dir}' in parents and trashed=false and appProperties has { key='lgp' and value='conflict' }`);
  const bdir = await backupFolder(dir, old.length > 0); if (!bdir) return;
  for (const f of old) {
    const { game, mode } = backupOf(f);
    await call(API + 'files/' + encodeURIComponent(f.id) + '?fields=id&addParents=' + encodeURIComponent(bdir) + '&removeParents=' + encodeURIComponent(dir), { method: 'PATCH', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ appProperties: { lgp: 'backup', game, mode, at: madeAt(f) || new Date().toISOString() } }) });
  }
  await prune(bdir);
}
// What Drive holds: the save files' total size and the backups ([{ game, mode, at, name }])
export async function overview(dir) {
  const saves = await files(dir), bdir = await backupFolder(dir, false);
  const backups = bdir ? (await backupList(bdir)).map(f => ({ ...backupOf(f), at: madeAt(f), name: f.name })) : [];
  return { bytes: saves.reduce((n, f) => n + (Number(f.size) || 0), 0), backups, saves };
}
// Writes one game's saves (one mode) to Drive, replacing file (its listing row; null: a new file). keep: an entry to keep
// as the backup first. Returns { backup: <its name> | '' }.
export async function push(dir, id, mode, entry, file, keep = null) {
  const name = fileName(id, mode), s = await sig(entry);
  const backup = keep ? await keepBackup(dir, id, mode, keep) : '';
  if (file?.appProperties?.sig !== s) {
    const meta = { appProperties: { lgp: 'save', game: id, mode, sig: s, savedAt: newest(entry) || new Date().toISOString() } };
    if (!file) Object.assign(meta, { name, parents: [dir], mimeType: 'application/json' });
    await upload(file, meta, body(id, entry));
  }
  note(name, s); return { backup };
}
// records that this browser and Drive now hold the same saves
export const agree = (name, s) => note(name, s);
// the Drive listing row of one game file (null: none)
export const fileOf = async (dir, id, mode) => (await list(`'${dir}' in parents and name='${fileName(id, mode)}' and trashed=false and appProperties has { key='lgp' and value='save' }`))[0] || null;
// the message for a failure, in the visitor's language
export function message(e) {
  const key = { popup: 'driveErrPopup', closed: 'driveErrClosed', denied: 'driveErrDenied', blocked: 'driveErrBlocked', script: 'driveErrScript',
    expired: 'driveErrExpired', network: 'driveErrNetwork', invalid: 'driveErrInvalid', quota: 'driveErrQuota' }[e?.code];
  return key ? window.lgpI18n.t(key) : window.lgpI18n.t('driveErrHttp').replace('{status}', e?.status || e?.message || '?');
}
