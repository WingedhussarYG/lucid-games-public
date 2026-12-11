// User mods on the website (runtime/mods.js, sw.js, pages/home-mods.mjs) with Playwright Chromium.
//   node tests/mods.mjs <origin> <work folder> [part,part...] [dist folder]
// The site must have been built with touchline-manager, colliding-worlds and world-of-realms open. The mod used here is
// made in this file: fictional names and solid-colour pictures. Parts (all when none is named):
//   first     a browser without mods: no service worker, no mod addresses, the games run as before
//   reject    archives that must be refused (path escapes, code and markup files, sizes, zip bombs, encryption, zip64,
//             links, duplicates, trailing data, broken or dishonest mod.json): nothing is stored
//   flow      pick -> checks -> install (switched off) -> switch on -> Touchline Manager shows the names and the crest
//             -> reload, new tab and a restarted browser keep it -> switch off -> stock data and the game's notice
//             -> export as zip -> remove (the worker goes away again)
//   rts       Colliding Worlds and World of Realms read the mod through the worker (/api/mods) and show their badge
//   worker    the worker answers nothing else, only listed pictures, only for game pages; a new worker version takes
//             over without losing the mods (needs the dist folder: its sw.js is changed for a moment and put back)
import { createRequire } from 'node:module';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import zlib from 'node:zlib';
import { createHash } from 'node:crypto';
const { chromium } = createRequire(process.env.PLAYWRIGHT_REQUIRE || import.meta.url)('playwright');
const origin = process.argv[2] || 'http://127.0.0.1:8788', work = path.resolve(process.argv[3] || '.'), dist = process.argv[5] ? path.resolve(process.argv[5]) : '';
const parts = (process.argv[4] || '').split(',').filter(Boolean), want = p => !parts.length || parts.includes(p);
const check = (ok, what) => { if (!ok) throw Error('FAILED: ' + what); console.log('ok   ' + what); };
fs.mkdirSync(work, { recursive: true });
// ---------- a zip writer that can also write the broken archives, and a solid-colour PNG
const table = new Int32Array(256).map((_, n) => { let c = n; for (let k = 0; k < 8; k++) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1; return c; });
const crc32 = buf => { let c = -1; for (const b of buf) c = table[(c ^ b) & 0xff] ^ (c >>> 8); return (c ^ -1) >>> 0; };
function png(w, h, [r, g, b]) {
  const chunk = (type, data) => { const body = Buffer.concat([Buffer.from(type, 'latin1'), data]), out = Buffer.alloc(body.length + 8); out.writeUInt32BE(data.length, 0); body.copy(out, 4); out.writeUInt32BE(crc32(body), body.length + 4); return out; };
  const head = Buffer.alloc(13); head.writeUInt32BE(w, 0); head.writeUInt32BE(h, 4); head[8] = 8; head[9] = 2;
  const row = Buffer.concat([Buffer.from([0]), Buffer.alloc(w * 3).map((_, i) => [r, g, b][i % 3])]);
  return Buffer.concat([Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]), chunk('IHDR', head), chunk('IDAT', zlib.deflateSync(Buffer.concat(Array(h).fill(row)))), chunk('IEND', Buffer.alloc(0))]);
}
// entries: [name, data, { deflate, flags, mode (unix file mode), usize (a declared size that lies) }]
function zip(entries, { tail = Buffer.alloc(0), zip64 = false } = {}) {
  const parts = [], central = []; let at = 0;
  for (const [name, data, o = {}] of entries) {
    const raw = Buffer.from(name), body = o.deflate ? zlib.deflateRawSync(data, { level: 9 }) : data, crc = crc32(data), usize = o.usize ?? data.length;
    const l = Buffer.alloc(30); l.writeUInt32LE(0x04034b50, 0); l.writeUInt16LE(20, 4); l.writeUInt16LE(o.flags || 0, 6); l.writeUInt16LE(o.deflate ? 8 : 0, 8); l.writeUInt16LE(0x21, 12);
    l.writeUInt32LE(crc, 14); l.writeUInt32LE(body.length, 18); l.writeUInt32LE(usize, 22); l.writeUInt16LE(raw.length, 26);
    const c = Buffer.alloc(46); c.writeUInt32LE(0x02014b50, 0); c.writeUInt16LE(o.mode ? 0x0314 : 20, 4); c.writeUInt16LE(20, 6); c.writeUInt16LE(o.flags || 0, 8); c.writeUInt16LE(o.deflate ? 8 : 0, 10); c.writeUInt16LE(0x21, 14);
    c.writeUInt32LE(crc, 16); c.writeUInt32LE(body.length, 20); c.writeUInt32LE(usize, 24); c.writeUInt16LE(raw.length, 28); c.writeUInt32LE(((o.mode || 0) << 16) >>> 0, 38); c.writeUInt32LE(at, 42);
    parts.push(l, raw, body); central.push(c, raw); at += 30 + raw.length + body.length;
  }
  const dir = Buffer.concat(central), end = Buffer.alloc(22); end.writeUInt32LE(0x06054b50, 0); end.writeUInt16LE(entries.length, 8); end.writeUInt16LE(entries.length, 10); end.writeUInt32LE(dir.length, 12); end.writeUInt32LE(at, 16);
  const locator = Buffer.alloc(zip64 ? 20 : 0); if (zip64) locator.writeUInt32LE(0x07064b50, 0);     // the zip64 locator sits right before the end record
  return Buffer.concat([...parts, dir, locator, end, tail]);
}
// ---------- the test mod: fictional names, pictures drawn above
const MOD = 'sample-web-mod', CLUB = 'Placeholder Athletic', STOCK = '이즐링턴 나침반';   // club 359: the default job of a new career
const manifest = () => ({
  format: 'lucid-mod', schema: 1, id: MOD, name: 'Sample Web Mod', version: '1.0.0', author: 'Sample Author', description: 'Fictional example for the website mod tests.', license: 'CC0-1.0',
  permissions: ['names', 'images', 'rts-factions'],
  games: {
    'touchline-manager': { minVersion: 'v55-public.19',
      clubs: { '349': { name: 'Samplewick Rovers', short: 'Samplewick', abbr: 'SWR', crest: 'assets/crests/samplewick.png', color: '#2ea05a', stadium: 'Sample Park' }, '359': { name: CLUB, short: 'Placeholder', abbr: 'PLA', crest: 'assets/crests/placeholder.png' } },
      people: { pye9hb: { name: 'Alex Placeholder', short: 'A. Placeholder' } } },
    'colliding-worlds': { minVersion: '2.5.2-public.12', factions: [{ id: 'sample-league', name: 'Sample League', names: { ko: '샘플 연맹' }, basedOn: 'sf_empire', emblem: 'assets/factions/sample-league.png', description: 'A fictional faction.' }] },
    'world-of-realms': { minVersion: '6.0.2-public.10', factions: [{ id: 'sample-order', name: 'Sample Order', names: { ko: '샘플 기사단' }, basedOn: 'francia', emblem: 'assets/factions/sample-order.png' }] },
    'chronica-divina': { text: { ko: { '샘플 원문': '샘플 번역' } } },      // a game without a mod API: listed, cannot be switched on
    'pit-manager': { minVersion: 'v9999-public.1', clubs: { x1: { name: 'Sample Racing' } } },   // made for a later version
  },
});
const pictures = () => [['assets/crests/samplewick.png', png(64, 64, [46, 160, 90]), { deflate: true }], ['assets/crests/placeholder.png', png(64, 64, [200, 80, 40])],
  ['assets/factions/sample-league.png', png(96, 96, [90, 60, 200]), { deflate: true }], ['assets/factions/sample-order.png', png(96, 96, [220, 180, 40])]];
