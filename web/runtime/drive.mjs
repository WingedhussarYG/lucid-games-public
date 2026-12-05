// Lucid Games Public: an optional copy of the saves in the visitor's own Google Drive (only when site.config.json names a
// googleClientId). Google Identity Services token model, scope drive.file: the site sees only the files it created.
// The access token lives in this page's memory only (about an hour); it is never stored and never sent anywhere but Google.
// Drive holds the same files as the save folder (save-folder.mjs): a "Lucid Games Public" folder with one unified save
// file per game, <game>.lpsave.json (sandbox: <game>.sandbox.lpsave.json). Each file carries appProperties
// { lgp: 'save', game, mode, sig, savedAt }: sig identifies the saves it holds, so a listing shows what changed.
import { FORMAT, fileName } from '/_site/save-folder.mjs';
export { fileName };
import { sha256hex } from '/_site/saves.mjs';
export const SCOPE = 'https://www.googleapis.com/auth/drive.file';
const API = 'https://www.googleapis.com/drive/v3/', UPLOAD = 'https://www.googleapis.com/upload/drive/v3/', GIS = 'https://accounts.google.com/gsi/client';
const FOLDER = 'Lucid Games Public', FOLDER_TYPE = 'application/vnd.google-apps.folder', KEY = 'lgp.drive';
const fail = (code, status = 0) => Object.assign(Error('drive: ' + code + (status ? ' ' + status : '')), { code, status });
// What this browser remembers (never the token): { folder: <Drive folder id>, synced: { <file name>: <sig both sides had> }, at: <last sync> }
export function memory() { try { const m = JSON.parse(localStorage.getItem(KEY) || 'null'); return m && typeof m === 'object' && typeof m.folder === 'string' ? m : null; } catch { return null; } }
function remember(m) { try { m ? localStorage.setItem(KEY, JSON.stringify(m)) : localStorage.removeItem(KEY); } catch {} }
export const linked = () => !!memory();
function note(name, sig) { const m = memory(); if (!m) return; (m.synced ||= {})[name] = sig; if (m.force) delete m.force[name]; m.at = new Date().toISOString(); remember(m); }
// Files the visitor replaced on purpose (a save file or the save folder imported into this browser): the next upload of
// each overwrites Drive as a normal upload, never as a conflict, even when Drive changed meanwhile. Kept until uploaded.
export function intend(names) { const m = memory(); if (!m || !names.length) return; m.force ||= {}; for (const n of names) m.force[n] = true; remember(m); }
export const intended = name => !!memory()?.force?.[name];
export const touched = () => { const m = memory(); if (m) { m.at = new Date().toISOString(); remember(m); } };
// the token, in memory only
let token = '', expires = 0, timer = 0, script = null;
export const live = () => !!token && Date.now() < expires;
const drop = () => { token = ''; expires = 0; clearTimeout(timer); dispatchEvent(new Event('lgp:drive')); };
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
        token = r.access_token; expires = Date.now() + life - Math.min(60000, life / 2);
        clearTimeout(timer); timer = setTimeout(drop, expires - Date.now()); dispatchEvent(new Event('lgp:drive'));
        resolve();
      },
      // popup_failed_to_open: blocked by the browser; popup_closed: closed before finishing; anything else: usually blocked
      // third-party cookies or sign-in for this site
      error_callback: e => reject(fail(e?.type === 'popup_failed_to_open' ? 'popup' : e?.type === 'popup_closed' ? 'closed' : 'blocked')) });
    client.requestAccessToken(again ? { prompt: '' } : {});
  });
}
// Disconnect: Google revokes the token (when this page holds one) and this browser forgets the folder. Drive keeps the files.
// Returns false when there was no token to revoke (the visitor can still remove access in their Google Account).
export async function disconnect() {
  const t = live() ? token : ''; drop(); remember(null);
  if (!t || !window.google?.accounts?.oauth2) return false;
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
    const r = await json(API + 'files?spaces=drive&pageSize=1000&fields=nextPageToken,files(id,name,appProperties)&q=' + encodeURIComponent(q) + (page ? '&pageToken=' + encodeURIComponent(page) : ''));
    out.push(...(r.files || [])); page = r.nextPageToken || '';
  } while (page);
  return out;
}
// The app's folder: the one this browser remembers, else the one marked with appProperties, else a new one.
export async function folder() {
  const m = memory();
  if (m?.folder) {
    try { const f = await json(API + 'files/' + encodeURIComponent(m.folder) + '?fields=id,trashed'); if (!f.trashed) return f.id; }
    catch (e) { if (e.status !== 404) throw e; }
  }
  const found = (await list(`mimeType='${FOLDER_TYPE}' and appProperties has { key='lgp' and value='public-saves' } and trashed=false`))[0];
  const id = found ? found.id : (await json(API + 'files?fields=id', { method: 'POST', headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ name: FOLDER, mimeType: FOLDER_TYPE, appProperties: { lgp: 'public-saves' } }) })).id;
  remember({ folder: id, synced: m?.folder === id ? m.synced || {} : {}, at: m?.at || '' });
  return id;
}
// the save files in the folder: [{ id, name, appProperties }]
export const files = dir => list(`'${dir}' in parents and trashed=false and appProperties has { key='lgp' and value='save' }`);
export async function read(file) {
  const data = await json(API + 'files/' + encodeURIComponent(file.id) + '?alt=media');
  if (data?.format !== FORMAT || data.edition !== 'public' || !data.games || typeof data.games !== 'object') throw fail('invalid');
  return data;
}
// What a game's saves are, for telling whether two copies differ: each slot and when it was saved, or the files' contents.
export async function sig(entry) {
  const key = entry.files ? Object.entries(entry.files).sort(([a], [b]) => a < b ? -1 : a > b ? 1 : 0)
    : entry.saves.map(s => [String(s.payload.slot ?? s.payload.id ?? ''), s.payload.savedAt]).sort(([a], [b]) => a < b ? -1 : a > b ? 1 : 0);
  return (await sha256hex(JSON.stringify(key))).slice(0, 40);
}
const latest = entry => entry.saves?.map(s => s.payload.savedAt).filter(Boolean).sort().pop() || new Date().toISOString();
export const synced = name => memory()?.synced?.[name];
export const agree = (file, sig) => note(file.name, sig);
const stamp = () => new Date().toISOString().replace(/[-:]/g, '').replace(/\.\d+Z$/, 'Z');
// keeps a Drive file as <name>.conflict-<time>.lpsave.json before it is replaced; returns the new name
async function keep(dir, file) {
  const name = file.name.replace(/\.lpsave\.json$/, '') + '.conflict-' + stamp() + '.lpsave.json';
  await call(API + 'files/' + encodeURIComponent(file.id) + '/copy?fields=id', { method: 'POST', headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ name, parents: [dir], appProperties: { lgp: 'conflict' } }) });
  return name;
}
// Writes one game's saves (one mode). A Drive file that changed since this browser last agreed with it is kept as a
// conflict copy first, so nothing on Drive is ever overwritten unseen. file: the listing row when the caller has one
// (null: none on Drive), undefined: look it up. Returns { conflict: <kept file name> | '' , same: true when nothing changed }.
export async function push(dir, id, mode, entry, file) {
  const name = fileName(id, mode), s = await sig(entry);
  if (file === undefined) file = (await list(`'${dir}' in parents and name='${name}' and trashed=false and appProperties has { key='lgp' and value='save' }`))[0] || null;
  if (file?.appProperties?.sig === s) { note(name, s); return { conflict: '', same: true }; }
  const conflict = file && file.appProperties?.sig !== synced(name) && !intended(name) ? await keep(dir, file) : '';
  const meta = { appProperties: { lgp: 'save', game: id, mode, sig: s, savedAt: latest(entry) } };
  if (!file) Object.assign(meta, { name, parents: [dir], mimeType: 'application/json' });
  const body = JSON.stringify({ format: FORMAT, version: 1, edition: 'public', savedAt: new Date().toISOString(), games: { [id]: entry } });
  const b = 'lgp-' + crypto.randomUUID();
  await call(UPLOAD + 'files' + (file ? '/' + encodeURIComponent(file.id) : '') + '?uploadType=multipart&fields=id', { method: file ? 'PATCH' : 'POST',
    headers: { 'Content-Type': 'multipart/related; boundary=' + b },
    body: `--${b}\r\nContent-Type: application/json; charset=UTF-8\r\n\r\n${JSON.stringify(meta)}\r\n--${b}\r\nContent-Type: application/json\r\n\r\n${body}\r\n--${b}--` });
  note(name, s); return { conflict, same: false };
}
// the message for a failure, in the visitor's language
export function message(e) {
  const key = { popup: 'driveErrPopup', closed: 'driveErrClosed', denied: 'driveErrDenied', blocked: 'driveErrBlocked', script: 'driveErrScript',
    expired: 'driveErrExpired', network: 'driveErrNetwork', invalid: 'driveErrInvalid', quota: 'driveErrQuota' }[e?.code];
  return key ? window.lgpI18n.t(key) : window.lgpI18n.t('driveErrHttp').replace('{status}', e?.status || e?.message || '?');
}
