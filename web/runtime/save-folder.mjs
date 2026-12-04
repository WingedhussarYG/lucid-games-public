// Lucid Games Public: an optional save folder on the visitor's own disk (File System Access API; Chrome and Edge on desktop).
// The browser's own storage stays the working copy. When a folder is chosen, each game's saves are also written there as
// <game>.lpsave.json (sandbox: <game>.sandbox.lpsave.json), each one a unified save file holding that one game.
export const FORMAT = 'lucid-public-save';
export const supported = typeof window.showDirectoryPicker === 'function';
const open = () => new Promise((res, rej) => { const r = indexedDB.open('lgp-save-folder', 1); r.onupgradeneeded = () => r.result.createObjectStore('kv'); r.onsuccess = () => res(r.result); r.onerror = () => rej(r.error); });
const kv = async (mode, fn) => { const db = await open(); try { return await new Promise((res, rej) => { const t = db.transaction('kv', mode), q = fn(t.objectStore('kv')); t.oncomplete = () => res(q?.result); t.onerror = t.onabort = () => rej(t.error); }); } finally { db.close(); } };
export const get = async () => { if (!supported) return null; try { return (await kv('readonly', s => s.get('dir'))) || null; } catch { return null; } };
export const set = handle => kv('readwrite', s => s.put(handle, 'dir'));
export const clear = () => kv('readwrite', s => s.delete('dir'));
// 'granted', 'prompt' (the visitor has to allow it again, which needs a click) or 'denied'
export async function permission(handle, ask = false) {
  try { const opts = { mode: 'readwrite' }; let p = await handle.queryPermission(opts); if (p !== 'granted' && ask) p = await handle.requestPermission(opts); return p; } catch { return 'denied'; }
}
export const pick = () => window.showDirectoryPicker({ id: 'lgp-saves', mode: 'readwrite' });
export const fileName = (id, mode = 'player') => id + (mode === 'sandbox' ? '.sandbox' : '') + '.lpsave.json';
export async function write(handle, id, mode, entry) {
  const file = await handle.getFileHandle(fileName(id, mode), { create: true }), out = await file.createWritable();
  try { await out.write(JSON.stringify({ format: FORMAT, version: 1, edition: 'public', savedAt: new Date().toISOString(), games: { [id]: entry } })); } finally { await out.close(); }
}
// every unified save file in the folder, parsed: [{ name, data }]
export async function readAll(handle) {
  const list = [];
  for await (const [name, entry] of handle.entries()) {
    if (entry.kind !== 'file' || !name.endsWith('.lpsave.json')) continue;
    try { const data = JSON.parse(await (await entry.getFile()).text()); if (data?.format === FORMAT && data.edition === 'public' && data.games && typeof data.games === 'object') list.push({ name, data }); } catch {}
  }
  return list;
}
export const toB64 = async bytes => { const url = await new Promise(r => { const f = new FileReader(); f.onload = () => r(f.result); f.readAsDataURL(new Blob([bytes])); }); return url.slice(url.indexOf(',') + 1); };