const json = m => Buffer.from(JSON.stringify(m, null, 1));
const good = (change = m => m) => { const m = manifest(); m.permissions.push('text'); return zip([['mod.json', json(change(m)), { deflate: true }], ['README.txt', Buffer.from('Fictional sample mod. CC0.\n')], ...pictures()]); };
const goodFile = path.join(work, MOD + '-1.0.0.zip'); fs.writeFileSync(goodFile, good());
const small = (extra, change = m => m) => zip([['mod.json', json(change({ ...manifest(), games: { 'touchline-manager': { clubs: { '349': { name: 'Samplewick Rovers' } } } }, permissions: ['names', 'images'] }))], ...extra]);
const pic = png(8, 8, [1, 2, 3]);
// what must be refused, with the reason code of docs/MODDING.md section 5
const BAD = [
  ['not a zip at all', Buffer.from('<!doctype html><script>alert(1)</script>'.repeat(4)), 'NOT_ZIP'],
  ['path escape ../', small([['../evil.png', pic]]), 'BAD_PATH'],
  ['path escape inside assets', small([['assets/../../evil.png', pic]]), 'BAD_PATH'],
  ['absolute path', small([['/etc/evil.png', pic]]), 'BAD_PATH'],
  ['backslash path', small([['assets\\..\\evil.png', pic]]), 'BAD_PATH'],
  ['drive letter', small([['C:/evil.png', pic]]), 'BAD_PATH'],
  ['.js file', small([['assets/run.js', Buffer.from('alert(1)')]]), 'CODE_NOT_ALLOWED'],
  ['.mjs file at the top', small([['boot.mjs', Buffer.from('export default 1')]]), 'CODE_NOT_ALLOWED'],
  ['.html file', small([['assets/page.html', Buffer.from('<script>alert(1)</script>')]]), 'CODE_NOT_ALLOWED'],
  ['.svg file', small([['assets/crest.svg', Buffer.from('<svg xmlns="http://www.w3.org/2000/svg" onload="alert(1)"/>')]]), 'CODE_NOT_ALLOWED'],
  ['.css file', small([['assets/x.css', Buffer.from('*{}')]]), 'CODE_NOT_ALLOWED'],
  ['.wasm file', small([['assets/x.wasm', Buffer.from([0, 97, 115, 109])]]), 'CODE_NOT_ALLOWED'],
  ['a zip inside', small([['assets/more.zip', zip([])]]), 'CODE_NOT_ALLOWED'],
  ['a file of another kind', small([['assets/notes.gif', Buffer.from('GIF89a')]]), 'FILE_NOT_ALLOWED'],
  ['a picture outside assets', small([['crest.png', pic]]), 'FILE_NOT_ALLOWED'],
  ['markup named .png', small([['assets/fake.png', Buffer.from('<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>')]]), 'BAD_IMAGE'],
  ['a script with a PNG name and a JPEG start', small([['assets/fake.jpg', Buffer.from('\xff\xd8\xff<script>alert(1)</script>', 'latin1')]]), 'BAD_IMAGE'],
  ['picture over 4 MB', small([['assets/big.png', Buffer.concat([png(8, 8, [0, 0, 0]), Buffer.alloc(4 * 1024 * 1024)])]]), 'TOO_LARGE'],
  ['picture over 4096 pixels', small([['assets/wide.png', (() => { const b = Buffer.from(pic); b.writeUInt32BE(5000, 16); return b; })()]]), 'TOO_LARGE'],
  ['file over 8 MB', small([['README.txt', Buffer.alloc(8 * 1024 * 1024 + 1, 0x41)]]), 'TOO_LARGE'],
  ['zip bomb: 7.9 MB of zeros in a few KB', small([['assets/bomb.png', Buffer.alloc(7.9 * 1024 * 1024 | 0), { deflate: true }]]), 'TOO_LARGE'],
  ['zip bomb: a member larger than it declares', small([['assets/liar.png', Buffer.alloc(6 * 1024 * 1024), { deflate: true, usize: 900 }]]), 'TOO_LARGE'],
  ['too many members', zip(Array.from({ length: 2001 }, (_, i) => ['assets/p' + i + '.png', pic])), 'TOO_MANY_FILES'],
  ['encrypted member', small([['assets/a.png', pic, { flags: 1 }]]), 'UNSUPPORTED_ZIP'],
  ['zip64 archive', zip([['mod.json', json(manifest())]], { zip64: true }), 'UNSUPPORTED_ZIP'],
  ['symbolic link', small([['assets/link.png', Buffer.from('/etc/passwd'), { mode: 0o120777 }]]), 'LINK_NOT_ALLOWED'],
  ['two names that differ in case only', small([['assets/A.png', pic], ['assets/a.png', pic]]), 'DUPLICATE_FILE'],
  ['data after the archive', zip([['mod.json', json(manifest())]], { tail: Buffer.from('<script>alert(1)</script>') }), 'NOT_ZIP'],
  ['no mod.json', zip([['assets/a.png', pic], ['README.txt', Buffer.from('x')]]), 'NO_MANIFEST'],
  ['mod.json that is not JSON', zip([['mod.json', Buffer.from('{"format":"lucid-mod",')]]), 'BAD_MANIFEST'],
  ['mod.json of another format', small([], m => ({ ...m, format: 'other' })), 'BAD_MANIFEST'],
  ['schema 2', small([], m => ({ ...m, schema: 2 })), 'UNSUPPORTED_SCHEMA'],
  ['an unknown key (scripts)', small([], m => ({ ...m, scripts: ['run.js'] })), 'UNKNOWN_FIELD'],
  ['markup in a name', small([], m => ({ ...m, name: '<img src=x onerror=alert(1)>' })), 'BAD_FIELD'],
  ['markup in a club name', small([], m => { m.games['touchline-manager'].clubs['349'].name = 'A<script>'; return m; }), 'BAD_FIELD'],
  ['a __proto__ key', zip([['mod.json', Buffer.from(JSON.stringify(manifest()).replace('"349"', '"__proto__"'))], ...pictures()]), 'BAD_FIELD'],
  ['a picture address outside the mod', small([], m => { m.games['touchline-manager'].clubs['349'].crest = 'https://example.com/x.png'; return m; }), 'BAD_ASSET'],
  ['a script as a crest', small([['assets/a.png', pic]], m => { m.games['touchline-manager'].clubs['349'].crest = 'assets/a.js'; return m; }), 'BAD_ASSET'],
  ['a picture that is not in the zip', small([], m => { m.games['touchline-manager'].clubs['349'].crest = 'assets/missing.png'; return m; }), 'MISSING_ASSET'],
  ['content without its permission', small([], m => ({ ...m, permissions: ['images'] })), 'PERMISSION_MISSING'],
  ['a game that does not exist', small([], m => { m.games['other-game'] = {}; return m; }), 'UNKNOWN_GAME'],
  ['sports sections for a strategy game', small([], m => { m.games['colliding-worlds'] = { clubs: {} }; return m; }), 'UNKNOWN_FIELD'],
];
// ---------- the browser
const profile = fs.mkdtempSync(path.join(os.tmpdir(), 'lgp-mods-'));
const launch = () => chromium.launchPersistentContext(profile, { locale: 'ko-KR', viewport: { width: 1280, height: 900 }, acceptDownloads: true, args: ['--use-gl=swiftshader', '--enable-unsafe-swiftshader', '--ignore-gpu-blocklist'] });
const errors = [];
const watch = page => { page.on('pageerror', e => errors.push(String(e).slice(0, 300))); return page; };
const home = async page => { await page.goto(origin + '/'); await page.waitForSelector('#mods[data-ready="1"]'); await page.waitForSelector('#saves[data-ready="1"]'); return page; };
const workers = page => page.evaluate(async () => (await navigator.serviceWorker.getRegistrations()).map(r => (r.active || r.waiting || r.installing)?.scriptURL));
const stored = page => page.evaluate(async () => { const M = window.lgpMods, rows = await M.list(); return { rows: rows.map(r => [r.id, r.version, r.enabled]), note: localStorage.getItem('lgp.mods') }; });
const gameFrame = page => page.frames().find(f => f !== page.mainFrame() && /\/play\/[a-z-]+\/(frame|app)\/(\?|$)/.test(f.url()));
const inner = page => page.frames().find(f => /\/app\/game\/(index\.html)?(\?|$)/.test(f.url()));
const status = page => page.locator('#mod-status');
async function pick(page, file) { await page.setInputFiles('#mod-file', file); }
async function openGame(page, slug) {
  await page.goto(origin + '/play/' + slug + '/');
  await page.waitForFunction(() => document.getElementById('lgp-status')?.dataset.state === 'stSaved', null, { timeout: 120000 });
  await page.evaluate(() => document.getElementById('lgp-notice-close')?.click());
}
const badge = page => page.evaluate(() => { const b = document.getElementById('lgp-mods'); return b.hidden ? '' : b.dataset.state + ':' + b.dataset.count; });
const picture = (frame, src) => frame.evaluate(src => new Promise(r => { const i = new Image(); i.onload = () => r(i.naturalWidth); i.onerror = () => r(0); i.src = src; }), src);
const switchMod = async (page, game, on) => { const box = page.locator(`#mod-list li[data-mod="${MOD}"] input[data-game="${game}"]`); on ? await box.check() : await box.uncheck(); await page.waitForFunction(() => /다음에 시작/.test(document.getElementById('mod-status').textContent)); };
// purple of the strategy games' "modded" badge (bottom left of the menu), counted in a screenshot of that corner
async function purple(page) {
  const box = await page.locator('#lgp-game').boundingBox(), shot = (await page.screenshot({ clip: { x: box.x, y: box.y + box.height - 60, width: 320, height: 60 } })).toString('base64');
  return page.evaluate(async src => { const b = await createImageBitmap(await (await fetch('data:image/png;base64,' + src)).blob()), c = new OffscreenCanvas(b.width, b.height), x = c.getContext('2d'); x.drawImage(b, 0, 0); const d = x.getImageData(0, 0, b.width, b.height).data; let n = 0; for (let i = 0; i < d.length; i += 4) if (Math.abs(d[i] - 70) < 18 && Math.abs(d[i + 1] - 40) < 18 && Math.abs(d[i + 2] - 110) < 22) n++; return n; }, shot);
}
const engine = page => page.waitForFunction(() => document.getElementById('lgp-game')?.contentDocument?.documentElement?.dataset.engine === 'ready', null, { timeout: 240000 }).then(() => page.waitForTimeout(5000));

