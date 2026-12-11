// Lucid Games Public: the "Mods" panel of the home page. A mod is a .zip of data and pictures (docs/MODDING.md) that the
// visitor picks; it is checked here and kept in this browser's IndexedDB only (runtime/mods.js). Nothing is uploaded.
//   pick a zip -> the checks -> what it is and what it changes -> "Install in this browser" (installed switched off)
//   -> switch it on per game -> the game reads it at its next start -> export as zip / remove
await import('/_site/mods.js');
const M = globalThis.lgpMods, I = window.lgpI18n, D = window.__LGP_HOME__.data, $ = id => document.getElementById(id);
const el = (tag, props = {}, ...kids) => { const n = Object.assign(document.createElement(tag), props); n.append(...kids); return n; };
const fill = (key, values = {}) => I.t(key).replace(/\{(\w+)\}/g, (m, k) => values[k] ?? m);
const size = n => n >= 1048576 ? (n / 1048576).toFixed(1) + ' MB' : Math.max(1, Math.ceil(n / 1024)) + ' KB';
const panel = $('mods'), input = $('mod-file'), pickLabel = $('mod-pick'), review = $('mod-review'), facts = $('mod-review-facts'), status = $('mod-status'), listBox = $('mod-list');
// what is shown is kept as [key, values] so a change of language can say it again
let said = null, rows = [], pending = null, busy = false;
const say = (key, values = {}, state = '') => { said = key ? [key, values, state] : null; status.textContent = key ? fill(key, values) : ''; status.dataset.state = state; };
const GROUPS = { modErrZip: ['NOT_ZIP', 'UNSUPPORTED_ZIP'], modErrPath: ['BAD_PATH', 'LINK_NOT_ALLOWED', 'DUPLICATE_FILE'], modErrSize: ['TOO_LARGE', 'TOO_MANY_FILES'], modErrCode: ['CODE_NOT_ALLOWED', 'FILE_NOT_ALLOWED', 'BAD_FILE'],
  modErrImage: ['BAD_IMAGE'], modErrManifest: ['NO_MANIFEST', 'BAD_MANIFEST', 'UNSUPPORTED_SCHEMA', 'UNKNOWN_FIELD', 'BAD_FIELD', 'PERMISSION_MISSING', 'BAD_ASSET', 'MISSING_ASSET', 'UNKNOWN_GAME', 'NOT_FOR_GAME', 'ID_MISMATCH'],
  modErrSpace: ['NO_SPACE'], modErrMany: ['TOO_MANY_MODS'] };
