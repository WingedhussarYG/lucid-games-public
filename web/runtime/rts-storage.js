// Lucid Games Public: save files of the two real-time strategy games, kept in this browser's IndexedDB.
// The game engine needs synchronous reads, so every file is held in memory and written through.
(() => {
  const open = slug => new Promise((res, rej) => { const r = indexedDB.open('lgp-rts-' + slug, 1); r.onupgradeneeded = () => r.result.createObjectStore('files'); r.onsuccess = () => res(r.result); r.onerror = () => rej(r.error); });
  const all = db => new Promise((res, rej) => { const files = new Map(), t = db.transaction('files'), q = t.objectStore('files').openCursor(); q.onsuccess = () => { const c = q.result; if (c) { files.set(c.key, new Uint8Array(c.value)); c.continue(); } }; t.oncomplete = () => res(files); t.onerror = t.onabort = () => rej(t.error); });
  const put = (db, entries) => new Promise((res, rej) => { const t = db.transaction('files', 'readwrite'), s = t.objectStore('files'); for (const [name, bytes] of entries) bytes === null ? s.delete(name) : s.put(bytes, name); t.oncomplete = res; t.onerror = t.onabort = () => rej(t.error); });
  window.lgpRts = {
    async files(slug) { const db = await open(slug); try { return await all(db); } finally { db.close(); } },
    async store(slug, entries) { const db = await open(slug); try { await put(db, entries); } finally { db.close(); } },
    // Returns the synchronous storage object the game looks for as window.lucidRTSStorage.
    async mount(slug, report = () => {}) {
      const db = await open(slug), files = await all(db); let pending = 0;
      const write = (name, bytes) => {
        const data = bytes === null ? null : new Uint8Array(bytes);
        data === null ? files.delete(name) : files.set(name, data);
        pending++; report('stSaving');
        put(db, [[name, data]]).then(() => { if (!--pending) report('stSaved'); }, e => { pending--; report('stFailed'); console.error(e); });
        return '';
      };
      try { navigator.storage?.persist?.(); } catch {}
      return { read: name => files.get(name) ?? null, write, remove: name => write(name, null),
        list: () => [...files.keys()].filter(n => n.endsWith('.rsav')).sort().reverse(), listAll: () => [...files.keys()].sort(),
        drain: async () => { for (let i = 0; i < 100 && pending; i++) await new Promise(r => setTimeout(r, 100)); } };
    },
  };
})();