let ctx = await launch();
try {
  let page = watch(ctx.pages()[0] || await ctx.newPage());
  page.on('dialog', d => d.accept());
  if (want('first')) {
    await home(page);
    check((await workers(page)).length === 0, 'first visit: no service worker is registered');
    check(await page.locator('#mod-list li.none').count() === 1 && await page.locator('#mod-list li[data-mod]').count() === 0, 'first visit: the Mods panel is there and empty');
    check(await page.evaluate(() => localStorage.getItem('lgp.mods')) === null, 'first visit: no note about mods');
    check((await page.evaluate(async () => [(await fetch('/api/mods')).status, (await fetch('/__lucid_mods/x-y-z/assets/a.png')).status])).join() === '404,404', 'first visit: /api/mods and /__lucid_mods/ do not exist');
    await openGame(page, 'touchline-manager'); await page.waitForTimeout(3000);
    check(await badge(page) === '' && (await workers(page)).length === 0, 'a game without mods: no badge, still no service worker');
    check(await gameFrame(page).evaluate(() => !('mods' in window.__PORTABLE__) && !document.getElementById('lucid-mods-badge')), 'a game without mods: nothing is handed to it');
    check(await page.evaluate(() => !window.lgpMods), 'a game without mods: the play page does not even load the mod code');
  }
  if (want('reject')) {
    await home(page);
    for (const [what, bytes, code] of BAD) {
      const file = path.join(work, 'bad.zip'); fs.writeFileSync(file, bytes);
      await page.evaluate(() => { const s = document.getElementById('mod-status'); s.textContent = ''; delete s.dataset.code; });
      await pick(page, file);
      await page.waitForFunction(() => document.getElementById('mod-status').dataset.code || !document.getElementById('mod-review').hidden, null, { timeout: 60000 });
      const got = await page.evaluate(() => ({ code: document.getElementById('mod-status').dataset.code || '', review: !document.getElementById('mod-review').hidden, text: document.getElementById('mod-status').textContent }));
      check(got.code === code && !got.review && got.text.includes('[' + code), 'refused: ' + what + ' -> ' + code + (got.code !== code ? ' (got ' + (got.code || 'accepted') + ': ' + got.text + ')' : ''));
      fs.rmSync(file);
    }
    // an archive over 50 MB is refused before it is read
    const huge = path.join(work, 'huge.zip'); fs.writeFileSync(huge, Buffer.alloc(50 * 1024 * 1024 + 1024)); await page.evaluate(() => { delete document.getElementById('mod-status').dataset.code; });
    await pick(page, huge); await page.waitForFunction(() => document.getElementById('mod-status').dataset.code); fs.rmSync(huge);
    check(await page.evaluate(() => document.getElementById('mod-status').dataset.code) === 'TOO_LARGE', 'refused: archive over 50 MB -> TOO_LARGE');
    const s = await stored(page);
    check(s.rows.length === 0 && s.note === null && (await workers(page)).length === 0, 'after ' + (BAD.length + 1) + ' refused archives: nothing stored, no service worker');
    check(await page.locator('#mod-status').evaluate(n => !n.querySelector('*')), 'the reason is shown as text only');
  }
  if (want('flow')) {
    await home(page);
    await pick(page, goodFile); await page.waitForSelector('#mod-review:not([hidden])');
    const facts = await page.locator('#mod-review-facts').innerText();
    check(/Sample Web Mod 1\.0\.0/.test(facts) && /Sample Author/.test(facts) && /터치라인 매니저/.test(facts) && /충돌하는 세계/.test(facts) && /진영/.test(facts), 'the checks pass and the panel says what the mod is and changes');
    check((await stored(page)).rows.length === 0, 'nothing is stored before "Install in this browser"');
    await page.click('#mod-cancel'); check(await page.locator('#mod-review').isHidden() && (await stored(page)).rows.length === 0, 'cancel: nothing stored');
    await pick(page, goodFile); await page.waitForSelector('#mod-review:not([hidden])'); await page.click('#mod-install');
    await page.waitForSelector(`#mod-list li[data-mod="${MOD}"]`); await page.waitForFunction(() => /설치했습니다/.test(document.getElementById('mod-status').textContent));
    let s = await stored(page);
    check(s.rows.length === 1 && Object.values(s.rows[0][2]).every(v => v === false) && JSON.parse(s.note).n === 1 && !Object.keys(JSON.parse(s.note).on).length, 'installed, switched off for every game');
    // the panel starts the registration without waiting for it (the play page waits), and a worker between installed and active
    // is listed without a script for a moment: give a busy machine a few seconds
    for (let i = 0; i < 40 && (await workers(page)).join() !== origin + '/sw.js'; i++) await page.waitForTimeout(250);
    check((await workers(page)).join() === origin + '/sw.js', 'the service worker is registered with the first mod');
    check(await page.locator('#mod-list span.off[data-game="chronica-divina"]').count() === 1 && await page.locator('#mod-list span.off[data-game="pit-manager"]').count() === 1 && await page.locator('#mod-list input[data-game]').count() === 3,
      'a game without a mod API and a mod made for another version cannot be switched on');
    await page.locator('#mods').screenshot({ path: path.join(work, 'mods-1-installed.png') });
    // switched off: the game is as before
    await openGame(page, 'touchline-manager'); await page.waitForTimeout(2500);
    check(await badge(page) === '' && await gameFrame(page).evaluate(() => !('mods' in window.__PORTABLE__)), 'installed but switched off: the game gets nothing');
    // switched on
    await home(page); await switchMod(page, 'touchline-manager', true);
    check((await stored(page)).rows[0][2]['touchline-manager'] === true, 'switched on for Touchline Manager');
    await openGame(page, 'touchline-manager');
    check(await badge(page) === 'modsBadge:1', 'the bar above the game says that one mod is in use');
    let frame = gameFrame(page);
    await frame.waitForSelector('#lucid-mods-badge', { timeout: 60000 });
    const boot = await frame.evaluate(() => window.__PORTABLE__.mods);
    check(boot.schema === 1 && boot.game === 'touchline-manager' && boot.mods.length === 1 && boot.mods[0].content.clubs['359'].crest === '/__lucid_mods/' + MOD + '/assets/crests/placeholder.png', 'the game has the manifest (window.__PORTABLE__.mods)');
    check(boot.mods[0].assets.length === 2 && boot.mods[0].assets.every(a => a.includes('/assets/crests/')), 'the manifest lists only the pictures this game refers to, not those of the other games');
    await frame.getByRole('button', { name: /SLOT 01/ }).click();
    await frame.getByRole('button', { name: /감독으로 부임하기|Take the job|Become manager/ }).click();
    await frame.getByText(CLUB).first().waitFor({ timeout: 120000 });
    await frame.waitForFunction(src => [...document.images].some(i => i.getAttribute('src') === src && i.naturalWidth === 64), '/__lucid_mods/' + MOD + '/assets/crests/placeholder.png', { timeout: 60000 });
    check(!(await frame.locator('body').innerText()).includes(STOCK), 'Touchline Manager: the club has the mod\'s name and its crest is drawn');
    await page.waitForFunction(() => document.getElementById('lgp-status')?.dataset.state === 'stSaved'); await page.waitForTimeout(2500);
    await page.screenshot({ path: path.join(work, 'mods-2-touchline.png') });
    check(await picture(frame, '/__lucid_mods/' + MOD + '/assets/crests/samplewick.png') === 64, 'a listed picture loads in the game');
    check(await picture(frame, '/__lucid_mods/' + MOD + '/assets/factions/sample-order.png') === 0, 'a picture of the same mod that belongs to another game does not');
    check(await picture(frame, '/__lucid_mods/' + MOD + '/mod.json') === 0 && await picture(frame, '/__lucid_mods/' + MOD + '/README.txt') === 0, 'mod.json and the documents are not served');
    // reload, a new tab, a restarted browser
    await page.reload(); await page.waitForFunction(() => document.getElementById('lgp-status')?.dataset.state === 'stSaved', null, { timeout: 120000 });
    await gameFrame(page).getByText(CLUB).first().waitFor({ timeout: 120000 });
    check(await badge(page) === 'modsBadge:1', 'after a reload: still modded');
    const tab = watch(await ctx.newPage()); await home(tab);
    check((await stored(tab)).rows[0][2]['touchline-manager'] === true && await tab.locator(`#mod-list input[data-game="touchline-manager"]`).isChecked(), 'a new tab shows the same mods');
    await tab.close(); await page.goto(origin + '/'); await ctx.close();
    ctx = await launch(); page = watch(ctx.pages()[0] || await ctx.newPage()); page.on('dialog', d => d.accept());
    await openGame(page, 'touchline-manager'); frame = gameFrame(page);
    await frame.getByText(CLUB).first().waitFor({ timeout: 120000 });
    check(await badge(page) === 'modsBadge:1' && (await workers(page)).length === 1, 'after the browser was closed and started again: the mod is still installed, on and applied');
    // the saved career records the mod by id and version only
    const record = await page.evaluate(async () => { const got = await document.getElementById('lgp-game').contentWindow.lgpExport(); return JSON.stringify(got); });
    check(record.includes(MOD) && !record.includes('iVBORw0KGgo') && !record.includes('data:image'), 'the save names the mod (id, version) and holds no picture');
    // switched off again: stock data and the game's notice about the missing mod
    await home(page); await switchMod(page, 'touchline-manager', false);
    await openGame(page, 'touchline-manager'); frame = gameFrame(page);
    await frame.getByText(STOCK).first().waitFor({ timeout: 120000 });
    check(await badge(page) === '' && await frame.evaluate(() => !('mods' in window.__PORTABLE__)) && !(await frame.locator('body').innerText()).includes(CLUB), 'switched off: the stock name is back and the game gets no mods');
    check(await frame.locator('#lucid-mods-notice').count() === 1 && (await frame.locator('#lucid-mods-notice').innerText()).includes('Sample Web Mod'), 'the game says that the save was made with a mod that is off now');
    await page.screenshot({ path: path.join(work, 'mods-3-touchline-off.png') });
    // export, then remove
    await home(page);
    const [download] = await Promise.all([page.waitForEvent('download'), page.click(`#mod-list li[data-mod="${MOD}"] button[data-action="export"]`)]);
    const out = path.join(work, 'exported.zip'); await download.saveAs(out);
    check(download.suggestedFilename() === MOD + '-1.0.0.zip', 'export gives ' + download.suggestedFilename());
    const again = await page.evaluate(async b64 => { const M = window.lgpMods, got = await M.inspect(Uint8Array.from(atob(b64), c => c.charCodeAt(0))); return { id: got.manifest.id, files: [...got.files.keys()].sort(), bytes: got.bytes }; }, fs.readFileSync(out).toString('base64'));
    check(again.id === MOD && again.files.length === 6 && again.files.includes('assets/factions/sample-order.png'), 'the exported zip passes the same checks and holds every file');
    fs.rmSync(out);
    await page.click(`#mod-list li[data-mod="${MOD}"] button[data-action="remove"]`);
    await page.waitForSelector('#mod-list li.none'); await page.waitForFunction(async () => !(await navigator.serviceWorker.getRegistrations()).length);
    s = await stored(page);
    check(s.rows.length === 0 && s.note === null, 'removed: nothing is left in this browser');
    check(await page.evaluate(async () => { const r = indexedDB.open('lgp-mods'); const db = await new Promise(res => { r.onsuccess = () => res(r.result); }); const n = await new Promise(res => { const q = db.transaction('files').objectStore('files').count(); q.onsuccess = () => res(q.result); }); db.close(); return n; }) === 0, 'removed: its files are gone from IndexedDB');
    check((await workers(page)).length === 0, 'removed: the service worker is unregistered');
    await page.reload(); await page.waitForSelector('#mods[data-ready="1"]');
    check((await page.evaluate(async () => (await fetch('/api/mods')).status)) === 404, 'after the last mod is removed the site is as before');
  }
  if (want('rts') || want('worker')) {
    await home(page);
    if (!(await stored(page)).rows.length) { await pick(page, goodFile); await page.waitForSelector('#mod-review:not([hidden])'); await page.click('#mod-install'); await page.waitForSelector(`#mod-list li[data-mod="${MOD}"]`); await page.waitForFunction(() => /설치했습니다/.test(document.getElementById('mod-status').textContent)); }
  }
  if (want('rts')) {
    for (const [slug, global, id] of [['colliding-worlds', 'collidingMods', 'sample-league'], ['world-of-realms', 'realmsMods', 'sample-order']]) {
      await home(page); await switchMod(page, slug, false).catch(() => {});
      await openGame(page, slug); await engine(page);
      const off = { text: await inner(page).evaluate(g => typeof window[g], global), purple: await purple(page), badge: await badge(page) };
      await page.screenshot({ path: path.join(work, 'mods-rts-' + slug + '-off.png') });
      check(off.text === 'undefined' && off.badge === '' && off.purple < 50, slug + ' switched off: no mods reach the game (badge pixels ' + off.purple + ')');
      await home(page); await switchMod(page, slug, true);
      await openGame(page, slug); await engine(page);
      const on = await inner(page).evaluate(g => { try { const m = JSON.parse(window[g]); return { game: m.game, ids: m.mods.map(x => x.id), factions: m.mods[0].content.factions.map(f => f.id), assets: m.mods[0].assets, emblem: m.mods[0].content.factions[0].emblem }; } catch (e) { return { error: String(e) }; } }, global);
      check(on.ids?.join() === MOD && on.factions.join() === id && on.assets.length === 1 && on.assets[0] === on.emblem && on.emblem.startsWith('/__lucid_mods/' + MOD + '/assets/factions/'), slug + ' switched on: the game read the mod from /api/mods, with its one picture');
      const n = await purple(page); await page.screenshot({ path: path.join(work, 'mods-rts-' + slug + '-on.png') });
      check(await badge(page) === 'modsBadge:1' && n > 300, slug + ': the bar and the game\'s own menu badge say "modded" (badge pixels ' + n + ')');
      await home(page); await switchMod(page, slug, false);
    }
  }
  if (want('worker')) {
    await home(page); await switchMod(page, 'touchline-manager', true);
    check(await page.evaluate(async () => (await window.lgpMods.worker()) && !!navigator.serviceWorker.controller), 'the home page is under the worker');
    check((await page.evaluate(async () => [(await fetch('/api/mods')).status, (await fetch('/__lucid_mods/sample-web-mod/assets/crests/samplewick.png')).status])).join() === '404,404', 'the worker answers game pages only: 404 on the home page');
    // other requests are the same bytes with and without the worker
    const names = ['/', '/_site/site-data.json', '/_site/sql-wasm.wasm', '/play/touchline-manager/manifest.json', '/play/touchline-manager/routes.mjs', '/launcher/catalog.json', '/saves/', '/sw.js', '/nope/nothing'];
    const sha = b => createHash('sha256').update(b).digest('hex');
    const under = await page.evaluate(async names => { const out = []; for (const n of names) { const r = await fetch(n, { cache: 'no-store' }), b = new Uint8Array(await crypto.subtle.digest('SHA-256', await r.arrayBuffer())); out.push([r.status, [...b].map(x => x.toString(16).padStart(2, '0')).join('')]); } return out; }, names);
    for (const [i, n] of names.entries()) { const r = await fetch(origin + n); check(under[i][0] === r.status && under[i][1] === sha(Buffer.from(await r.arrayBuffer())), 'untouched by the worker: ' + n + ' (' + r.status + ')'); }
    await openGame(page, 'touchline-manager'); await gameFrame(page).waitForSelector('#lucid-mods-badge', { timeout: 60000 });
    const seen = await page.evaluate(async () => {
      const head = r => [r.status, r.headers.get('content-type'), r.headers.get('content-security-policy'), r.headers.get('x-content-type-options'), r.headers.get('cache-control')];
      const a = await fetch('/api/mods'), p = await fetch('/__lucid_mods/sample-web-mod/assets/crests/samplewick.png'), bytes = new Uint8Array(await p.arrayBuffer());
      const st = async (u, o) => (await fetch(u, o)).status;
      return { api: head(a), game: (await a.json()).game, pic: head(p), magic: [...bytes.slice(1, 4)].map(c => String.fromCharCode(c)).join(''),
        other: [await st('/__lucid_mods/sample-web-mod/mod.json'), await st('/__lucid_mods/sample-web-mod/README.txt'), await st('/__lucid_mods/sample-web-mod/assets/factions/sample-order.png'), await st('/__lucid_mods/sample-web-mod/assets/crests/samplewick.png/'),
          await st('/__lucid_mods/sample-web-mod/assets/crests/%2e%2e/%2e%2e/mod.json'), await st('/__lucid_mods/other-mod/assets/crests/samplewick.png'), await st('/__lucid_mods/sample-web-mod/assets/crests/SAMPLEWICK.png'), await st('/api/mods', { method: 'POST', body: '{}' })] };
    });
    check(seen.api[0] === 200 && /json/.test(seen.api[1]) && seen.game === 'touchline-manager' && /no-store/.test(seen.api[4]), 'a game page: /api/mods is that game\'s manifest');
    check(seen.pic[0] === 200 && seen.pic[1] === 'image/png' && /sandbox/.test(seen.pic[2]) && seen.pic[3] === 'nosniff' && seen.magic === 'PNG', 'a listed picture: image/png with Content-Security-Policy: sandbox and nosniff');
    check(seen.other.join() === '404,404,404,404,404,404,404,405', 'everything else under /__lucid_mods/ is 404 (mod.json, documents, another game\'s picture, escapes, other ids); POST is 405');
    // a picture changed in the database after the checks (by hand, in the developer tools) is not served
    const tampered = await page.evaluate(async () => {
      const put = v => new Promise(res => { const r = indexedDB.open('lgp-mods'); r.onsuccess = () => { const t = r.result.transaction('files', 'readwrite'); t.objectStore('files').put(v, 'sample-web-mod/assets/crests/samplewick.png'); t.oncomplete = () => { r.result.close(); res(); }; }; });
      const was = await (await fetch('/__lucid_mods/sample-web-mod/assets/crests/samplewick.png')).arrayBuffer();
      await put(new TextEncoder().encode('<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>').buffer);
      const status = (await fetch('/__lucid_mods/sample-web-mod/assets/crests/samplewick.png')).status; await put(was); return status;
    });
    check(tampered === 404, 'a stored picture that was changed into markup afterwards is refused by the worker');
    if (dist) {
      const file = path.join(dist, 'assets/sw.js'), was = fs.readFileSync(file);
      try {
        fs.writeFileSync(file, Buffer.concat([was, Buffer.from('\n// test: a new version ' + Date.now() + '\n')]));
        const swapped = await page.evaluate(async () => {
          const reg = await navigator.serviceWorker.getRegistration('/'), before = reg.active;
          const changed = new Promise(res => navigator.serviceWorker.addEventListener('controllerchange', () => res(true), { once: true }));
          await reg.update(); await Promise.race([changed, new Promise(r => setTimeout(() => r(false), 15000))]);
          return { replaced: reg.active !== before, state: reg.active?.state, waiting: !!reg.waiting, api: (await fetch('/api/mods')).status };
        });
        check(swapped.replaced && !swapped.waiting && swapped.api === 200, 'a new worker version takes over at once and keeps answering (' + swapped.state + ')');
      } finally { fs.writeFileSync(file, was); }
      await openGame(page, 'touchline-manager'); await gameFrame(page).waitForSelector('#lucid-mods-badge', { timeout: 60000 });
      check(await badge(page) === 'modsBadge:1', 'after the worker was replaced: the game is still modded');
    } else console.log('skip the worker update check (no dist folder given)');
    // a page loaded past the worker (forced reload): the play page reloads itself once, then the mods apply
    await page.evaluate(() => sessionStorage.removeItem('lgp.modsReload'));
    const cdp = await ctx.newCDPSession(page); await cdp.send('Page.reload', { ignoreCache: true });
    await page.waitForFunction(() => document.getElementById('lgp-status')?.dataset.state === 'stSaved' && !document.getElementById('lgp-mods').hidden, null, { timeout: 120000 });
    check(await badge(page) === 'modsBadge:1', 'after a forced reload the game ends up modded as well');
    await home(page); await page.click(`#mod-list li[data-mod="${MOD}"] button[data-action="remove"]`); await page.waitForSelector('#mod-list li.none');
  }
  check(errors.length === 0, 'no page errors ' + errors.join(' | '));
  console.log('mods: all checks passed' + (parts.length ? ' (' + parts.join(', ') + ')' : ''));
} finally { await ctx.close().catch(() => {}); fs.rmSync(profile, { recursive: true, force: true }); fs.rmSync(goodFile, { force: true }); }
