// Lucid Games Public: strategy wiki behaviour. No network access except the wiki's own search index.
(() => {
  const d = document, root = d.documentElement, body = d.body;
  const LKEY = 'lgp.lang', TKEY = 'lgp.wiki.theme';
  const get = k => { try { return localStorage.getItem(k); } catch { return null; } };
  const set = (k, v) => { try { v == null ? localStorage.removeItem(k) : localStorage.setItem(k, v); } catch {} };
  const norm = s => s.toLowerCase().normalize('NFKD').replace(/[̀-ͯ]/g, '');

  // language switch
  const sel = d.getElementById('lang');
  if (sel) sel.addEventListener('change', () => { const o = sel.selectedOptions[0]; set(LKEY, o.dataset.code); location.href = sel.value + location.hash; });
  for (const a of d.querySelectorAll('.langs a[data-code]')) a.addEventListener('click', () => set(LKEY, a.dataset.code));

  // theme: auto → light → dark
  const tb = d.getElementById('theme');
  const paint = () => { const t = get(TKEY); if (t) root.dataset.theme = t; else delete root.dataset.theme; if (tb) tb.textContent = tb.dataset[t || 'auto']; };
  if (tb) tb.addEventListener('click', () => { const t = get(TKEY); set(TKEY, !t ? 'light' : t === 'light' ? 'dark' : null); paint(); });
  paint();

  // table of contents collapses on small screens
  const toc = d.querySelector('details.toc');
  if (toc && matchMedia('(max-width:900px)').matches) toc.open = false;

  // page filter
  const pf = d.getElementById('pf'), pc = d.getElementById('pfc');
  if (pf) {
    const items = [...d.querySelectorAll('.it')], cache = new WeakMap();
    const text = el => { let t = cache.get(el); if (t === undefined) { t = norm(el.textContent); cache.set(el, t); } return t; };
    const groups = [...d.querySelectorAll('.grp')];
    let timer;
    const run = () => {
      const q = norm(pf.value.trim()), words = q.split(/\s+/).filter(Boolean); let shown = 0;
      for (const el of items) { const ok = !words.length || words.every(w => text(el).includes(w)); el.classList.toggle('hide', !ok); if (ok) shown++; }
      for (const g of groups) {
        if (g.classList.contains('it')) continue;
        const any = !!g.querySelector('.it:not(.hide)') || !g.querySelector('.it');
        g.classList.toggle('hide', !any);
        if (g.tagName === 'DETAILS' && words.length && any) g.open = true;
      }
      if (pc) pc.textContent = words.length ? pc.dataset.t.replace('{n}', shown).replace('{m}', items.length) : '';
      const none = d.getElementById('pfn'); if (none) none.hidden = !(words.length && !shown);
    };
    pf.addEventListener('input', () => { clearTimeout(timer); timer = setTimeout(run, 120); });
    const q = new URLSearchParams(location.search).get('q'); if (q) { pf.value = q; run(); }
  }

  // open the <details> that holds the link target
  const reveal = () => { if (location.hash.length < 2) return; let el; try { el = d.getElementById(decodeURIComponent(location.hash.slice(1))); } catch { return; }
    if (!el) return; for (let p = el; p; p = p.parentElement) { if (p.tagName === 'DETAILS') p.open = true; p.classList && p.classList.remove('hide'); } el.scrollIntoView(); };
  addEventListener('hashchange', reveal); if (location.hash) setTimeout(reveal, 0);

  // wiki-wide search (index is fetched the first time the box is used)
  const gs = d.getElementById('gs'), gr = d.getElementById('gres');
  if (gs && gr) {
    let index = null, loading = null;
    const load = () => loading || (loading = fetch(body.dataset.base + 'search.json').then(r => r.json()).then(j => { index = j.map(e => [norm(e[0] + ' ' + e[1]), e]); }).catch(() => { index = []; }));
    const show = () => {
      const words = norm(gs.value.trim()).split(/\s+/).filter(Boolean);
      if (!words.length || !index) { gr.hidden = true; return; }
      const out = []; for (const [t, e] of index) { if (words.every(w => t.includes(w))) { out.push(e); if (out.length >= 40) break; } }
      gr.textContent = '';
      if (!out.length) { const p = d.createElement('p'); p.textContent = gs.dataset.none; gr.append(p); }
      for (const e of out) { const a = d.createElement('a'); a.href = body.dataset.base + e[2]; a.textContent = e[0]; const s = d.createElement('small'); s.textContent = e[1]; a.append(s); gr.append(a); }
      gr.hidden = false;
    };
    let timer;
    gs.addEventListener('focus', () => load().then(show));
    gs.addEventListener('input', () => { clearTimeout(timer); timer = setTimeout(() => load().then(show), 100); });
    gs.addEventListener('keydown', e => { if (e.key === 'Escape') { gr.hidden = true; gs.blur(); } if (e.key === 'Enter') { const a = gr.querySelector('a'); if (a && !gr.hidden) location.href = a.href; } });
    d.addEventListener('click', e => { if (!e.target.closest('.gsearch')) gr.hidden = true; });
  }
})();
