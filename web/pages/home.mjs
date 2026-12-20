// Lucid Games Public: home page. Everything shown comes from /_site/site-data.json, written by build.py from catalog.json.
const I = window.lgpI18n, D = await (await fetch('/_site/site-data.json', { cache: 'no-cache' })).json();
I.setTitles(Object.fromEntries(Object.entries(D.games).map(([id, g]) => [id, g.titles])));
// with Google Drive on offer (site.config.json googleClientId) the storage notice does not say that saves never leave the browser
if (D.googleClientId) { for (const n of document.querySelectorAll('[data-t=savesText]')) n.dataset.t = 'savesTextDrive'; I.apply(); }
const el = (tag, props = {}, ...kids) => { const n = Object.assign(document.createElement(tag), props); n.append(...kids); return n; };
const size = n => n ? (n >= 1048576 ? Math.ceil(n / 1048576) + ' MB' : Math.ceil(n / 1024) + ' KB') : '';
const GROUP = { sports: 'gSports', voyage: 'gVoyage', strategy: 'gStrategy' };
// catalog.json "requires": the game needs a keyboard and a mouse; on a phone or tablet (runtime/device.js) it is listed but not started
const needs = g => g.requires === 'keyboard-mouse', handheld = window.lgpDevice.handheld();
let filter = 'all';
function render() {
  const chips = document.getElementById('filters'); chips.replaceChildren();
  for (const id of ['all', ...D.groups.map(g => g.id)]) {
    const b = el('button', { type: 'button', textContent: I.t(id === 'all' ? 'all' : GROUP[id]) }); b.setAttribute('aria-pressed', String(filter === id));
    b.onclick = () => { filter = id; render(); }; chips.append(b);
  }
  const host = document.getElementById('shelves'); host.replaceChildren();
  for (const group of D.groups) {
    if (filter !== 'all' && filter !== group.id) continue;
    const grid = el('div', { className: 'grid' });
    for (const id of group.games) {
      const g = D.games[id], open = g.status === 'ready', actions = el('div', { className: 'actions' }), blocked = needs(g) && handheld;
      if (open && blocked) { const b = el('span', { className: 'btn alt', textContent: I.t('kbmUnavailable') }); b.setAttribute('aria-disabled', 'true'); actions.append(b); }
      else if (open) {
        actions.append(el('a', { className: 'btn', href: '/play/' + id + '/', textContent: I.t('play') }));
        if (g.kind === 'portable') actions.append(el('a', { className: 'btn alt', href: '/play/' + id + '/?mode=sandbox', textContent: I.t('sandbox') }));
      } else { const b = el('span', { className: 'btn alt', textContent: I.t('soon') }); b.setAttribute('aria-disabled', 'true'); actions.append(b); }
      const card = el('article', { className: 'game' }, el('img', { src: '/_site/art/' + id + '.svg', alt: '', loading: 'lazy', width: 320, height: 180 }),
        el('div', { className: 'body' }, el('h3', { textContent: I.title(id) }), el('small', { textContent: open ? g.version : '' }),
          ...(needs(g) ? [el('p', { className: 'req', textContent: I.t(blocked ? 'kbmBlockedCard' : 'kbmShort') })] : []), actions));
      card.dataset.game = id; card.dataset.status = g.status; if (needs(g)) card.dataset.requires = g.requires; if (blocked) card.dataset.blocked = '1'; grid.append(card);
    }
    // a category whose games all need a keyboard and a mouse says so under its heading
    const note = group.games.every(id => needs(D.games[id])) ? [el('p', { className: 'shelf-note', textContent: I.t('kbmNotice') })] : [];
    host.append(el('section', { className: 'shelf' }, el('h2', { textContent: I.t(GROUP[group.id]) }), ...note, grid));
  }
  const link = d => {
    const label = (d.labelKey ? I.t(d.labelKey) : d.label) +
      (d.id === 'collection' ? ' · ' + I.title('court-manager') + ' HTML / MOD' : '');
    if (d.status !== 'ready' || !d.url) { const s = el('span', { className: 'btn alt' }, label, el('small', { textContent: I.t('soon') })); s.setAttribute('aria-disabled', 'true'); s.dataset.download = d.id; return s; }
    const a = el('a', { className: d.kind === 'launcher' ? 'btn' : 'btn alt', href: d.url, rel: 'noopener' }, label, el('small', { textContent: size(d.bytes) })); a.dataset.download = d.id; return a;
  };
  document.getElementById('dl-launchers').replaceChildren(...D.downloads.filter(d => d.kind === 'launcher').map(link));
  document.getElementById('dl-bundles').replaceChildren(...D.downloads.filter(d => d.kind === 'bundle').map(link));
  const modules = D.downloads.filter(d => d.kind === 'module' && d.status === 'ready' && d.url);
  document.getElementById('dl-modules').replaceChildren(...(modules.length ? modules.map(d => el('li', {}, el('a', { href: d.url, rel: 'noopener', textContent: I.title(d.game) + ' ' + d.version }), el('small', { textContent: size(d.bytes) }))) : [el('li', { textContent: I.t('soon') })]));
  const repo = document.getElementById('repo'); if (D.repositoryUrl) repo.href = D.repositoryUrl; else repo.hidden = true;
}
// Persistent storage: say whether this browser keeps the saves when space runs short, and let the visitor ask for it.
const persistNote = document.getElementById('persist-status'), persistAsk = document.getElementById('persist-ask');
let persistState = 'persistUnsupported';
const showPersist = () => { persistNote.textContent = I.t(persistState); persistAsk.hidden = persistState !== 'persistOff' && persistState !== 'persistDenied'; };
const readPersist = async () => { try { if (navigator.storage?.persisted) persistState = await navigator.storage.persisted() ? 'persistOn' : 'persistOff'; } catch {} showPersist(); };
persistAsk.addEventListener('click', async () => { try { persistState = await navigator.storage.persist() ? 'persistOn' : 'persistDenied'; } catch { persistState = 'persistDenied'; } showPersist(); });
readPersist();
render(); document.addEventListener('lgp:language', () => { render(); showPersist(); });
window.__LGP_HOME__ = { data: D };
// user mods, kept in this browser only (pages/home-mods.mjs); a failure there leaves the rest of the page as it is
import('/_site/home-mods.mjs').catch(e => console.warn(e));
await import('/_site/home-saves.mjs');
