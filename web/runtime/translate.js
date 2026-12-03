// Page text translator for the sports games. Their launcher builds translate only part of the screen,
// so this applies the game's own dictionary (/locales/<tag>.json, Korean source -> target) to on-screen text.
(() => {
  if (window.__lgpTranslate) return; window.__lgpTranslate = true;
  const cache = new Map(), texts = new WeakMap(), attrs = new WeakMap(), ATTR = ['placeholder', 'title', 'aria-label'];
  let messages = null;
  const norm = s => s.replace(/\s+/g, ' ').trim(), korean = s => /[ㄱ-ㆎ가-힣]/.test(s);
  function convert(current, saved) {
    if (saved && saved.out !== current) saved = null;
    const base = saved ? saved.ko : current;
    if (!korean(base)) return { value: current, record: null };
    const key = norm(base), found = messages && Object.hasOwn(messages, key) ? messages[key] : null;
    if (found == null || found === key) return { value: base, record: null };
    const out = base.match(/^\s*/)[0] + found + base.match(/\s*$/)[0];
    return { value: out, record: { ko: base, out } };
  }
  function text(node) { const r = convert(node.nodeValue, texts.get(node)); r.record ? texts.set(node, r.record) : texts.delete(node); if (node.nodeValue !== r.value) node.nodeValue = r.value; }
  function attribute(el, name) {
    if (!el.hasAttribute(name)) return; let map = attrs.get(el); const r = convert(el.getAttribute(name), map?.get(name));
    if (r.record) { if (!map) attrs.set(el, map = new Map()); map.set(name, r.record); } else map?.delete(name);
    if (el.getAttribute(name) !== r.value) el.setAttribute(name, r.value);
  }
  function walk(root) {
    if (root.nodeType === 3) return text(root);
    if (root.nodeType !== 1 || /^(SCRIPT|STYLE|TEXTAREA|NOSCRIPT)$/.test(root.tagName)) return;
    const w = document.createTreeWalker(root, NodeFilter.SHOW_ELEMENT | NodeFilter.SHOW_TEXT, { acceptNode: n => n.nodeType === 1 && /^(SCRIPT|STYLE|TEXTAREA|NOSCRIPT)$/.test(n.tagName) ? NodeFilter.FILTER_REJECT : NodeFilter.FILTER_ACCEPT });
    for (let n = root; n; n = w.nextNode()) { if (n.nodeType === 3) text(n); else for (const a of ATTR) attribute(n, a); }
  }
  async function load(tag) {
    // only the dictionaries the module ships (build.py lists them), so a passing short tag such as 'en' asks for nothing
    if (!tag || tag === 'ko-KR' || tag === 'ko' || !(window.__PORTABLE__?.locales || []).includes(tag)) return null;
    if (!cache.has(tag)) cache.set(tag, fetch('/locales/' + tag + '.json').then(r => r.ok ? r.json() : null).then(d => d && d.locale === tag && d.messages && typeof d.messages === 'object' ? d.messages : null).catch(() => null));
    return cache.get(tag);
  }
  let applied = null;
  async function sync() { const tag = document.documentElement.lang; if (tag === applied) return; applied = tag; const next = await load(tag); if (document.documentElement.lang !== tag) return; messages = next; if (document.body) walk(document.body); }
  new MutationObserver(list => { for (const m of list) { if (m.type === 'characterData') text(m.target); else if (m.type === 'attributes') attribute(m.target, m.attributeName); else for (const n of m.addedNodes) walk(n); } })
    .observe(document.documentElement, { subtree: true, childList: true, characterData: true, attributes: true, attributeFilter: ATTR });
  new MutationObserver(sync).observe(document.documentElement, { attributes: true, attributeFilter: ['lang'] });
  sync();
})();
