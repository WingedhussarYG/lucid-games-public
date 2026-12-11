// Game page: one "home" bar above the game. The game itself runs in the frame below it.
const G = window.__LGP_GAME__, I = window.lgpI18n, frame = document.getElementById('lgp-game'), status = document.getElementById('lgp-status');
// with Google Drive on offer (site.config.json googleClientId) the notice does not say that there is no cloud saving
if (G.googleClientId) document.getElementById('lgp-save-note').dataset.t = 'webSaveNoticeDrive';
I.setTitles({ [G.slug]: G.titles }); I.apply();
const mode = G.kind === 'portable' && new URLSearchParams(location.search).get('mode') === 'sandbox' ? 'sandbox' : 'player';
document.getElementById('lgp-mode').hidden = mode !== 'sandbox';
// Where saves live, shown above the game until the visitor closes it (once per browser).
// A game that needs a keyboard and a mouse (catalog.json "requires") says so in the same strip, also once per browser.
const notice = document.getElementById('lgp-notice'), NOTICE_KEY = 'lgp.saveNotice', NEED_KEY = 'lgp.kbmNotice', needs = G.requires === 'keyboard-mouse';
const seen = key => { try { return localStorage.getItem(key) === '1'; } catch { return false; } };
document.getElementById('lgp-save-note').hidden = seen(NOTICE_KEY); document.getElementById('lgp-need').hidden = !needs || seen(NEED_KEY);
notice.hidden = seen(NOTICE_KEY) && (!needs || seen(NEED_KEY));
document.getElementById('lgp-notice-close').addEventListener('click', () => { notice.hidden = true; try { localStorage.setItem(NOTICE_KEY, '1'); if (needs) localStorage.setItem(NEED_KEY, '1'); } catch {} });
const retitle = () => { document.title = I.title(G.slug) + ' · Lucid Games Public'; frame.title = I.title(G.slug); };
// On a phone or tablet such a game is not started and none of its files are requested: the page explains what is
// needed instead (runtime/device.js decides; the game's own pages send their visitors back here, see build.py).
if (window.lgpDevice.blocks(G)) {
  notice.hidden = true; frame.hidden = true; document.getElementById('lgp-blocked').hidden = false; document.body.dataset.blocked = G.requires;
  retitle(); document.addEventListener('lgp:language', retitle);
} else await start();
async function start() {
let state = '';
const report = key => { state = key; status.textContent = I.t(key); status.dataset.state = key; if (key === 'stSaved') { folderDirty(); driveSaved(); } };
// this game's saves as one unified save file entry (null when there are none), for the save folder and Google Drive;
// a strategy game's files carry when each was written (times), for telling which copy is newer
async function current() {
  if (G.kind === 'static') {
    const { toB64 } = await import('/_site/save-folder.mjs'), files = {}, times = {}, at = window.lgpRts.times(G.slug);
    for (const [n, bytes] of await window.lgpRts.files(G.slug)) { files[n] = await toB64(bytes); if (at[n]) times[n] = at[n]; }
    return Object.keys(files).length ? { files, times } : null;
  }
  const got = await frame.contentWindow.lgpExport?.(); return got?.saves?.length ? { saves: got.saves } : null;
}
// Optional save folder on the visitor's disk: after the game saves, its saves are also written there as a file,
// at most once per FOLDER_MS while playing, and on the way back to the home page.
const FOLDER_MS = 60 * 1000, folderButton = document.getElementById('lgp-folder');
let folder = null, folderLive = false, folderTimer = 0, folderBusy = Promise.resolve(), F = null;
const folderShow = key => { folderButton.hidden = !folder; folderButton.dataset.state = key; folderButton.textContent = I.t(key); folderButton.title = folder ? folder.name : ''; };
function folderDirty() { if (folderLive && !folderTimer) folderTimer = setTimeout(() => folderMirror(), FOLDER_MS); }
const folderMirror = () => folderBusy = folderBusy.then(async () => {
  clearTimeout(folderTimer); folderTimer = 0; if (!folderLive) return;
  try {
    const entry = await current();
    if (entry) await F.write(folder, G.slug, mode, entry);
    folderShow('folderBarOn');
  } catch (e) { console.warn(e); folderLive = (await F.permission(folder)) === 'granted'; folderShow(folderLive ? 'folderBarFail' : 'folderBarAsk'); }
});
folderButton.addEventListener('click', async () => { if (folderLive || !folder) return; folderLive = (await F.permission(folder, true)) === 'granted'; folderShow(folderLive ? 'folderBarOn' : 'folderBarAsk'); if (folderLive) folderMirror(); });
(async () => { try { F = await import('/_site/save-folder.mjs'); folder = await F.get(); if (!folder) return; folderLive = (await F.permission(folder)) === 'granted'; folderShow(folderLive ? 'folderBarOn' : 'folderBarAsk'); } catch (e) { console.warn(e); } })();
// Google Drive (site.config.json googleClientId, connected on the home page before). The Google sign-in lasts about an
// hour in this tab (runtime/drive.mjs keeps it in sessionStorage), so a game page opened after signing in uses it at once:
// - on opening, before the game loads its saves, this game's Drive file is checked; when Drive saved a slot later, a strip
//   asks "Load" (through the usual import checks) or "Keep this device's" (nothing changes);
// - while playing, the saves go up at most once every DRIVE_MS, and once more when the page is left or hidden;
// - a Drive file with a newer slot is never replaced unseen: uploads pause and the button asks first (with a backup kept);
// - the one button signs in again when the sign-in has run out, and otherwise matches this game with Drive at once.
// The saves always stay in this browser as well.
const DRIVE_MS = 2 * 60 * 1000, driveButton = document.getElementById('lgp-drive'), driveNote = document.getElementById('lgp-drive-note');
const ask = document.getElementById('lgp-ask'), LOADED = 'lgp.driveLoaded';
let DR = null, driveDir = '', driveTimer = 0, driveLast = 0, driveDirty = false, driveHeld = null, driveBusy = Promise.resolve(), driveAt = '';
const locale = () => I.lang() === 'zh' ? 'zh-Hans' : I.lang();
const driveShow = (key, text = '') => {
  driveButton.hidden = !DR; driveButton.dataset.state = key; driveButton.textContent = I.t(key).replace('{time}', driveAt);
  driveButton.title = key === 'driveBarAsk' ? '' : I.t('driveBarTip');
  driveNote.textContent = text; driveNote.hidden = !text; if (text) notice.hidden = false;
};
const failed = e => { console.warn(e); driveShow(e?.code === 'expired' || !DR.live() ? 'driveBarAsk' : 'driveBarFail', DR.message(e)); };
const chain = fn => driveBusy = driveBusy.then(fn).catch(failed);
const within = (promise, ms = 20000) => Promise.race([promise, new Promise((_, no) => setTimeout(() => no(Object.assign(Error('timeout'), { code: 'network' })), ms))]);
// this game's saves before the game runs: a strategy game's files, or a portable game's slots through the same transfer
// page the home page uses (its export and import run the usual checks)
function transfer(job) {
  return new Promise((resolve, reject) => {
    const box = document.createElement('iframe'); box.hidden = true; box.src = '/play/' + G.slug + '/transfer/?mode=' + mode;
    const timer = setTimeout(() => finish(Error('timeout')), 300000);
    function finish(error, value) { clearTimeout(timer); removeEventListener('message', on); box.remove(); error ? reject(error) : resolve(value); }
    function on(e) {
      if (e.source !== box.contentWindow || e.origin !== location.origin) return;
      if (e.data?.lgpTransfer === 'ready') box.contentWindow.postMessage({ lgpJob: job }, location.origin);
      if (e.data?.lgpTransfer === 'done') e.data.error ? finish(Error(e.data.error)) : finish(null, e.data.result);
    }
    addEventListener('message', on); document.body.append(box);
  });
}
async function stored() {
  if (G.kind === 'static') return current();
  const got = await transfer({ action: 'export' }); return got?.saves?.length ? { saves: got.saves } : null;
}
// writes slots from Drive into this browser, with the same checks as importing a save file on the home page
async function bring(entry) {
  if (G.kind !== 'static') return entry.saves?.length ? transfer({ action: 'import', saves: entry.saves }) : null;
  const list = Object.entries(entry.files || {});
  if (list.some(([n, b]) => typeof n !== 'string' || !n || n.length > 220 || /[\\/<>:"|?*\x00-\x1f]/.test(n) || n.startsWith('.') || typeof b !== 'string' || !/^[A-Za-z0-9+/]*={0,2}$/.test(b))) throw Object.assign(Error('invalid'), { code: 'invalid' });
  await window.lgpRts.store(G.slug, list.map(([n, b]) => [n, Uint8Array.from(atob(b), c => c.charCodeAt(0))]), entry.times);
}
function prompt(text) {
  return new Promise(resolve => {
    document.getElementById('lgp-ask-text').textContent = text; ask.hidden = false;
    const done = v => { ask.hidden = true; resolve(v); };
    document.getElementById('lgp-ask-load').onclick = () => done('load'); document.getElementById('lgp-ask-keep').onclick = () => done('keep');
  });
}
const hold = p => { driveHeld = p; driveShow('driveBarNewer', I.t('driveNewerNote')); };
const after = (r, at = true) => { if (at) { driveLast = Date.now(); driveAt = new Date().toLocaleTimeString(locale(), { hour: '2-digit', minute: '2-digit' }); } driveShow(driveAt ? 'driveBarSaved' : 'driveBarOn', r?.backup ? I.t('driveBackupBar') : ''); };
async function look(running) {
  driveDir ||= await DR.folder();
  const [local, file] = await Promise.all([running ? current() : stored(), DR.fileOf(driveDir, G.slug, mode)]);
  return local || file ? DR.look(G.slug, mode, local, file) : null;
}
// Drive saved some slot later: asks, and loads on "Load". running: the game runs already (it is stopped first, and the
// page reloads with the new saves).
async function choose(p, running) {
  const R = DR.slots(p.remote), at = p.diff.remote.map(k => R.get(k)?.at).filter(Boolean).sort().pop();
  const answer = await prompt(I.t('drivePromptNewer').replace('{time}', at ? new Date(at).toLocaleString(locale()) : '?'));
  if (answer !== 'load') return hold(p);
  const o = DR.outcome(p);
  // the slots of this browser that Drive's replace, kept first when they held progress Drive had not seen
  if (o.backup) await DR.keepBackup(driveDir, G.slug, mode, o.backup);
  if (running) { await drain(); frame.src = 'about:blank'; }
  await bring(o.incoming);
  if (o.toDrive) await DR.push(driveDir, G.slug, mode, o.result, p.file); else DR.agree(p.name, await DR.sig(o.result));
  DR.record(G.slug, mode, o.result, o.result); driveHeld = null;
  if (running) { try { sessionStorage.setItem(LOADED, o.backup ? '2' : '1'); } catch {} location.reload(); return new Promise(() => {}); }
  driveShow('driveBarOn', I.t('driveLoaded') + (o.backup ? ' ' + I.t('driveBackupBar') : ''));
}
// Matches this game with Drive: Drive newer -> ask; not known which is newer -> hold; this browser newer -> upload soon.
async function driveCheck(running) {
  const p = await within(look(running)); if (!p) return;
  DR.record(G.slug, mode, p.local, p.remote);
  if (p.same) return DR.agree(p.name, p.remoteSig);
  if (p.diff.remote.length) return choose(p, running);
  if (p.newer) return hold(p);
  driveDirty = true;
}
// One upload of this game's saves, unless they are unchanged. Drive changed since this browser last agreed with it:
// compared slot by slot first, and a Drive file with a newer slot is held back instead of replaced.
async function upload() {
  clearTimeout(driveTimer); driveTimer = 0;
  if (!DR?.live() || driveHeld || !driveDirty) return;
  // counted from the start, so saves made while this upload runs wait for the next turn (given back if nothing went up)
  const last = driveLast; driveDirty = false; driveLast = Date.now();
  try {
    const entry = await current(); if (!entry) { driveLast = last; return; }
    driveDir ||= await DR.folder();
    const file = await DR.fileOf(driveDir, G.slug, mode), name = DR.fileName(G.slug, mode);
    let o = { result: entry, backup: null };
    if (!file || file.appProperties?.sig !== DR.synced(name)) { const p = await DR.look(G.slug, mode, entry, file); if (p.newer) { driveLast = last; return hold(p); } o = DR.outcome(p); }
    const s = await DR.sig(o.result), r = await DR.push(driveDir, G.slug, mode, o.result, file, o.backup);
    const sent = file?.appProperties?.sig !== s; if (!sent) driveLast = last;
    DR.record(G.slug, mode, o.result, o.result);
    if (sent || r.backup || driveButton.dataset.state !== 'driveBarOn') after(r, sent);   // nothing went up: the note stays
  } catch (e) { driveDirty = true; driveLast = last; throw e; }
}
const driveMirror = () => chain(upload);
// after each save of the game: at most one upload per DRIVE_MS
function driveSaved() {
  if (!DR) return; driveDirty = true;
  if (!DR.live()) { if (driveButton.dataset.state !== 'driveBarAsk') driveShow('driveBarAsk'); return; }
  if (!driveHeld && !driveTimer) driveTimer = setTimeout(driveMirror, Math.max(0, driveLast + DRIVE_MS - Date.now()));
}
// Drive has a newer slot and the visitor pressed the button: Drive's slots can still be loaded, else overwriting Drive
// needs the warning (and keeps Drive's version as a backup)
async function release() {
  const p = await within(look(true)); if (!p) return;
  if (!p.newer) { driveHeld = null; driveDirty = true; return upload(); }
  if (p.diff.remote.length) await choose(p, true);     // "Load" reloads the page; "Keep this device's" goes on
  if (!p.local || !confirm(I.t('driveOverwrite') + '\n' + I.t('driveOverwriteNote'))) return hold(p);
  const o = DR.outcome(p, 'local'), r = await DR.push(driveDir, G.slug, mode, o.result, p.file, o.backup);
  driveHeld = null; DR.record(G.slug, mode, o.result, o.result); after(r);
}
driveButton.addEventListener('click', async () => {
  if (!DR) return;
  // with the sign-in run out, Google is asked straight from the click (browsers allow its window only then)
  if (!DR.live()) { try { await DR.connect(G.googleClientId, true); } catch (e) { return failed(e); } driveShow('driveBarOn'); }
  chain(async () => { if (driveHeld) return release(); await driveCheck(true); if (!driveHeld) { driveDirty = true; await upload(); } });
});
// before the game starts: Drive is checked when the sign-in is live, else the button offers to reconnect
async function driveOpen() {
  if (!G.googleClientId) return;
  try { const M = await import('/_site/drive.mjs'); if (!M.linked()) return; DR = M; } catch (e) { return console.warn(e); }
  addEventListener('lgp:drive', () => { if (!DR.live() && driveButton.dataset.state !== 'driveBarAsk') driveShow('driveBarAsk', driveDirty ? I.t('driveErrExpired') : ''); });
  let loaded = ''; try { loaded = sessionStorage.getItem(LOADED) || ''; sessionStorage.removeItem(LOADED); } catch {}
  if (!DR.live()) { driveShow('driveBarAsk'); DR.load().catch(e => console.warn(e)); return; }
  driveShow('driveBarOn', loaded ? I.t('driveLoaded') + (loaded === '2' ? ' ' + I.t('driveBackupBar') : '') : '');
  if (loaded) return;
  await (driveBusy = driveCheck(false).catch(failed));
}
const leave = () => { if (driveDirty && DR?.live() && !driveHeld) driveMirror(); };
addEventListener('pagehide', leave);
addEventListener('message', e => { if (e.origin === location.origin && e.source === frame.contentWindow && typeof e.data?.lgpSave === 'string') report(e.data.lgpSave); });
let storage = null;
const src = () => G.kind === 'static' ? 'app/?lang=' + I.lang() : 'frame/?mode=' + mode;
const drain = async () => { try { await Promise.race([G.kind === 'static' ? storage?.drain() : frame.contentWindow.lgpDrain?.(), new Promise(r => setTimeout(r, 8000))]); } catch {} };
// User mods (runtime/mods.js): data and pictures the visitor installed in this browser and switched on for this game on
// the home page. They never leave the browser. The note in localStorage says whether there are any, so a visitor without
// mods loads nothing here. With mods: the service worker that answers the game's /api/mods and /__lucid_mods/ has to
// control this page before the game starts (a forced reload leaves a page without it: reloaded once), the manifest is
// checked again and handed to the game (the sports games' frame takes it as window.__PORTABLE__.mods in bridge.mjs; the
// strategy games' page is told by build.py's line in their app/index.html and asks /api/mods), and the bar says that the game is modded.
// Anything that fails here leaves the game running with its stock data, as without mods.
const modsButton = document.getElementById('lgp-mods'), MODS_RELOAD = 'lgp.modsReload';
const modsShow = (key, n = 0) => { modsButton.hidden = !key; modsButton.dataset.state = key; modsButton.dataset.count = String(n); modsButton.textContent = I.t(key).replace('{n}', n); modsButton.title = key ? I.t(key === 'modsBadge' ? 'modsBadgeTip' : 'modsOffTip') : ''; };
modsButton.addEventListener('click', () => { if (modsButton.dataset.state === 'modsOffBadge') location.reload(); });
async function modsOpen() {
  let on = 0; try { on = JSON.parse(localStorage.getItem('lgp.mods') || 'null')?.on?.[G.slug] || 0; } catch {}
  if (!on) return;
  try {
    await import('/_site/mods.js'); const M = globalThis.lgpMods, info = await M.gameInfo(G.slug);
    if (!info?.modApi) return;
    if (!await M.worker()) {
      let again = false; try { again = !sessionStorage.getItem(MODS_RELOAD); if (again) sessionStorage.setItem(MODS_RELOAD, '1'); } catch {}
      if (again) { location.reload(); return new Promise(() => {}); }
      return modsShow('modsOffBadge');
    }
    try { sessionStorage.removeItem(MODS_RELOAD); } catch {}
    const manifest = await M.active(G.slug, info); if (!manifest) return;
    delete manifest.rev; window.lgpModsManifest = manifest; modsShow('modsBadge', manifest.mods.length);
  } catch (e) { console.warn(e); modsShow('modsOffBadge'); }
}
// the game's frame could not use the mods after all (it is not under the service worker): say so
addEventListener('message', e => { if (e.origin === location.origin && e.source === frame.contentWindow && e.data?.lgpMods === 'off' && window.lgpModsManifest) modsShow('modsOffBadge'); });
await driveOpen();
await modsOpen();
try {
  if (G.kind === 'static') { storage = await window.lgpRts.mount(G.slug, report); window.lucidRTSStorage = storage; report('stSaved'); }
  retitle(); frame.src = src();
} catch (e) { report('stFailed'); console.error(e); }
document.addEventListener('lgp:language', async () => { retitle(); if (state) report(state); if (!modsButton.hidden) modsShow(modsButton.dataset.state, modsButton.dataset.count); if (folder) folderShow(folderButton.dataset.state); if (DR) driveShow(driveButton.dataset.state, driveNote.hidden ? '' : driveNote.textContent); await drain(); frame.src = src(); });
document.getElementById('lgp-home').addEventListener('click', async e => {
  e.preventDefault(); const href = e.currentTarget.href; await drain();
  await Promise.race([Promise.all([folderLive && folderMirror(), driveDirty && DR?.live() && !driveHeld && driveMirror()]), new Promise(r => setTimeout(r, 15000))]); location.href = href;
});
addEventListener('visibilitychange', () => { if (document.visibilityState === 'hidden') { if (folderLive && folderTimer) folderMirror(); leave(); } });
}
