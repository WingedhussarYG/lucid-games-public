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
const report = key => { state = key; status.textContent = I.t(key); status.dataset.state = key; if (key === 'stSaved') { folderDirty(); driveDirty(); } };
// this game's saves as one unified save file entry (null when there are none), for the save folder and Google Drive
async function current() {
  if (G.kind === 'static') { const { toB64 } = await import('/_site/save-folder.mjs'), files = {}; for (const [n, bytes] of await window.lgpRts.files(G.slug)) files[n] = await toB64(bytes); return Object.keys(files).length ? { files } : null; }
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
// Google Drive (site.config.json googleClientId, connected on the home page before): the token lives in page memory only,
// so each game page asks Google again with one click on the bar button. Then, a few seconds after the game saves, its file
// on Drive is replaced. When the token runs out (about an hour) uploads pause and the button offers to reconnect; the saves
// stay in this browser as always.
const DRIVE_MS = 4000, driveButton = document.getElementById('lgp-drive'), driveNow = document.getElementById('lgp-drive-now'), driveNote = document.getElementById('lgp-drive-note');
let DR = null, driveTimer = 0, driveBusy = Promise.resolve(), driveDir = '';
const driveShow = (key, text = '') => {
  driveButton.hidden = driveNow.hidden = !DR; driveButton.dataset.state = key; driveButton.textContent = I.t(key); driveButton.title = text;
  driveNote.textContent = text; driveNote.hidden = !text; if (text) notice.hidden = false;
};
function driveDirty() { if (!DR) return; if (!DR.live()) { if (driveButton.dataset.state === 'driveBarOn') driveShow('driveBarAsk'); return; } if (!driveTimer) driveTimer = setTimeout(() => driveMirror(), DRIVE_MS); }
// now: the visitor pressed "Save to Drive now": the file replaces Drive's as after an import (no conflict copy), and the
// result is shown with its time
const driveMirror = (now = false) => driveBusy = driveBusy.then(async () => {
  clearTimeout(driveTimer); driveTimer = 0; if (!DR?.live()) return;
  try {
    const entry = await current(); driveDir ||= await DR.folder();
    if (now && entry) DR.intend([DR.fileName(G.slug, mode)]);
    const r = entry ? await DR.push(driveDir, G.slug, mode, entry) : { conflict: '' };
    // the token may have run out while the upload was on its way
    const on = DR.live() ? 'driveBarOn' : 'driveBarAsk';
    if (now) return driveShow(on, entry ? I.t('driveSavedAt').replace('{time}', new Date().toLocaleTimeString(I.lang() === 'zh' ? 'zh-Hans' : I.lang())) : I.t('driveBarEmpty'));
    driveShow(r.conflict ? 'driveBarConflict' : on, r.conflict ? I.t('driveConflictBar').replace('{files}', r.conflict) : '');
  } catch (e) { console.warn(e); driveShow(e.code === 'expired' ? 'driveBarAsk' : 'driveBarFail', DR.message(e)); }
});
driveButton.addEventListener('click', async () => {
  if (!DR || DR.live()) return;
  try { await DR.connect(G.googleClientId, true); } catch (e) { console.warn(e); return driveShow(DR.live() ? 'driveBarOn' : 'driveBarConnect', DR.message(e)); }
  driveShow('driveBarOn'); driveMirror();
});
// "Save to Drive now": uploads this game's saves at once; with an expired token it asks Google again in the same click first
driveNow.addEventListener('click', async () => {
  if (!DR) return;
  if (!DR.live()) { try { await DR.connect(G.googleClientId, true); } catch (e) { console.warn(e); return driveShow(DR.live() ? 'driveBarOn' : driveButton.dataset.state, DR.message(e)); } }
  await driveMirror(true);
});
(async () => {
  if (!G.googleClientId) return;
  try {
    const M = await import('/_site/drive.mjs'); if (!M.linked()) return;
    DR = M; driveShow('driveBarConnect'); DR.load().catch(e => driveShow('driveBarConnect', DR.message(e)));
    addEventListener('lgp:drive', () => { if (!DR.live() && driveButton.dataset.state !== 'driveBarConnect') driveShow('driveBarAsk', driveTimer ? I.t('driveErrExpired') : ''); });
  } catch (e) { console.warn(e); }
})();
addEventListener('message', e => { if (e.origin === location.origin && e.source === frame.contentWindow && typeof e.data?.lgpSave === 'string') report(e.data.lgpSave); });
let storage = null;
const src = () => G.kind === 'static' ? 'app/?lang=' + I.lang() : 'frame/?mode=' + mode;
const drain = async () => { try { await Promise.race([G.kind === 'static' ? storage?.drain() : frame.contentWindow.lgpDrain?.(), new Promise(r => setTimeout(r, 8000))]); } catch {} };
try {
  if (G.kind === 'static') { storage = await window.lgpRts.mount(G.slug, report); window.lucidRTSStorage = storage; report('stSaved'); }
  retitle(); frame.src = src();
} catch (e) { report('stFailed'); console.error(e); }
document.addEventListener('lgp:language', async () => { retitle(); if (state) report(state); if (folder) folderShow(folderButton.dataset.state); if (DR) driveShow(driveButton.dataset.state, driveNote.hidden ? '' : driveNote.textContent); await drain(); frame.src = src(); });
document.getElementById('lgp-home').addEventListener('click', async e => {
  e.preventDefault(); const href = e.currentTarget.href; await drain();
  await Promise.race([Promise.all([folderLive && folderMirror(), driveTimer && driveMirror()]), new Promise(r => setTimeout(r, 15000))]); location.href = href;
});
addEventListener('visibilitychange', () => { if (document.visibilityState === 'hidden') { if (folderLive && folderTimer) folderMirror(); if (driveTimer) driveMirror(); } });
}
