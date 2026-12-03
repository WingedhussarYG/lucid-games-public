// 이전 버전(비공개판) 세이브(.rsav)를 공개판 세이브로 옮긴다. 브라우저·데스크톱(Node) 공용, 가져오기 없는 단일 ESM.
// .rsav = gzip(gob(SaveMeta), gob(SaveGame)). gob 흐름을 그대로 읽어 바뀐 문자열·키만 고친 뒤 다시 쓴다.
// 변환표는 해시 키만 담는다: key = sha256("lucid-migrate/v1/world-of-realms/" + 종류 + "/" + 옛 값)[:20] → 공개판 값.
const PREFIX = 'lucid-migrate/v1/world-of-realms/';
const enc = new TextEncoder(), dec = new TextDecoder();

// ---- gob 읽기·쓰기 ----
class Reader {
  constructor(b) { this.b = b; this.p = 0; }
  byte() { if (this.p >= this.b.length) throw new Error('세이브가 잘렸습니다'); return this.b[this.p++]; }
  uint() {
    const c = this.byte(); if (c < 128) return c;
    const n = 256 - c; if (n > 8) throw new Error('세이브 형식 오류');
    let v = 0; for (let i = 0; i < n; i++) v = v * 256 + this.byte();
    return v;
  }
  int() { const u = this.uint(); return u % 2 ? -(u - 1) / 2 - 1 : u / 2; }
  bytes(n) { if (this.p + n > this.b.length) throw new Error('세이브가 잘렸습니다'); const s = this.b.subarray(this.p, this.p + n); this.p += n; return s; }
  skipUint() { const s = this.p; this.uint(); return this.b.subarray(s, this.p); }
}
class Writer {
  constructor() { this.parts = []; this.len = 0; }
  raw(b) { this.parts.push(b); this.len += b.length; }
  uint(v) {
    if (v < 128) return this.raw(Uint8Array.of(v));
    const out = []; while (v > 0) { out.unshift(v % 256); v = Math.floor(v / 256); }
    this.raw(Uint8Array.of(256 - out.length, ...out));
  }
  int(v) { this.uint(v < 0 ? (-v - 1) * 2 + 1 : v * 2); }
  done() { const o = new Uint8Array(this.len); let p = 0; for (const b of this.parts) { o.set(b, p); p += b.length; } return o; }
}

// gob 타입 정의(wireType) 읽기
function readWire(r) {
  const struct = handlers => { let f = -1; for (;;) { const d = r.uint(); if (!d) return; f += d; if (!handlers[f]) throw new Error('세이브 형식 오류'); handlers[f](); } };
  const t = {};
  const common = () => struct({0: () => { t.name = dec.decode(r.bytes(r.uint())); }, 1: () => { r.int(); }});
  struct({
    0: () => { t.kind = 'array'; struct({0: common, 1: () => { t.elem = r.int(); }, 2: () => { t.len = r.int(); }}); },
    1: () => { t.kind = 'slice'; struct({0: common, 1: () => { t.elem = r.int(); }}); },
    2: () => { t.kind = 'struct'; t.fields = []; struct({0: common, 1: () => {
      for (let n = r.uint(); n > 0; n--) { const fd = {}; struct({0: () => { fd.name = dec.decode(r.bytes(r.uint())); }, 1: () => { fd.id = r.int(); }}); t.fields.push(fd); }
    }}); },
    3: () => { t.kind = 'map'; struct({0: common, 1: () => { t.key = r.int(); }, 2: () => { t.elem = r.int(); }}); },
    4: () => { t.kind = 'opaque'; struct({0: common}); },
    5: () => { t.kind = 'opaque'; struct({0: common}); },
    6: () => { t.kind = 'opaque'; struct({0: common}); },
  });
  return t;
}

