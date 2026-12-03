// Regression check for the save converters that game modules ship (migrate-private.mjs and migrate/*.json):
// a portable module packed by tools/pack-game.py and a static module keep them; release.py accepts both;
// build.py serves them (/play/<id>/migrate-private.mjs, /play/<id>/app/migrate-private.mjs for static games);
// the desktop installer keeps them; and ctx.data('table.json') works on the web runtime and on the desktop.
//   node tests/migrate-hook.mjs [work folder]
// No browser is needed. The stand-in converters below only look up one hashed key in their table.
import fs from 'node:fs'; import path from 'node:path'; import os from 'node:os';
import { spawn, spawnSync } from 'node:child_process'; import { createHash } from 'node:crypto';
import { gzipSync, gunzipSync } from 'node:zlib'; import { createRequire } from 'node:module'; import { fileURLToPath } from 'node:url';
const web = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..'), top = path.resolve(web, '..');
const work = path.resolve(process.argv[2] || fs.mkdtempSync(path.join(os.tmpdir(), 'lgp-migrate-')));
const check = (ok, what) => { if (!ok) throw Error('FAILED: ' + what); console.log('ok   ' + what); };
const sha = t => createHash('sha256').update(t).digest('hex'), key = (game, kind, value) => sha('lucid-migrate/v1/' + game + '/' + kind + '/' + value).slice(0, 20);
const run = (cmd, args, cwd = web) => { const r = spawnSync(cmd, args, { cwd, encoding: 'utf8' }); if (r.status !== 0) throw Error(cmd + ' ' + args.join(' ') + ' failed:\n' + r.stdout + r.stderr); return r.stdout; };
const write = (file, text) => { fs.mkdirSync(path.dirname(file), { recursive: true }); fs.writeFileSync(file, text); };
const P = 'touchline-manager', S = 'colliding-worlds', VERSION = 'v0-public.migrate-test';
fs.rmSync(work, { recursive: true, force: true }); fs.mkdirSync(work, { recursive: true });
const mods = path.join(work, 'modules');

// stand-in converters: portable games return public payloads, static games return files
const portableHook = `export async function migratePrivate(entry, ctx) {
  const table = await ctx.data('table.json'), k = (await ctx.hash('lucid-migrate/v1/' + ctx.game + '/team/old-team')).slice(0, 20);
  return { payloads: entry.saves.map(e => ({ ...e.payload, team: table[k] })), dropped: 1 };
}\n`;
const staticHook = `export async function migratePrivate(entry, ctx) {
  const table = await ctx.data('table.json'), files = {};
  for (const [name, b64] of Object.entries(entry.files)) files[table[(await ctx.hash('lucid-migrate/v1/' + ctx.game + '/file/' + name)).slice(0, 20)] || name] = b64;
  return { files, dropped: 0 };
}\n`;
const portableTable = { [key(P, 'team', 'old-team')]: 'Public Team' }, staticTable = { [key(S, 'file', 'old.sav')]: 'new.sav' };

// 1. a portable build folder, packed by tools/pack-game.py
const build = path.join(work, 'portable-build');
write(path.join(build, 'config.json'), JSON.stringify({ slug: P, releaseTag: VERSION }));
for (const f of ['routes.mjs', 'save-import.mjs', 'server.mjs', 'storage.mjs']) write(path.join(build, f), 'export {};\n');
write(path.join(build, 'package.json'), '{"type":"module"}');
write(path.join(build, 'www/index.html'), '<!doctype html><html><head><script>/*PORTABLE_BOOT*/</script></head><body><script src="/_portable/game.js"></script></body></html>');
write(path.join(build, 'www/locales/en.json'), '{}');
write(path.join(build, 'migrations/0001.sql'), 'SELECT 1;');
write(path.join(build, 'migrate-private.mjs'), portableHook);
write(path.join(build, 'migrate/table.json'), JSON.stringify(portableTable));
write(path.join(build, 'notes.txt'), 'not part of a module');
run('python3', [path.join(top, 'tools/pack-game.py'), P, mods, '--build', build]);
const members = file => {
  const raw = gunzipSync(fs.readFileSync(file)), names = {}; let at = 0;
  for (;;) { const n = raw.readUInt32BE(at); at += 4; if (!n) break; const h = JSON.parse(raw.subarray(at, at + n)); at += n; names[h.path] = raw.subarray(at, at + h.size).toString(); at += h.size; }
  return names;
};
const portableFile = path.join(mods, `${P}-${VERSION}.lgm`), packed = members(portableFile);
check(packed['migrate-private.mjs'] === portableHook && packed['migrate/table.json'] === JSON.stringify(portableTable), 'pack-game.py keeps migrate-private.mjs and migrate/ in a portable module');
check(!('notes.txt' in packed) && 'www/index.html' in packed && 'migrations/0001.sql' in packed, 'pack-game.py still leaves out files that are not part of a module');

