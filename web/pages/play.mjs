// Game page: one "home" bar above the game. The game itself runs in the frame below it.
const G = window.__LGP_GAME__, I = window.lgpI18n, frame = document.getElementById('lgp-game'), status = document.getElementById('lgp-status');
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
const report = key => { state = key; status.textContent = I.t(key); status.dataset.state = key; if (key === 'stSaved') folderDirty(); };
// Optional save folder on the visitor's disk: after the game saves, its saves are also written there as a file,
// at most once per FOLDER_MS while playing, and on the way back to the home page.
const FOLDER_MS = 60 * 1000, folderButton = document.getElementById('lgp-folder');
let folder = null, folderLive = false, folderTimer = 0, folderBusy = Promise.resolve(), F = null;
const folderShow = key => { folderButton.hidden = !folder; folderButton.dataset.state = key; folderButton.textContent = I.t(key); folderButton.title = folder ? folder.name : ''; };
function folderDirty() { if (folderLive && !folderTimer) folderTimer = setTimeout(() => folderMirror(), FOLDER_MS); }
const folderMirror = () => folderBusy = folderBusy.then(async () => {
  clearTimeout(folderTimer); folderTimer = 0; if (!folderLive) return;
  try {
    let entry = null;
    if (G.kind === 'static') { const files = {}; for (const [n, bytes] of await window.lgpRts.files(G.slug)) files[n] = await F.toB64(bytes); if (Object.keys(files).length) entry = { files }; }
    else { const got = await frame.contentWindow.lgpExport?.(); if (got?.saves?.length) entry = { saves: got.saves }; }
    if (entry) await F.write(folder, G.slug, mode, entry);
    folderShow('folderBarOn');
  } catch (e) { console.warn(e); folderLive = (await F.permission(folder)) === 'granted'; folderShow(folderLive ? 'folderBarFail' : 'folderBarAsk'); }
});
folderButton.addEventListener('click', async () => { if (folderLive || !folder) return; folderLive = (await F.permission(folder, true)) === 'granted'; folderShow(folderLive ? 'folderBarOn' : 'folderBarAsk'); if (folderLive) folderMirror(); });
(async () => { try { F = await import('/_site/save-folder.mjs'); folder = await F.get(); if (!folder) return; folderLive = (await F.permission(folder)) === 'granted'; folderShow(folderLive ? 'folderBarOn' : 'folderBarAsk'); } catch (e) { console.warn(e); } })();
addEventListener('message', e => { if (e.origin === location.origin && e.source === frame.contentWindow && typeof e.data?.lgpSave === 'string') report(e.data.lgpSave); });
let storage = null;
const src = () => G.kind === 'static' ? 'app/?lang=' + I.lang() : 'frame/?mode=' + mode;
const drain = async () => { try { await Promise.race([G.kind === 'static' ? storage?.drain() : frame.contentWindow.lgpDrain?.(), new Promise(r => setTimeout(r, 8000))]); } catch {} };
try {
  if (G.kind === 'static') { storage = await window.lgpRts.mount(G.slug, report); window.lucidRTSStorage = storage; report('stSaved'); }
  retitle(); frame.src = src();
} catch (e) { report('stFailed'); console.error(e); }
document.addEventListener('lgp:language', async () => { retitle(); if (state) report(state); if (folder) folderShow(folderButton.dataset.state); await drain(); frame.src = src(); });
document.getElementById('lgp-home').addEventListener('click', async e => { e.preventDefault(); const href = e.currentTarget.href; await drain(); if (folderLive) await Promise.race([folderMirror(), new Promise(r => setTimeout(r, 15000))]); location.href = href; });
addEventListener('visibilitychange', () => { if (document.visibilityState === 'hidden' && folderLive && folderTimer) folderMirror(); });
}