// 값: 숫자는 원래 바이트 그대로({raw}), 문자열은 바이트({s}), 구조체는 {t, f:[[번호, 값]]}
function readValue(r, id, types) {
  switch (id) {
    case 1: case 2: case 3: case 4: return {raw: r.skipUint()};
    case 7: { const s = r.p; r.uint(); r.uint(); return {raw: r.b.subarray(s, r.p)}; }
    case 5: case 6: return {s: r.bytes(r.uint())};
    case 8: throw new Error('지원하지 않는 세이브 값');
  }
  const t = types.get(id); if (!t) throw new Error('세이브 형식 오류');
  switch (t.kind) {
    case 'struct': { const f = []; let i = -1; for (;;) { const d = r.uint(); if (!d) break; i += d; if (!t.fields[i]) throw new Error('세이브 형식 오류'); f.push([i, readValue(r, t.fields[i].id, types)]); } return {t: id, f}; }
    case 'slice': case 'array': { const n = r.uint(), items = []; for (let k = 0; k < n; k++) items.push(readValue(r, t.elem, types)); return {items}; }
    case 'map': { const n = r.uint(), pairs = []; for (let k = 0; k < n; k++) pairs.push([readValue(r, t.key, types), readValue(r, t.elem, types)]); return {pairs}; }
    case 'opaque': return {s: r.bytes(r.uint())};
  }
  throw new Error('세이브 형식 오류');
}
function writeValue(w, v) {
  if (v.raw) return w.raw(v.raw);
  if (v.s) { w.uint(v.s.length); return w.raw(v.s); }
  if (v.f) { let last = -1; for (const [i, x] of v.f) { w.uint(i - last); last = i; writeValue(w, x); } return w.uint(0); }
  if (v.items) { w.uint(v.items.length); for (const x of v.items) writeValue(w, x); return; }
  if (v.pairs) { w.uint(v.pairs.length); for (const [k, x] of v.pairs) { writeValue(w, k); writeValue(w, x); } return; }
  throw new Error('세이브 형식 오류');
}

// gob 흐름 → 메시지 목록(타입 정의는 원래 바이트, 값은 트리)
export function decodeGob(bytes) {
  const r = new Reader(bytes), types = new Map(), msgs = [];
  while (r.p < bytes.length) {
    const n = r.uint(), body = new Reader(r.bytes(n)), id = body.int();
    if (id < 0) { types.set(-id, readWire(body)); msgs.push({raw: body.b}); continue; }
    const t = types.get(id);
    let single = false;
    if (!t || t.kind !== 'struct') { if (body.uint() !== 0) throw new Error('세이브 형식 오류'); single = true; }
    msgs.push({id, single, v: readValue(body, id, types)});
  }
  return {types, msgs};
}
export function encodeGob({msgs}) {
  const w = new Writer();
  for (const m of msgs) {
    if (m.raw) { w.uint(m.raw.length); w.raw(m.raw); continue; }
    const b = new Writer(); b.int(m.id); if (m.single) b.uint(0); writeValue(b, m.v);
    const body = b.done(); w.uint(body.length); w.raw(body);
  }
  return w.done();
}

// ---- 압축·base64 ----
async function pipe(bytes, stream) { return new Uint8Array(await new Response(new Blob([bytes]).stream().pipeThrough(stream)).arrayBuffer()); }
const gunzip = b => pipe(b, new DecompressionStream('gzip'));
const gzip = b => pipe(b, new CompressionStream('gzip'));
function fromB64(s) { const t = atob(s), o = new Uint8Array(t.length); for (let i = 0; i < t.length; i++) o[i] = t.charCodeAt(i); return o; }
function toB64(b) { let s = ''; for (let i = 0; i < b.length; i += 0x8000) s += String.fromCharCode.apply(null, b.subarray(i, i + 0x8000)); return btoa(s); }