// 2. a static module (the realms and galactic packagers put everything of their web folder in it)
const staticFile = path.join(mods, `${S}-${VERSION}.lgm`), parts = [];
for (const [name, text] of Object.entries({ 'index.html': '<!doctype html><title>static</title>', 'migrate-private.mjs': staticHook, 'migrate/table.json': JSON.stringify(staticTable) })) {
  const body = Buffer.from(text), head = Buffer.from(JSON.stringify({ path: name, size: body.length })), n = Buffer.alloc(4); n.writeUInt32BE(head.length); parts.push(n, head, body);
}
parts.push(Buffer.alloc(4)); fs.writeFileSync(staticFile, gzipSync(Buffer.concat(parts)));

// 3. release.py reads both modules whole
run('python3', ['-c', 'import sys; sys.path.insert(0, sys.argv[1]); import release; from pathlib import Path\n' +
  'for f, k in ((sys.argv[2], "portable"), (sys.argv[3], "static")): release.check_module(Path(f), k)', path.join(top, 'tools'), portableFile, staticFile]);
check(true, 'release.py check_module accepts both modules');

// 4. the website: build.py with only these two games open, served by the local preview server
const dist = path.join(work, 'dist');
run('python3', ['build.py', '--modules', mods, '--open', P + ',' + S, '--out', dist]);
const served = { [`play/${P}/migrate-private.mjs`]: portableHook, [`play/${P}/migrate/table.json`]: JSON.stringify(portableTable),
  [`play/${S}/app/migrate-private.mjs`]: staticHook, [`play/${S}/app/migrate/table.json`]: JSON.stringify(staticTable) };
check(Object.entries(served).every(([f, text]) => fs.readFileSync(path.join(dist, 'assets', f), 'utf8') === text), 'build.py puts the converters and their data in the site');
const port = 18000 + Math.floor(Math.random() * 2000), origin = 'http://127.0.0.1:' + port;
const server = spawn(process.execPath, [path.join(web, 'tools/dev-server.mjs'), String(port), dist], { stdio: 'ignore' });
try {
  for (let i = 0; i < 50; i++) { try { await fetch(origin + '/'); break; } catch { await new Promise(r => setTimeout(r, 200)); } }
  const { migrationData, sha256hex } = await import(path.join(web, 'runtime/saves.mjs'));
  const load = async url => { const r = await fetch(url); check(r.ok && /javascript/.test(r.headers.get('content-type')), 'served as JavaScript: ' + new URL(url).pathname);
    return (await import('data:text/javascript,' + encodeURIComponent(await r.text()))).migratePrivate; };
  const save = { payload: { game: P, mode: 'player', slot: 1, title: 't', state: {} } };
  let hook = origin + `/play/${P}/migrate-private.mjs`, out = await (await load(hook))({ saves: [save] }, { origin: 'private-v1', game: P, mode: 'player', hash: sha256hex, data: migrationData(hook) });
  check(out.payloads[0].team === 'Public Team' && out.dropped === 1, 'web: portable converter reads its table with ctx.data');
  hook = origin + `/play/${S}/app/migrate-private.mjs`; out = await (await load(hook))({ files: { 'old.sav': 'eA==' } }, { origin: 'private-v1', game: S, hash: sha256hex, data: migrationData(hook) });
  check(out.files['new.sav'] === 'eA==', 'web: static converter reads its table with ctx.data');
  let refused = false; try { await migrationData(hook)('../index.json'); } catch { refused = true; }
  check(refused, 'web: ctx.data refuses names outside migrate/');
} finally { server.kill(); }

// 5. the desktop: install both modules as the launcher does, then run the converters the way saves.cjs does
const require = createRequire(import.meta.url), app = path.join(top, 'launcher-desktop/app');
const { install, ORIGIN } = require(path.join(app, 'modules.cjs')), { migrationHook } = require(path.join(app, 'saves.cjs'));
const base = path.join(work, 'desktop-modules');
for (const [id, file, kind, entry] of [[P, portableFile, 'portable', 'www/index.html'], [S, staticFile, 'static', 'index.html']]) {
  const bytes = fs.readFileSync(file), item = { edition: 'public', id, version: VERSION, kind, entry, bytes: bytes.length, sha256: sha(bytes), url: ORIGIN + '/test/' + path.basename(file) };
  await install(item, base, async () => new Response(bytes));
  const root = path.join(base, id, item.sha256);
  check(fs.readFileSync(path.join(root, 'migrate-private.mjs'), 'utf8') === (id === P ? portableHook : staticHook) && fs.existsSync(path.join(root, 'migrate/table.json')), 'desktop installer keeps the converter of ' + kind + ' modules');
  const { migratePrivate, ctx } = await migrationHook(root, id);
  const result = id === P ? await migratePrivate({ saves: [{ payload: { game: P, mode: 'player', slot: 1, state: {} } }] }, { ...ctx, mode: 'player' }) : await migratePrivate({ files: { 'old.sav': 'eA==' } }, ctx);
  check(id === P ? result.payloads[0].team === 'Public Team' : result.files['new.sav'] === 'eA==', 'desktop: ' + kind + ' converter reads its table with ctx.data');
  let refused = false; try { await ctx.data('../config.json'); } catch { refused = true; }
  check(refused, 'desktop: ctx.data refuses names outside migrate/');
}
await new Promise(r => setTimeout(r, 0));
if (!process.argv[2]) fs.rmSync(work, { recursive: true, force: true });