// the reason in words, then the code of docs/MODDING.md (section 5) with the file or field it names
function reason(e) {
  const code = e instanceof M.ModError ? e.code : '', key = Object.keys(GROUPS).find(k => GROUPS[k].includes(code)) || 'modErrOther';
  if (!code) console.warn(e);
  return I.t(key) + (code ? ' [' + code + (e.detail ? ': ' + String(e.detail).slice(0, 120) : '') + ']' : '');
}
const failed = e => { status.textContent = fill('modsRejected', { reason: reason(e) }); status.dataset.state = 'error'; status.dataset.code = e instanceof M.ModError ? e.code : 'ERROR'; said = null; };
const lock = on => { busy = on; panel.classList.toggle('working', on); for (const n of panel.querySelectorAll('button, input')) n.disabled = on; };
const titles = ids => ids.map(id => I.title(id)).join(', ');
// why a mod cannot be switched on for a game of this site, or '' when it can
function blocked(game, range) {
  const g = D.games[game];
  if (!g || g.status !== 'ready') return I.t('modsGameSoon');
  if (!g.modApi) return I.t('modsGameNoApi');
  if (!M.compatible({ minVersion: range.minVersion, maxVersion: range.maxVersion }, g.version)) return fill('modsGameVersion', { version: g.version });
  return '';
}
function showReview() {
  review.hidden = !pending; if (!pending) return;
  const m = pending.manifest, old = rows.find(r => r.id === m.id);
  facts.replaceChildren(
    el('li', { textContent: fill('modsReviewMeta', { name: m.name, version: m.version, author: m.author, files: pending.files.size, size: size(pending.bytes) }) }),
    el('li', { textContent: fill('modsReviewGames', { games: titles(Object.keys(m.games)) }) }),
    el('li', { textContent: fill('modsReviewKinds', { kinds: m.permissions.map(p => I.t('modPerm_' + p)).join(', ') }) }),
    ...(m.description ? [el('li', { textContent: m.description })] : []),
    ...(old ? [el('li', { textContent: fill('modsReplace', { version: old.version }) })] : []));
  review.dataset.mod = m.id;
}
function render() {
  listBox.replaceChildren(...(rows.length ? rows.map(r => {
    const use = el('div', { className: 'use' }, el('b', { textContent: I.t('modsUseIn') }));
    for (const [game, range] of Object.entries(r.games)) {
      const why = blocked(game, range);
      if (why) { const s = el('span', { className: 'off', textContent: I.title(game) + ' — ' + why }); s.dataset.game = game; use.append(s); continue; }
      const box = el('input', { type: 'checkbox', checked: !!r.enabled[game] }); box.dataset.game = game;
      box.addEventListener('change', () => { const on = box.checked; if (busy) { box.checked = !on; return; } act(async () => { await M.setEnabled(r.id, game, on); await refresh(); say('modsNextStart'); }); });
      use.append(el('label', {}, box, el('span', { textContent: I.title(game) })));
    }
    const out = el('button', { type: 'button', className: 'btn alt', textContent: I.t('modsExport') }), del = el('button', { type: 'button', className: 'btn alt', textContent: I.t('modsRemove') });
    out.dataset.action = 'export'; del.dataset.action = 'remove';
    out.addEventListener('click', () => act(async () => {
      const { name, blob } = await M.exportZip(r.id), a = el('a', { href: URL.createObjectURL(blob), download: name });
      document.body.append(a); a.click(); a.remove(); setTimeout(() => URL.revokeObjectURL(a.href), 60000); say('modsExported', { file: name });
    }));
    del.addEventListener('click', () => { if (confirm(fill('modsRemoveAsk', { name: r.name + ' ' + r.version }))) act(async () => { await M.remove(r.id); await refresh(); say('modsRemoved', { name: r.name }); }); });
    const li = el('li', {}, el('h4', {}, r.name, el('small', { textContent: r.version + ' · ' + r.author + ' · ' + size(r.bytes) })),
      ...(r.description ? [el('p', { className: 'about', textContent: r.description })] : []), use, el('div', { className: 'actions' }, out, del));
    li.dataset.mod = r.id; return li;
  }) : [el('li', { className: 'none', textContent: I.t('modsNone') })]));
  showReview();
  if (busy) lock(true);      // what was just drawn waits like the rest until the running step is done
}
// the list again, and the worker with it: started while a mod is installed, gone when none is left
async function refresh() {
  rows = await M.list(); render();
  if (rows.length) M.worker(0); else M.retire();
}
async function act(job) {
  if (busy) return; lock(true);
  try { await job(); } catch (e) { failed(e); await refresh().catch(() => {}); } finally { lock(false); }
}
input.addEventListener('change', () => {
  const file = input.files?.[0]; input.value = ''; if (!file) return;
  act(async () => { pending = null; showReview(); say('modsChecking'); pending = await M.inspect(file); say(''); showReview(); $('mod-install').focus(); });
});
$('mod-cancel').addEventListener('click', () => { pending = null; showReview(); say(''); });
$('mod-install').addEventListener('click', () => act(async () => {
  if (!pending) return;
  const got = await M.install(pending); pending = null;
  await refresh(); say('modsInstalled', { name: got.name + ' ' + got.version });
}));
document.addEventListener('lgp:language', () => { render(); if (said) say(...said); });
const guide = $('mod-guide'); if (D.repositoryUrl) { guide.href = D.repositoryUrl + '/blob/HEAD/docs/MODDING.md'; guide.hidden = false; }
// a browser that cannot keep or serve mods (no IndexedDB, no service worker, as in some private windows) says so
const able = 'indexedDB' in window && 'serviceWorker' in navigator && typeof DecompressionStream === 'function';
try { if (!able) throw Error('unsupported'); await refresh(); input.disabled = false; }
catch (e) { console.warn(e); pickLabel.setAttribute('aria-disabled', 'true'); say('modsUnsupported'); render(); }
panel.dataset.ready = '1';
