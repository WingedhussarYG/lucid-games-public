// Brings saves from the previous release into this edition. Self-contained ESM, no imports.
// The hook only checks each file and passes it on; the game converts a marked save the first
// time it is loaded (save list, civilisations, maps, units) and shows how many items it dropped.
//   entry: {files: {storageName: base64}}  ->  {files: {storageName: base64}, dropped}
// dropped counts the files this hook refused; items dropped inside a save are reported by the game.
const MARK = 'pv1_';
const NAME = /^[A-Za-z0-9_][A-Za-z0-9 ._+()-]{0,159}$/;
const B64 = /^(?:[A-Za-z0-9+/]{4})*(?:[A-Za-z0-9+/]{2}==|[A-Za-z0-9+/]{3}=)?$/;

function head(b64, n) {
  const t = atob(b64.slice(0, Math.ceil(n / 3) * 4));
  const out = [];
  for (let i = 0; i < t.length && i < n; i++) out.push(t.charCodeAt(i));
  return out;
}

function campaignName(name) {
  return /^(galaxy|continent)-.+\.json$/.test(name);
}

function looksJSON(b64) {
  const h = head(b64, 48);
  for (const c of h) {
    if (c === 0x20 || c === 0x09 || c === 0x0a || c === 0x0d || c === 0xef || c === 0xbb || c === 0xbf) continue;
    return c === 0x7b;
  }
  return false;
}

export async function migratePrivate(entry, ctx) {
  if (!entry || typeof entry.files !== 'object' || entry.files === null) throw new Error('No saves to import');
  const files = {};
  let dropped = 0;
  for (const [raw, b64] of Object.entries(entry.files)) {
    const name = String(raw).normalize('NFC').trim();
    if (!NAME.test(name) || name.includes('..') || typeof b64 !== 'string' || !b64 || !B64.test(b64)) { dropped++; continue; }
    if (name.endsWith('.rsav')) {
      const h = head(b64, 3);
      if (h[0] !== 0x1f || h[1] !== 0x8b || h[2] !== 0x08) { dropped++; continue; }
      files[name.startsWith(MARK) ? name : MARK + name] = b64;
    } else if (campaignName(name)) {
      if (!looksJSON(b64)) { dropped++; continue; }
      files[name] = b64;
    }
    // other storage (settings) is left out: the public edition keeps its own
  }
  if (!Object.keys(files).length) throw new Error('No saves to import');
  return {files, dropped};
}
