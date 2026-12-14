// Lucid Games Public: user mods on the website. Data and images only, never code. Format: docs/MODDING.md.
// A mod never leaves this browser: the visitor picks a .zip, it is checked here with the same rules as the desktop
// launcher (launcher-desktop/app/mods.cjs, ported line by line below) and kept in this browser's IndexedDB ("lgp-mods").
// Nothing is uploaded, nothing goes into a save file or to Google Drive, and no other visitor or device sees it.
// The service worker (/sw.js) answers /api/mods and /__lucid_mods/<id>/assets/... from that database for the game that
// asks; the sports games get the same manifest as window.__PORTABLE__.mods before they start (runtime/bridge.mjs).
// This file runs in three places and so uses neither import/export nor window: pages load it with <script>, modules with
// import('/_site/mods.js'), the service worker with importScripts. It defines globalThis.lgpMods.
(() => {
  'use strict';
  const G = globalThis;
  if (G.lgpMods) return;
  const GAMES = ['sports-empire', 'touchline-manager', 'dugout-manager', 'court-manager','gridiron-manager', 'pit-manager', 'e-champion-manager', 'azure-voyage', 'bluewater-command', 'chronica-divina', 'world-of-realms', 'colliding-worlds'];
  const LIMITS = { archive: 50 * 1024 * 1024, entries: 2000, file: 8 * 1024 * 1024, image: 4 * 1024 * 1024, text: 256 * 1024, total: 128 * 1024 * 1024, ratio: 200, pixels: 4096, json: 8 * 1024 * 1024, mods: 64 };
  const MOD_ID = /^[a-z0-9][a-z0-9-]{1,46}[a-z0-9]$/;
  const VERSION = /^\d{1,6}\.\d{1,6}\.\d{1,6}(?:[-+][0-9A-Za-z.-]{1,20})?$/;
  const RELEASE = /^[0-9A-Za-z][0-9A-Za-z._-]{0,40}$/;
  const SEGMENT = /^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$/;
  const LOCALES = new Set(['ko-KR', 'en-GB', 'en-US', 'es-ES', 'ja-JP', 'zh-CN', 'de-DE', 'fr-FR', 'ko', 'en', 'es', 'ja', 'zh', 'de', 'fr']);
  const PERMISSIONS = ['names', 'images', 'text', 'add', 'rts-factions', 'rts-units', 'rts-buildings', 'rts-abilities'];
  const IMAGE = { png: 'image/png', webp: 'image/webp', jpg: 'image/jpeg', jpeg: 'image/jpeg' };
  const DOCS = new Set(['readme.txt', 'readme.md', 'license.txt', 'license.md', 'credits.txt']);
  const CODE = /\.(?:m?js|cjs|jsx|tsx?|wasm|html?|xhtml|svgz?|xml|xsl|css|exe|dll|so|dylib|node|sh|bash|bat|cmd|com|ps1|vbs|jar|class|py|pyc|rb|pl|php|lua|apk|ipa|app|msi|lgm|zip|gz|tgz|7z|rar|asar)$/i;
  const RESERVED = /^(?:con|prn|aux|nul|com[1-9]|lpt[1-9])(?:\.|$)/i;
  class ModError extends Error { constructor(code, detail = '') { super(code + (detail ? ': ' + detail : '')); this.name = 'ModError'; this.code = code; this.detail = detail; } }
  const fail = (code, detail) => { throw new ModError(code, detail); };
  const plain = v => !!v && typeof v === 'object' && !Array.isArray(v) && Object.getPrototypeOf(v) === Object.prototype;
  const str = (v, max) => typeof v === 'string' && v.length > 0 && v.length <= max && v.trim() === v && !/[\u0000-\u001f\u007f<>]/.test(v);
  const safeKey = k => typeof k === 'string' && k.length > 0 && k.length <= 160 && !['__proto__', 'constructor', 'prototype'].includes(k) && !/[\u0000-\u001f]/.test(k);
  const u16 = (b, i) => b[i] | b[i + 1] << 8, u32 = (b, i) => (b[i] | b[i + 1] << 8 | b[i + 2] << 16 | b[i + 3] << 24) >>> 0;
  const b16 = (b, i) => b[i] << 8 | b[i + 1], b32 = (b, i) => (b[i] << 24 | b[i + 1] << 16 | b[i + 2] << 8 | b[i + 3]) >>> 0;
  const latin = (b, from, to) => String.fromCharCode(...b.subarray(from, to));
  const same = (a, b) => { if (a.length !== b.length) return false; for (let i = 0; i < a.length; i++) if (a[i] !== b[i]) return false; return true; };
  let crcTable;
  function crc32(buf) {
    if (!crcTable) { crcTable = new Int32Array(256); for (let n = 0; n < 256; n++) { let c = n; for (let k = 0; k < 8; k++) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1; crcTable[n] = c; } }
    let c = -1; for (let i = 0; i < buf.length; i++) c = crcTable[(c ^ buf[i]) & 0xff] ^ (c >>> 8); return (c ^ -1) >>> 0;
  }
  // --- archive ---------------------------------------------------------------------------------
  function checkPath(name) {
    if (typeof name !== 'string' || !name.length || name.length > 200) fail('BAD_PATH', String(name).slice(0, 80));
    const parts = name.split('/');
    if (parts.length > 8 || !parts.every(p => SEGMENT.test(p) && !RESERVED.test(p) && !/[. ]$/.test(p))) fail('BAD_PATH', name);
    return name;
  }
  // Inflate one member, never producing more than it declares (a member that grows past its declared size is refused).
  async function inflate(data, size, name) {
    if (typeof DecompressionStream !== 'function') fail('UNSUPPORTED_BROWSER', 'DecompressionStream');
    const out = new Uint8Array(size); let at = 0;
    try {
      const reader = new Blob([data]).stream().pipeThrough(new DecompressionStream('deflate-raw')).getReader();
      for (;;) {
        const { done, value } = await reader.read(); if (done) break;
        if (at + value.length > size) { reader.cancel().catch(() => {}); fail('TOO_LARGE', 'inflate: ' + name); }
        out.set(value, at); at += value.length;
      }
    } catch (e) { if (e instanceof ModError) throw e; fail('TOO_LARGE', 'inflate: ' + name); }
    if (at !== size) fail('NOT_ZIP', 'checksum: ' + name);
    return out;
  }
  /** Read a .zip (stored or deflated members only) into Map {path: Uint8Array}. Encrypted, zip64, split or linked members are refused. */
  async function readZip(buf) {
    if (!(buf instanceof Uint8Array) || buf.length < 22) fail('NOT_ZIP');
    if (buf.length > LIMITS.archive) fail('TOO_LARGE', 'archive');
    let eocd = -1;
    for (let i = buf.length - 22; i >= Math.max(0, buf.length - 22 - 65535); i--) if (u32(buf, i) === 0x06054b50) { eocd = i; break; }
    if (eocd < 0) fail('NOT_ZIP');
    if (eocd >= 20 && u32(buf, eocd - 20) === 0x07064b50) fail('UNSUPPORTED_ZIP', 'zip64');
    const disk = u16(buf, eocd + 4), cdDisk = u16(buf, eocd + 6), onDisk = u16(buf, eocd + 8), count = u16(buf, eocd + 10);
    const cdSize = u32(buf, eocd + 12), cdOffset = u32(buf, eocd + 16), comment = u16(buf, eocd + 20);
    if (disk || cdDisk || onDisk !== count) fail('UNSUPPORTED_ZIP', 'split');
    if (count === 0xffff || cdSize === 0xffffffff || cdOffset === 0xffffffff) fail('UNSUPPORTED_ZIP', 'zip64');
    if (eocd + 22 + comment !== buf.length) fail('NOT_ZIP', 'trailing data');
    if (count > LIMITS.entries) fail('TOO_MANY_FILES', String(count));
    if (cdOffset + cdSize !== eocd) fail('NOT_ZIP', 'directory');
    const files = new Map(), lower = new Set(), ranges = []; let at = cdOffset, total = 0;
    for (let n = 0; n < count; n++) {
      if (at + 46 > eocd || u32(buf, at) !== 0x02014b50) fail('NOT_ZIP', 'entry');
      const made = u16(buf, at + 4) >> 8, flags = u16(buf, at + 8), method = u16(buf, at + 10), crc = u32(buf, at + 16);
      const csize = u32(buf, at + 20), usize = u32(buf, at + 24), nlen = u16(buf, at + 28), elen = u16(buf, at + 30), clen = u16(buf, at + 32);
      const startDisk = u16(buf, at + 34), attrs = u32(buf, at + 38), offset = u32(buf, at + 42);
      if (at + 46 + nlen + elen + clen > eocd) fail('NOT_ZIP', 'entry');
      const raw = buf.subarray(at + 46, at + 46 + nlen); at += 46 + nlen + elen + clen;
      if (flags & 0x41) fail('UNSUPPORTED_ZIP', 'encrypted');
      if (startDisk) fail('UNSUPPORTED_ZIP', 'split');
      if (csize === 0xffffffff || usize === 0xffffffff || offset === 0xffffffff) fail('UNSUPPORTED_ZIP', 'zip64');
      let name; try { name = new TextDecoder('utf-8', { fatal: true }).decode(raw); } catch { fail('BAD_PATH', 'encoding'); }
      if (name.includes('\\') || name.startsWith('/') || /^[A-Za-z]:/.test(name) || name.split('/').some(p => p === '..' || p === '.')) fail('BAD_PATH', name);
      const mode = made === 3 ? attrs >>> 16 : 0;
      if ((mode & 0o170000) === 0o120000) fail('LINK_NOT_ALLOWED', name);
      if (name.endsWith('/')) { if (usize || csize) fail('BAD_PATH', name); checkPath(name.slice(0, -1)); continue; }
      if (mode && (mode & 0o170000) !== 0o100000) fail('BAD_PATH', name);
      if (/(^|\/)(__MACOSX|\.DS_Store|Thumbs\.db|desktop\.ini)(\/|$)/i.test(name)) continue;
      checkPath(name);
      if (lower.has(name.toLowerCase())) fail('DUPLICATE_FILE', name); lower.add(name.toLowerCase());
      if (method !== 0 && method !== 8) fail('UNSUPPORTED_ZIP', 'method ' + method);
      if (usize > LIMITS.file) fail('TOO_LARGE', name);
      if ((total += usize) > LIMITS.total) fail('TOO_LARGE', 'total');
      if (usize > 1024 * 1024 && usize / Math.max(1, csize) > LIMITS.ratio) fail('TOO_LARGE', 'compression ratio: ' + name);
      if (method === 0 && csize !== usize) fail('NOT_ZIP', name);
      if (offset + 30 > cdOffset || u32(buf, offset) !== 0x04034b50) fail('NOT_ZIP', 'local header');
      const lnlen = u16(buf, offset + 26), lelen = u16(buf, offset + 28), lflags = u16(buf, offset + 6);
      if (lflags & 0x41) fail('UNSUPPORTED_ZIP', 'encrypted');
      if (!same(buf.subarray(offset + 30, offset + 30 + lnlen), raw)) fail('NOT_ZIP', 'name mismatch');
      const start = offset + 30 + lnlen + lelen, end = start + csize;
      if (end > cdOffset) fail('NOT_ZIP', 'bounds');
      for (const [a, b] of ranges) if (offset < b && end > a) fail('NOT_ZIP', 'overlap');
      ranges.push([offset, end]);
      const data = method === 8 ? await inflate(buf.subarray(start, end), usize, name) : buf.slice(start, end);
      if (data.length !== usize || crc32(data) !== crc) fail('NOT_ZIP', 'checksum: ' + name);
      files.set(name, data);
    }
    return files;
  }
  // A zip of the mod folder itself ("my-mod/mod.json") is accepted as well as one of its contents.
  function unwrap(files) {
    if (files.has('mod.json')) return files;
    const tops = new Set([...files.keys()].map(n => n.split('/')[0]));
    if (tops.size !== 1) fail('NO_MANIFEST');
    const top = [...tops][0] + '/', out = new Map();
    for (const [n, b] of files) { if (!n.startsWith(top)) fail('NO_MANIFEST'); out.set(n.slice(top.length), b); }
    if (!out.has('mod.json')) fail('NO_MANIFEST');
    return out;
  }
  // --- images ----------------------------------------------------------------------------------
  function imageSize(buf, type) {
    if (type === 'png') {
      if (buf.length < 33 || !same(buf.subarray(0, 8), [0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]) || b32(buf, 8) !== 13 || latin(buf, 12, 16) !== 'IHDR') return null;
      return [b32(buf, 16), b32(buf, 20)];
    }
    if (type === 'jpg' || type === 'jpeg') {
      if (buf.length < 4 || buf[0] !== 0xff || buf[1] !== 0xd8 || buf[2] !== 0xff) return null;
      let i = 2;
      while (i + 9 < buf.length) {
        if (buf[i] !== 0xff) return null;
        const marker = buf[i + 1]; if (marker === 0xff) { i++; continue; }
        if (marker === 0xd8 || marker === 0x01 || (marker >= 0xd0 && marker <= 0xd7)) { i += 2; continue; }
        const len = b16(buf, i + 2); if (len < 2) return null;
        if (marker >= 0xc0 && marker <= 0xcf && ![0xc4, 0xc8, 0xcc].includes(marker)) return [b16(buf, i + 7), b16(buf, i + 5)];
        if (marker === 0xd9 || marker === 0xda) return null;
        i += 2 + len;
      }
      return null;
    }
    if (type === 'webp') {
      if (buf.length < 30 || latin(buf, 0, 4) !== 'RIFF' || latin(buf, 8, 12) !== 'WEBP' || u32(buf, 4) + 8 > buf.length) return null;
      const chunk = latin(buf, 12, 16), u24 = i => buf[i] | buf[i + 1] << 8 | buf[i + 2] << 16;
      if (chunk === 'VP8 ') { if (buf[23] !== 0x9d || buf[24] !== 0x01 || buf[25] !== 0x2a) return null; return [u16(buf, 26) & 0x3fff, u16(buf, 28) & 0x3fff]; }
      if (chunk === 'VP8L') { if (buf[20] !== 0x2f) return null; const b = u32(buf, 21); return [(b & 0x3fff) + 1, ((b >>> 14) & 0x3fff) + 1]; }
      if (chunk === 'VP8X') return [u24(24) + 1, u24(27) + 1];
      return null;
    }
    return null;
  }
  const extension = name => /\.([a-z0-9]+)$/i.exec(name)?.[1]?.toLowerCase();
  function checkFile(name, buf) {
    const lower = name.toLowerCase();
    if (name === 'mod.json') { if (buf.length > LIMITS.json) fail('TOO_LARGE', name); return 'manifest'; }
    if (CODE.test(name)) fail('CODE_NOT_ALLOWED', name);
    if (!name.includes('/') && DOCS.has(lower)) {
      if (buf.length > LIMITS.text || buf.includes(0)) fail('BAD_FILE', name);
      try { new TextDecoder('utf-8', { fatal: true }).decode(buf); } catch { fail('BAD_FILE', name); }
      return 'doc';
    }
    const ext = extension(name);
    if (!name.startsWith('assets/') || !Object.hasOwn(IMAGE, ext)) fail('FILE_NOT_ALLOWED', name);
    if (buf.length > LIMITS.image) fail('TOO_LARGE', name);
    const size = imageSize(buf, ext);
    if (!size || !(size[0] > 0 && size[1] > 0)) fail('BAD_IMAGE', name);
    if (size[0] > LIMITS.pixels || size[1] > LIMITS.pixels) fail('TOO_LARGE', 'image size: ' + name);
    return 'image';
  }
  // --- manifest --------------------------------------------------------------------------------
  const LIMIT_ENTRIES = { clubs: 5000, people: 60000, staff: 20000, leagues: 1000, stadiums: 5000 };
  const ENTRY_FIELDS = { clubs: { name: 100, short: 100, abbr: 8, crest: 0, stadium: 100, color: 0 }, people: { name: 100, short: 100 }, staff: { name: 100 }, leagues: { name: 100, short: 100, logo: 0 }, stadiums: { name: 100 } };
  const RTS = { factions: 200, units: 2000, buildings: 2000, abilities: 2000 };
  const RTS_GAMES = new Set(['world-of-realms', 'colliding-worlds']);
  function asset(v, files, used, where) {
    if (typeof v !== 'string' || !/^assets\/.+\.(?:png|webp|jpe?g)$/i.test(v)) fail('BAD_ASSET', where);
    checkPath(v); if (!files.has(v)) fail('MISSING_ASSET', v); used.add(v); return v;
  }
  function names(v, where) {
    if (!plain(v) || Object.keys(v).length > 16) fail('BAD_FIELD', where);
    for (const [l, n] of Object.entries(v)) if (!LOCALES.has(l) || !str(n, 100)) fail('BAD_FIELD', where + '.' + l);
    return { ...v };
  }
  function color(v, where) { if (typeof v !== 'string' || !/^#[0-9a-fA-F]{6}$/.test(v)) fail('BAD_FIELD', where); return v.toLowerCase(); }
  function num(v, min, max, where) { if (typeof v !== 'number' || !Number.isFinite(v) || v < min || v > max) fail('BAD_FIELD', where); return v; }
  function rtsRecord(kind, r, files, used, where) {
    if (!plain(r)) fail('BAD_FIELD', where);
    const allowed = { factions: ['id', 'name', 'names', 'basedOn', 'color', 'emblem', 'units', 'buildings', 'description'], units: ['id', 'name', 'names', 'faction', 'basedOn', 'stats', 'abilities', 'sprite', 'portrait', 'description'],
      buildings: ['id', 'name', 'names', 'faction', 'basedOn', 'stats', 'produces', 'sprite', 'description'], abilities: ['id', 'name', 'names', 'basedOn', 'params', 'icon', 'description'] }[kind];
    for (const k of Object.keys(r)) if (!allowed.includes(k)) fail('UNKNOWN_FIELD', where + '.' + k);
    const out = {};
    if (typeof r.id !== 'string' || !/^[a-z0-9][a-z0-9_-]{0,47}$/.test(r.id)) fail('BAD_FIELD', where + '.id'); out.id = r.id;
    if (!str(r.name, 80)) fail('BAD_FIELD', where + '.name'); out.name = r.name;
    if (r.names !== undefined) out.names = names(r.names, where + '.names');
    if (r.description !== undefined) { if (!str(r.description, 500)) fail('BAD_FIELD', where + '.description'); out.description = r.description; }
    for (const k of ['basedOn', 'faction']) if (r[k] !== undefined) { if (typeof r[k] !== 'string' || !/^[a-z0-9][a-z0-9_:-]{0,63}$/.test(r[k])) fail('BAD_FIELD', where + '.' + k); out[k] = r[k]; }
    if (r.color !== undefined) out.color = color(r.color, where + '.color');
    for (const k of ['emblem', 'portrait', 'icon']) if (r[k] !== undefined) out[k] = asset(r[k], files, used, where + '.' + k);
    for (const k of ['units', 'buildings', 'produces', 'abilities']) if (r[k] !== undefined) { if (!Array.isArray(r[k]) || r[k].length > 200 || !r[k].every(x => typeof x === 'string' && /^[a-z0-9][a-z0-9_:-]{0,63}$/.test(x))) fail('BAD_FIELD', where + '.' + k); out[k] = [...r[k]]; }
    if (r.sprite !== undefined) {
      const s = r.sprite; if (!plain(s)) fail('BAD_FIELD', where + '.sprite');
      for (const k of Object.keys(s)) if (!['image', 'frameWidth', 'frameHeight', 'frames', 'fps', 'anchorX', 'anchorY'].includes(k)) fail('UNKNOWN_FIELD', where + '.sprite.' + k);
      out.sprite = { image: asset(s.image, files, used, where + '.sprite.image'), frameWidth: num(s.frameWidth, 1, 1024, where + '.sprite.frameWidth'), frameHeight: num(s.frameHeight, 1, 1024, where + '.sprite.frameHeight'),
        frames: s.frames === undefined ? 1 : num(s.frames, 1, 256, where + '.sprite.frames'), fps: s.fps === undefined ? 8 : num(s.fps, 1, 60, where + '.sprite.fps'),
        anchorX: s.anchorX === undefined ? 0.5 : num(s.anchorX, 0, 1, where + '.sprite.anchorX'), anchorY: s.anchorY === undefined ? 1 : num(s.anchorY, 0, 1, where + '.sprite.anchorY') };
    }
    const block = (key, spec) => { if (r[key] === undefined) return; const v = r[key]; if (!plain(v)) fail('BAD_FIELD', where + '.' + key); const o = {};
      for (const [k, x] of Object.entries(v)) {
        if (k === 'cost') { if (!plain(x) || Object.keys(x).length > 8) fail('BAD_FIELD', where + '.' + key + '.cost'); o.cost = {}; for (const [res, n] of Object.entries(x)) { if (!/^[a-z][a-z0-9_-]{0,23}$/.test(res)) fail('BAD_FIELD', where + '.' + key + '.cost'); o.cost[res] = num(n, 0, 1e6, where + '.' + key + '.cost.' + res); } continue; }
        if (!Object.hasOwn(spec, k)) fail('UNKNOWN_FIELD', where + '.' + key + '.' + k); o[k] = num(x, spec[k][0], spec[k][1], where + '.' + key + '.' + k);
      } out[key] = o; };
    if (kind === 'units') block('stats', { hp: [1, 1e6], attack: [0, 1e5], armor: [0, 1e4], pierceArmor: [0, 1e4], speed: [0, 100], range: [0, 100], sight: [0, 100], buildTime: [0, 3600], population: [0, 100], attackSpeed: [0.05, 60] });
    if (kind === 'buildings') block('stats', { hp: [1, 1e7], armor: [0, 1e4], pierceArmor: [0, 1e4], buildTime: [0, 7200], sight: [0, 100], population: [0, 500] });
    if (kind === 'abilities') block('params', { cooldown: [0, 3600], range: [0, 100], damage: [-1e5, 1e5], radius: [0, 100], duration: [0, 3600], cost: [0, 1e5] });
    return out;
  }
  function gameContent(id, raw, files, used, perms) {
    const where = 'games.' + id; if (!plain(raw)) fail('BAD_FIELD', where);
    const known = ['minVersion', 'maxVersion', 'clubs', 'people', 'staff', 'leagues', 'stadiums', 'add', 'text', ...Object.keys(RTS)];
    for (const k of Object.keys(raw)) if (!known.includes(k)) fail('UNKNOWN_FIELD', where + '.' + k);
    // the strategy games take only the RTS sections and text (no clubs, people, …)
    if (RTS_GAMES.has(id)) for (const k of Object.keys(raw)) if (Object.hasOwn(LIMIT_ENTRIES, k) || k === 'add') fail('UNKNOWN_FIELD', where + '.' + k);
    const out = {};
    for (const k of ['minVersion', 'maxVersion']) if (raw[k] !== undefined && raw[k] !== null) { if (typeof raw[k] !== 'string' || !RELEASE.test(raw[k])) fail('BAD_FIELD', where + '.' + k); out[k] = raw[k]; }
    const need = p => { if (!perms.has(p)) fail('PERMISSION_MISSING', p + ' (' + where + ')'); };
    for (const section of Object.keys(LIMIT_ENTRIES)) {
      if (raw[section] === undefined) continue;
      const entries = raw[section]; if (!plain(entries) || Object.keys(entries).length > LIMIT_ENTRIES[section]) fail('BAD_FIELD', where + '.' + section);
      const o = {};
      for (const [key, rec] of Object.entries(entries)) {
        const w = where + '.' + section + '.' + key; if (!safeKey(key) || !plain(rec)) fail('BAD_FIELD', w);
        const r = {};
        for (const [f, v] of Object.entries(rec)) {
          if (f === 'names') { need('names'); r.names = names(v, w + '.names'); continue; }
          const spec = ENTRY_FIELDS[section]; if (!Object.hasOwn(spec, f)) fail('UNKNOWN_FIELD', w + '.' + f);
          if (f === 'crest' || f === 'logo') { need('images'); r[f] = asset(v, files, used, w + '.' + f); }
          else if (f === 'color') { need('names'); r.color = color(v, w + '.color'); }
          else { need('names'); if (!str(v, spec[f])) fail('BAD_FIELD', w + '.' + f); r[f] = v; }
        }
        if (Object.keys(r).length) o[key] = r;
      }
      out[section] = o;
    }
    if (raw.add !== undefined) {
      need('add'); const a = raw.add; if (!plain(a)) fail('BAD_FIELD', where + '.add'); out.add = {};
      for (const [k, list] of Object.entries(a)) {
        if (!['clubs', 'people'].includes(k) || !Array.isArray(list) || list.length > 500) fail('BAD_FIELD', where + '.add.' + k);
        out.add[k] = list.map((r, i) => { const w = where + '.add.' + k + '[' + i + ']'; if (!plain(r)) fail('BAD_FIELD', w); const o = {};
          for (const [f, v] of Object.entries(r)) {
            if (f === 'id') { if (typeof v !== 'string' || !/^[a-z0-9][a-z0-9_-]{0,47}$/.test(v)) fail('BAD_FIELD', w + '.id'); o.id = v; }
            else if (['name', 'short', 'nation', 'position', 'league', 'club'].includes(f)) { if (!str(v, f === 'name' ? 100 : 40)) fail('BAD_FIELD', w + '.' + f); o[f] = v; }
            else if (f === 'abbr') { if (!str(v, 8)) fail('BAD_FIELD', w + '.abbr'); o.abbr = v; }
            else if (f === 'color') o.color = color(v, w + '.color');
            else if (f === 'crest') { need('images'); o.crest = asset(v, files, used, w + '.crest'); }
            else if (f === 'names') o.names = names(v, w + '.names');
            else if (['rating', 'potential', 'age'].includes(f)) o[f] = num(v, 0, f === 'age' ? 60 : 100, w + '.' + f);
            else fail('UNKNOWN_FIELD', w + '.' + f);
          }
          if (!o.id || !o.name) fail('BAD_FIELD', w); return o; });
      }
    }
    if (raw.text !== undefined) {
      need('text'); const t = raw.text; if (!plain(t)) fail('BAD_FIELD', where + '.text'); out.text = {};
      for (const [l, table] of Object.entries(t)) {
        if (!LOCALES.has(l) || !plain(table) || Object.keys(table).length > 10000) fail('BAD_FIELD', where + '.text.' + l);
        const o = {}; for (const [from, to] of Object.entries(table)) { if (!safeKey(from) || from.length > 500 || !str(to, 500)) fail('BAD_FIELD', where + '.text.' + l); o[from] = to; }
        out.text[l] = o;
      }
    }
    for (const [kind, max] of Object.entries(RTS)) {
      if (raw[kind] === undefined) continue;
      need('rts-' + kind);
      if (!Array.isArray(raw[kind]) || raw[kind].length > max) fail('BAD_FIELD', where + '.' + kind);
      const ids = new Set();
      out[kind] = raw[kind].map((r, i) => { const v = rtsRecord(kind, r, files, used, where + '.' + kind + '[' + i + ']'); if (ids.has(v.id)) fail('BAD_FIELD', where + '.' + kind + ' duplicate ' + v.id); ids.add(v.id); return v; });
    }
    return out;
  }
  /** Check mod.json (bytes) against the files of the mod (anything with has(path)). Returns the normalised manifest;
   *  gameAssets lists, per game, only the images that game's content refers to. */
  function validateManifest(json, files) {
    let m;
    try { m = JSON.parse(new TextDecoder('utf-8', { fatal: true }).decode(json).replace(/^﻿/, '')); } catch { fail('BAD_MANIFEST', 'JSON'); }
    if (!plain(m)) fail('BAD_MANIFEST');
    const keys = ['format', 'schema', 'id', 'name', 'version', 'author', 'description', 'license', 'priority', 'permissions', 'games'];
    for (const k of Object.keys(m)) if (!keys.includes(k)) fail('UNKNOWN_FIELD', k);
    if (m.format !== 'lucid-mod') fail('BAD_MANIFEST', 'format');
    if (m.schema !== 1) fail('UNSUPPORTED_SCHEMA', String(m.schema));
    if (typeof m.id !== 'string' || !MOD_ID.test(m.id)) fail('BAD_FIELD', 'id');
    if (!str(m.name, 80)) fail('BAD_FIELD', 'name');
    if (typeof m.version !== 'string' || !VERSION.test(m.version)) fail('BAD_FIELD', 'version');
    if (!str(m.author, 80)) fail('BAD_FIELD', 'author');
    if (m.description !== undefined && !str(m.description, 500)) fail('BAD_FIELD', 'description');
    if (m.license !== undefined && !str(m.license, 80)) fail('BAD_FIELD', 'license');
    const priority = m.priority === undefined ? 0 : m.priority;
    if (!Number.isInteger(priority) || priority < -100 || priority > 100) fail('BAD_FIELD', 'priority');
    if (!Array.isArray(m.permissions) || !m.permissions.length || !m.permissions.every(p => PERMISSIONS.includes(p)) || new Set(m.permissions).size !== m.permissions.length) fail('BAD_FIELD', 'permissions');
    if (!plain(m.games) || !Object.keys(m.games).length || Object.keys(m.games).length > 11) fail('BAD_FIELD', 'games');
    const perms = new Set(m.permissions), all = new Set(), out = {}, gameAssets = {};
    for (const [id, raw] of Object.entries(m.games)) {
      if (!GAMES.includes(id)) fail('UNKNOWN_GAME', id);
      const used = new Set(); out[id] = gameContent(id, raw, files, used, perms); gameAssets[id] = [...used].sort(); for (const a of used) all.add(a);
    }
    return { format: 'lucid-mod', schema: 1, id: m.id, name: m.name, version: m.version, author: m.author, description: m.description || '', license: m.license || '', priority, permissions: [...m.permissions], games: out, assets: [...all].sort(), gameAssets };
  }
  /** Check a whole mod given as Map {path: Uint8Array}. */
  function validateFiles(files) {
    files = unwrap(files);
    if (files.size > LIMITS.entries) fail('TOO_MANY_FILES');
    let total = 0;
    for (const [name, buf] of files) { checkPath(name); checkFile(name, buf); if ((total += buf.length) > LIMITS.total) fail('TOO_LARGE', 'total'); }
    return { manifest: validateManifest(files.get('mod.json'), files), files, bytes: total };
  }
  const later = (a, b) => String(a).localeCompare(String(b), 'en', { numeric: true });
  function compatible(content, version) {
    if (!content) return false;
    if (content.minVersion && later(version, content.minVersion) < 0) return false;
    if (content.maxVersion && later(version, content.maxVersion) > 0) return false;
    return true;
  }
  /** The checks of one .zip (a File, Blob, ArrayBuffer or Uint8Array). Nothing is stored. */
  async function inspect(source) {
    if (source && typeof source.size === 'number' && source.size > LIMITS.archive) fail('TOO_LARGE', 'archive');
    const buf = source instanceof Uint8Array ? source : new Uint8Array(source instanceof ArrayBuffer ? source : await source.arrayBuffer());
    return validateFiles(await readZip(buf));
  }
  // --- this browser's mods (IndexedDB "lgp-mods") ---------------------------------------------
  //   mods   <id>            what the list shows: name, version, author, the games it has content for, size, when installed
  //   files  <id>/<path>     every file of the mod as it was in the zip (mod.json, documents, images)
  //   state  "state"         { rev, enabled: { <game>: [<id>...] } }; rev grows with every change (the worker's cache key)
  const DB = 'lgp-mods', FLAG = 'lgp.mods';
  const wrap = q => new Promise((res, rej) => { q.onsuccess = () => res(q.result); q.onerror = () => rej(q.error); });
  const done = t => new Promise((res, rej) => { t.oncomplete = () => res(); t.onerror = t.onabort = () => rej(t.error || new DOMException('aborted', 'AbortError')); });
  function open() {
    return new Promise((res, rej) => {
      const r = indexedDB.open(DB, 1);
      r.onupgradeneeded = () => { for (const s of ['mods', 'files', 'state']) if (!r.result.objectStoreNames.contains(s)) r.result.createObjectStore(s); };
      r.onsuccess = () => res(r.result); r.onerror = () => rej(r.error); r.onblocked = () => rej(Error('blocked'));
    });
  }
  async function use(stores, mode, fn) {
    const db = await open();
    try { const t = db.transaction(stores, mode), ended = done(t); let out; try { out = await fn(n => t.objectStore(n), t); } catch (e) { try { t.abort(); } catch {} await ended.catch(() => {}); throw e; } await ended; return out; }
    catch (e) { if (e?.name === 'QuotaExceededError') fail('NO_SPACE'); throw e; }
    finally { db.close(); }
  }
  const cleanState = s => {
    const enabled = {};
    if (plain(s?.enabled)) for (const g of GAMES) if (Array.isArray(s.enabled[g])) { const ids = [...new Set(s.enabled[g].filter(x => typeof x === 'string' && MOD_ID.test(x)))]; if (ids.length) enabled[g] = ids; }
    return { rev: Number.isSafeInteger(s?.rev) ? s.rev : 0, enabled };
  };
  const range = id => IDBKeyRange.bound(id + '/', id + '/￿');
  // A note for pages (localStorage; the worker cannot read it and does not need it): how many mods are installed and how
  // many are switched on per game. With it a game page that has no mods never opens the database or starts the worker.
  function note(rows, state) {
    try {
      if (typeof localStorage === 'undefined') return;
      const on = {}; for (const [g, ids] of Object.entries(state.enabled)) { const n = ids.filter(id => rows.some(r => r.id === id)).length; if (n) on[g] = n; }
      if (rows.length) localStorage.setItem(FLAG, JSON.stringify({ n: rows.length, on })); else localStorage.removeItem(FLAG);
    } catch {}
  }
  function hint() { try { const v = JSON.parse(localStorage.getItem(FLAG) || 'null'); return plain(v) && plain(v.on) ? v : null; } catch { return null; } }
  const order = (a, b) => (a.priority ?? 0) - (b.priority ?? 0) || String(a.installedAt).localeCompare(String(b.installedAt)) || a.id.localeCompare(b.id);
  /** The installed mods in load order (a later one wins), each with enabled: { <game>: true|false } for its games. */
  async function list() {
    const [rows, state] = await use(['mods', 'state'], 'readonly', async s => [await wrap(s('mods').getAll()), cleanState(await wrap(s('state').get('state')))]);
    rows.sort(order); note(rows, state);
    return rows.map(r => ({ ...r, enabled: Object.fromEntries(Object.keys(r.games).map(g => [g, !!state.enabled[g]?.includes(r.id)])) }));
  }
  /** Store a mod that inspect() accepted. It is installed switched off; a mod with the same id is replaced and keeps its switches. */
  async function install(checked) {
    const { manifest, files, bytes } = validateFiles(checked.files);      // checked again: only what passes is written
    try { const e = await navigator.storage?.estimate?.(); if (e?.quota && e.quota - (e.usage || 0) < bytes * 1.1 + 1048576) fail('NO_SPACE'); } catch (e) { if (e instanceof ModError) throw e; }
    const row = { id: manifest.id, name: manifest.name, version: manifest.version, author: manifest.author, description: manifest.description, license: manifest.license, priority: manifest.priority,
      permissions: manifest.permissions, files: files.size, bytes, installedAt: new Date().toISOString(),
      games: Object.fromEntries(Object.entries(manifest.games).map(([g, c]) => [g, { minVersion: c.minVersion || '', maxVersion: c.maxVersion || '', parts: Object.keys(c).filter(k => !['minVersion', 'maxVersion'].includes(k)) }])) };
    await use(['mods', 'files', 'state'], 'readwrite', async s => {
      const ids = await wrap(s('mods').getAllKeys());
      if (!ids.includes(row.id) && ids.length >= LIMITS.mods) fail('TOO_MANY_MODS');
      const old = await wrap(s('mods').get(row.id)); if (old?.installedAt) row.installedAt = old.installedAt;
      s('files').delete(range(row.id));
      for (const [name, buf] of files) s('files').put(buf.buffer.byteLength === buf.length ? buf.buffer : buf.slice().buffer, row.id + '/' + name);
      s('mods').put(row, row.id);
      const state = cleanState(await wrap(s('state').get('state')));
      for (const g of Object.keys(state.enabled)) if (!row.games[g]) state.enabled[g] = state.enabled[g].filter(x => x !== row.id);
      state.rev++; s('state').put(state, 'state');
    });
    try { navigator.storage?.persist?.().catch(() => {}); } catch {}
    await list();
    return { id: row.id, name: row.name, version: row.version };
  }
  async function setEnabled(id, game, on) {
    if (!MOD_ID.test(id) || !GAMES.includes(game)) fail('BAD_FIELD', 'id');
    await use(['mods', 'state'], 'readwrite', async s => {
      const row = await wrap(s('mods').get(id)), state = cleanState(await wrap(s('state').get('state')));
      state.enabled[game] = (state.enabled[game] || []).filter(x => x !== id);
      if (on) { if (!row?.games?.[game]) fail('NOT_FOR_GAME', game); state.enabled[game].push(id); }
      state.rev++; s('state').put(state, 'state');
    });
    await list();
  }
  async function remove(id) {
    if (!MOD_ID.test(id)) fail('BAD_FIELD', 'id');
    await use(['mods', 'files', 'state'], 'readwrite', async s => {
      s('files').delete(range(id)); s('mods').delete(id);
      const state = cleanState(await wrap(s('state').get('state')));
      for (const g of Object.keys(state.enabled)) state.enabled[g] = state.enabled[g].filter(x => x !== id);
      state.rev++; s('state').put(state, 'state');
    });
    return list();
  }
  /** Every file of an installed mod, as Map {path: Uint8Array}. */
  async function filesOf(id) {
    if (!MOD_ID.test(id)) fail('BAD_FIELD', 'id');
    return use(['files'], 'readonly', async s => {
      const out = new Map(), store = s('files'), [keys, values] = await Promise.all([wrap(store.getAllKeys(range(id))), wrap(store.getAll(range(id)))]);
      keys.forEach((k, i) => out.set(String(k).slice(id.length + 1), new Uint8Array(values[i])));
      return out;
    });
  }
  /** The mod as a .zip again (members stored, not compressed), checked once more on the way out. */
  async function exportZip(id) {
    const files = await filesOf(id); if (!files.size) fail('BAD_MOD', id);
    const { manifest } = validateFiles(files); if (manifest.id !== id) fail('ID_MISMATCH', manifest.id);
    const enc = new TextEncoder(), parts = [], central = []; let at = 0;
    const head = (sig, n) => { const b = new Uint8Array(n), v = new DataView(b.buffer); v.setUint32(0, sig, true); return [b, v]; };
    for (const [name, data] of [...files].sort((a, b) => a[0] === 'mod.json' ? -1 : b[0] === 'mod.json' ? 1 : a[0] < b[0] ? -1 : 1)) {
      const n = enc.encode(name), crc = crc32(data), [l, lv] = head(0x04034b50, 30), [c, cv] = head(0x02014b50, 46);
      lv.setUint16(4, 20, true); lv.setUint16(6, 0x0800, true); lv.setUint16(12, 0x21, true); lv.setUint32(14, crc, true); lv.setUint32(18, data.length, true); lv.setUint32(22, data.length, true); lv.setUint16(26, n.length, true);
      cv.setUint16(4, 20, true); cv.setUint16(6, 20, true); cv.setUint16(8, 0x0800, true); cv.setUint16(14, 0x21, true); cv.setUint32(16, crc, true); cv.setUint32(20, data.length, true); cv.setUint32(24, data.length, true); cv.setUint16(28, n.length, true); cv.setUint32(42, at, true);
      parts.push(l, n, data); central.push(c, n); at += 30 + n.length + data.length;
    }
    const size = central.reduce((a, b) => a + b.length, 0), [e, ev] = head(0x06054b50, 22);
    ev.setUint16(8, files.size, true); ev.setUint16(10, files.size, true); ev.setUint32(12, size, true); ev.setUint32(16, at, true);
    return { name: id + '-' + manifest.version + '.zip', blob: new Blob([...parts, ...central, e], { type: 'application/zip' }) };
  }
  // --- what a game gets ------------------------------------------------------------------------
  const info = new Map();
  /** { version, modApi } of the game as this site serves it (/play/<game>/manifest.json, written by build.py), or null. */
  async function gameInfo(game) {
    if (!GAMES.includes(game)) return null;
    const hit = info.get(game); if (hit && Date.now() - hit.at < 60000) return hit.value;
    let value = null;
    try { const r = await fetch('/play/' + game + '/manifest.json', { cache: 'no-cache' }); if (r.ok) { const m = await r.json(); if (m?.slug === game && typeof m.version === 'string') value = { version: m.version, modApi: m.modApi === 1 }; } } catch {}
    info.set(game, { at: Date.now(), value }); return value;
  }
  const revision = () => use(['state'], 'readonly', async s => cleanState(await wrap(s('state').get('state'))).rev);
  /**
   * The mods switched on for a game, checked again now, as the manifest the game reads (the desktop launcher's
   * mods.cjs prepare): { schema, game, gameVersion, mods: [{ id, version, name, author, permissions, content, assets }] }.
   * Image paths become /__lucid_mods/<id>/assets/...; assets lists only the images this game's content refers to.
   * null when the game has no mod API, or no mod is on, valid and made for this version.
   */
  async function active(game, given) {
    const g = given || await gameInfo(game); if (!g?.modApi) return null;
    const picked = await use(['mods', 'files', 'state'], 'readonly', async s => {
      const state = cleanState(await wrap(s('state').get('state'))), ids = state.enabled[game] || [], out = [];
      for (const id of ids) {
        const row = await wrap(s('mods').get(id)); if (!row) continue;
        const [json, keys] = await Promise.all([wrap(s('files').get(id + '/mod.json')), wrap(s('files').getAllKeys(range(id)))]);
        out.push({ row, json, names: new Set(keys.map(k => String(k).slice(id.length + 1))) });
      }
      return { rev: state.rev, out };
    });
    const mods = [];
    for (const { row, json, names: has } of picked.out.sort((a, b) => order(a.row, b.row))) {
      let manifest;
      try { if (!json) fail('NO_MANIFEST'); manifest = validateManifest(new Uint8Array(json), has); if (manifest.id !== row.id) fail('ID_MISMATCH', manifest.id); }
      catch (e) { console.warn('mod ' + row.id + ' is not used: ' + (e?.message || e)); continue; }
      const stock = manifest.games[game]; if (!compatible(stock, g.version)) continue;
      const content = structuredClone(stock); delete content.minVersion; delete content.maxVersion;
      const url = a => '/__lucid_mods/' + row.id + '/' + a;
      for (const section of ['clubs', 'leagues']) for (const rec of Object.values(content[section] || {})) { if (rec.crest) rec.crest = url(rec.crest); if (rec.logo) rec.logo = url(rec.logo); }
      for (const rec of content.add?.clubs || []) if (rec.crest) rec.crest = url(rec.crest);
      for (const kind of Object.keys(RTS)) for (const rec of content[kind] || []) { for (const k of ['emblem', 'portrait', 'icon']) if (rec[k]) rec[k] = url(rec[k]); if (rec.sprite) rec.sprite.image = url(rec.sprite.image); }
      mods.push({ id: row.id, version: manifest.version, name: manifest.name, author: manifest.author, permissions: manifest.permissions, content, assets: manifest.gameAssets[game].map(url) });
    }
    if (!mods.length) return null;
    return { schema: 1, game, gameVersion: g.version, mods, rev: picked.rev };
  }
  /** One image of a mod for the worker: the bytes and the content type, or null. The header is checked again as on import. */
  async function image(id, path) {
    const ext = extension(path); if (!MOD_ID.test(id) || !path.startsWith('assets/') || !Object.hasOwn(IMAGE, ext)) return null;
    try { checkPath(path); } catch { return null; }
    const got = await use(['files'], 'readonly', s => wrap(s('files').get(id + '/' + path))); if (!got) return null;
    const bytes = new Uint8Array(got); try { checkFile(path, bytes); } catch { return null; }
    return { bytes, type: IMAGE[ext] };
  }
  // --- the service worker ----------------------------------------------------------------------
  const WORKER = '/sw.js';
  /** Start the worker that answers the mods' addresses (pages only). Resolves true once this page is under it. */
  async function worker(wait = 4000) {
    const sw = G.navigator?.serviceWorker; if (!sw) return false;
    try {
      await sw.register(WORKER, { scope: '/', updateViaCache: 'none' });
      const ok = await Promise.race([sw.ready.then(() => true), new Promise(r => setTimeout(() => r(false), wait))]); if (!ok) return false;
      for (let i = 0; i < wait / 50 && !sw.controller; i++) await new Promise(r => setTimeout(r, 50));
      return !!sw.controller;
    } catch (e) { console.warn(e); return false; }
  }
  /** With no mod left the worker goes away again, so a browser without mods runs the site exactly as before. */
  async function retire() {
    try { for (const r of await G.navigator?.serviceWorker?.getRegistrations?.() || []) if (new URL(r.scope).pathname === '/' && (r.active || r.waiting || r.installing)?.scriptURL.endsWith(WORKER)) await r.unregister(); } catch (e) { console.warn(e); }
  }
  G.lgpMods = { GAMES, LIMITS, PERMISSIONS, IMAGE, ModError, readZip, validateFiles, validateManifest, imageSize, compatible, inspect, install, list, setEnabled, remove, filesOf, exportZip, gameInfo, active, image, revision, hint, worker, retire };
})();