// ---- 변환 ----
// 변환표는 플랫폼이 넘겨 주는 ctx.data 로만 읽는다(migrate/<이름>).
const TABLE = 'world-of-realms-v1.json';
async function loadTable(ctx) {
  if (typeof ctx.data !== 'function') throw new Error('변환 환경이 없습니다');
  const t = await ctx.data(TABLE);
  if (!t || t.v !== 1 || !t.keys || !Array.isArray(t.civs)) throw new Error('변환표를 읽지 못했습니다');
  return t;
}

// 구조체 필드 이름으로 읽기·쓰기
const field = (types, v, name) => { if (!v || !v.f) return undefined; const fs = types.get(v.t).fields; const e = v.f.find(([i]) => fs[i].name === name); return e && e[1]; };
const str = v => v && v.s ? dec.decode(v.s) : '';
const intOf = v => { const r = new Reader(v.raw); return r.int(); };
const intRaw = n => { const w = new Writer(); w.int(n); return w.done(); };

export async function convertSave(bytes, ctx, table) {
  const cache = new Map();
  const lookup = async (kind, old) => {
    if (!old) return undefined;
    const text = PREFIX + kind + '/' + old;
    if (!cache.has(text)) cache.set(text, table.keys[(await ctx.hash(text)).slice(0, 20)]);
    return cache.get(text);
  };
  let g;
  try { g = decodeGob(await gunzip(bytes)); } catch (e) { throw new Error('왕국의 세계 세이브가 아닙니다'); }
  const vals = g.msgs.filter(m => m.v);
  if (vals.length < 2) throw new Error('세이브 형식 오류');
  const {types} = g, meta = vals[0].v, sg = vals[1].v;
  const F = (v, n) => field(types, v, n);
  const civs = new Set(table.civs);
  let converted = 0, dropped = 0;
  const set = (v, s) => { v.s = enc.encode(s); converted++; };
  const conv = async (kind, v) => { if (!v || !v.s) return; const n = await lookup(kind, str(v)); if (n !== undefined) set(v, n); };

  // 판별: 공개판에 없는 문명 키가 표에 있어야 이전 버전 세이브
  const settings = F(sg, 'S');
  const civVals = [...(F(settings, 'Players')?.items || []).map(p => F(p, 'CivKey')), ...(F(sg, 'Players')?.items || []).map(p => F(p, 'CivKey'))].filter(Boolean);
  let priv = false;
  for (const v of civVals) if (!civs.has(str(v)) && await lookup('civ', str(v)) !== undefined) priv = true;
  if (!priv) return {bytes, converted: 0, dropped: 0, private: false};

  for (const v of civVals) {
    await conv('civ', v);
    if (!civs.has(str(v))) { v.s = enc.encode(table.civs[0]); dropped++; }
  }
  await conv('map', F(settings, 'MapType'));
  await conv('map', F(sg, 'MapKind'));
  const camp = F(settings, 'Campaign');
  if (camp) {
    const old = str(F(camp, 'Campaign')), title = F(camp, 'Title');
    await conv('campaign', F(camp, 'Campaign'));
    await conv('civ', F(camp, 'Civ'));
    if (title) { const n = await lookup('mission', old + '\x1f' + str(title)); if (n !== undefined) set(title, n); }
  }
  for (const p of F(sg, 'Players')?.items || []) {
    const tier = F(p, 'Tier');
    if (tier) {
      // 계열이 합쳐지면 높은 단계를 남긴다
      const out = new Map();
      for (const [k, x] of tier.pairs) {
        await conv('line', k);
        const key = str(k), prev = out.get(key);
        if (!prev || intOf(x) > intOf(prev[1])) out.set(key, [k, x]);
      }
      tier.pairs = [...out.values()];
    }
    const techs = F(p, 'Techs');
    if (techs) {
      const out = new Map();
      for (const [k, x] of techs.pairs) {
        let id = intOf(k);
        const n = await lookup('tech', String(id));
        if (n !== undefined) { id = Number(n); converted++; }
        const on = x.raw[0] !== 0, prev = out.get(id);
        if (!prev || (!prev.on && on)) out.set(id, {k: {raw: intRaw(id)}, x, on});
      }
      techs.pairs = [...out.values()].map(o => [o.k, o.x]);
    }
  }
  // 캠페인 이름표: 통째로(캠페인 번호 범위) → 아니면 "세력 이름 + 바뀐 건물 꼬리"로 나눠 바꾼다
  const ci = F(sg, 'CI') ? intOf(F(sg, 'CI')) : 0;
  const label = async s => {
    const whole = await lookup('label', ci + '\x1f' + s);
    if (whole !== undefined) return whole;
    for (let j = 1; j < s.length; j++) {
      const suf = await lookup('suffix', s.slice(j));
      if (suf !== undefined) { const head = s.slice(0, j); return (await lookup('label', ci + '\x1f' + head) ?? head) + suf; }
    }
    return undefined;
  };
  const convLabel = async v => { if (!v || !v.s) return; const n = await label(str(v)); if (n !== undefined) set(v, n); };
  for (const se of F(sg, 'Ents')?.items || []) {
    const e = F(se, 'E');
    for (const q of F(e, 'BQueue')?.items || []) await conv('line', F(q, 'Line'));
    await conv('unitname', F(e, 'CheatUnit'));
    await convLabel(F(e, 'Label'));
  }
  if (F(sg, 'HasCamp')) for (const p of F(sg, 'Players')?.items || []) await convLabel(F(p, 'Name'));
  // 진행 표식 이름("…:이름표")의 이름표 부분
  const flags = F(sg, 'Flags');
  if (flags) for (const [k] of flags.pairs) {
    const s = str(k), j = s.lastIndexOf(':');
    if (j >= 0) { const n = await label(s.slice(j + 1)); if (n !== undefined) set(k, s.slice(0, j + 1) + n); }
  }
  // 게임 안 알림 기록은 옛 이름을 담고 있어 비운다(진행에는 영향 없음)
  const fs = types.get(sg.t).fields;
  sg.f = sg.f.filter(([i]) => fs[i].name !== 'Msgs');

  // 저장 목록 표시 문자열
  await conv('map', F(meta, 'MapType'));
  await conv('civname', F(meta, 'Civ'));
  for (const v of F(meta, 'Players')?.items || []) {
    const s = str(v), j = s.lastIndexOf(' (');
    if (j >= 0 && s.endsWith(')')) {
      const head = s.slice(0, j), c = s.slice(j + 2, -1);
      const nh = F(sg, 'HasCamp') ? await label(head) : undefined, nc = await lookup('civname', c);
      if (nh !== undefined || nc !== undefined) set(v, (nh ?? head) + ' (' + (nc ?? c) + ')');
    }
  }
  const mc = F(meta, 'Campaign');
  if (mc) {
    const s = str(mc), j = s.indexOf(' — ');
    if (j >= 0) {
      const c = s.slice(0, j), t = s.slice(j + 3);
      const nc = await lookup('campaign', c), nt = await lookup('mission', c + '\x1f' + t);
      if (nc !== undefined || nt !== undefined) set(mc, (nc ?? c) + ' — ' + (nt ?? t));
    }
  }
  return {bytes: await gzip(encodeGob(g)), converted, dropped, private: true};
}

export async function migratePrivate(entry, ctx) {
  if (!entry || typeof entry.files !== 'object') throw new Error('가져올 세이브가 없습니다');
  if (!ctx || typeof ctx.hash !== 'function') throw new Error('변환 환경이 없습니다');
  const table = await loadTable(ctx);
  const files = {}; let dropped = 0;
  for (const [name, b64] of Object.entries(entry.files)) {
    if (!name.endsWith('.rsav') || /[\/\\]/.test(name)) { dropped++; continue; }
    const r = await convertSave(fromB64(b64), ctx, table);
    files[name] = toB64(r.bytes);
    dropped += r.dropped;
  }
  if (!Object.keys(files).length) throw new Error('가져올 세이브가 없습니다');
  return {files, dropped};
}
