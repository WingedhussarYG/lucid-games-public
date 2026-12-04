// Game page: one "home" bar above the game. The game itself runs in the frame below it.
const G = window.__LGP_GAME__, I = window.lgpI18n, frame = document.getElementById('lgp-game'), status = document.getElementById('lgp-status');
I.setTitles({ [G.slug]: G.titles }); I.apply();
const mode = G.kind === 'portable' && new URLSearchParams(location.search).get('mode') === 'sandbox' ? 'sandbox' : 'player';
document.getElementById('lgp-mode').hidden = mode !== 'sandbox';
// Where saves live, shown above the game until the visitor closes it (once per browser).
const notice = document.getElementById('lgp-notice'), NOTICE_KEY = 'lgp.saveNotice';
try { notice.hidden = localStorage.getItem(NOTICE_KEY) === '1'; } catch { notice.hidden = false; }
document.getElementById('lgp-notice-close').addEventListener('click', () => { notice.hidden = true; try { localStorage.setItem(NOTICE_KEY, '1'); } catch {} });
let state = '';
const report = key => { state = key; status.textContent = I.t(key); status.dataset.state = key; };
const retitle = () => { document.title = I.title(G.slug) + ' · Lucid Games Public'; frame.title = I.title(G.slug); };
addEventListener('message', e => { if (e.origin === location.origin && e.source === frame.contentWindow && typeof e.data?.lgpSave === 'string') report(e.data.lgpSave); });
let storage = null;
const src = () => G.kind === 'static' ? 'app/?lang=' + I.lang() : 'frame/?mode=' + mode;
const drain = async () => { try { await Promise.race([G.kind === 'static' ? storage?.drain() : frame.contentWindow.lgpDrain?.(), new Promise(r => setTimeout(r, 8000))]); } catch {} };
try {
  if (G.kind === 'static') { storage = await window.lgpRts.mount(G.slug, report); window.lucidRTSStorage = storage; report('stSaved'); }
  retitle(); frame.src = src();
} catch (e) { report('stFailed'); console.error(e); }
document.addEventListener('lgp:language', async () => { retitle(); if (state) report(state); await drain(); frame.src = src(); });
document.getElementById('lgp-home').addEventListener('click', async e => { e.preventDefault(); const href = e.currentTarget.href; await drain(); location.href = href; });
