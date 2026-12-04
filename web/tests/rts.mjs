// Browser check of a real-time strategy game (canvas/WASM): menu, skirmish, save, reload and load, language switch,
// and the unified save file round trip.   node tests/rts.mjs <origin> <work folder> [world-of-realms|colliding-worlds]
// The game is drawn on a canvas, so the steps click fixed positions inside the game frame (GAMES below, for a 1280-wide
// window of the given height) and the checks read the saved files and the screen. Screenshots are left in the work folder.
// colliding-worlds also builds its fortress with the game's own cheats and trains the single commander there.
import { createRequire } from 'node:module';
import fs from 'node:fs';
const { chromium } = createRequire(process.env.PLAYWRIGHT_REQUIRE || import.meta.url)('playwright');
const origin = process.argv[2] || 'http://127.0.0.1:8788', work = process.argv[3] || '.', G = process.argv[4] || 'world-of-realms';
const GAMES = {
  'world-of-realms': { height: 800, plain: [560, 6, 180, 16], skirmish: [640, 362], load: [640, 415], start: [1133, 687], first: [400, 127], go: [1021, 672],
    civInfo: { button: [1132, 13], area: [300, 60, 680, 520] } },
  'colliding-worlds': { height: 760, skirmish: [640, 347], load: [640, 400], start: [1130, 665], first: [400, 108], go: [1020, 650],
    convertsOnLoad: true,   // a previous-edition save is converted when first loaded, kept as a new save and the old file removed
    fortress: { cheats: ['instant ops', 'grant all', 'age up', 'age up', 'age up'], workers: [[722, 375], [668, 440]], keys: ['w', 'w', 'a'], place: [470, 330], select: [470, 320], population: [355, 5, 55, 18] } },
};
const C = GAMES[G]; if (!C) throw Error('tests/rts.mjs has no screen positions for ' + G);
const browser = await chromium.launch({ args: ['--use-gl=swiftshader', '--enable-unsafe-swiftshader', '--ignore-gpu-blocklist'] });
const check = (ok, what) => { if (!ok) throw Error('FAILED: ' + what); console.log('ok   ' + what); };
const errors = [];
const watch = page => { page.on('pageerror', e => errors.push(String(e).slice(0, 200))); page.on('response', r => { if (r.status() >= 400) errors.push(r.status() + ' ' + r.url()); }); };
const bars = async page => { let n = 0; for (const f of page.frames()) n += await f.locator('#lgp-bar, #portable-bar, #lucid-bar').count().catch(() => 0); return n; };
const engine = async page => { await page.waitForTimeout(1500); return page.waitForFunction(() => document.getElementById('lgp-game')?.contentDocument?.documentElement?.dataset.engine === 'ready', null, { timeout: 240000 }).then(() => page.evaluate(() => document.getElementById('lgp-notice-close')?.click())).then(() => page.waitForTimeout(4000)); };   // the save notice is closed: it moves the game down
const files = page => page.evaluate(() => window.lucidRTSStorage.list());
let top = 40;
const click = (page, [x, y]) => page.mouse.click(x, y + top);
// grey levels of a rectangle of the game frame
async function grey(page, [x, y, width, height]) {
  const png = (await page.screenshot({ clip: { x, y: y + top, width, height } })).toString('base64');
  return page.evaluate(async src => { const b = await createImageBitmap(await (await fetch('data:image/png;base64,' + src)).blob()), c = new OffscreenCanvas(b.width, b.height), x = c.getContext('2d'); x.drawImage(b, 0, 0); const d = x.getImageData(0, 0, b.width, b.height).data, out = []; for (let i = 0; i < d.length; i += 4) out.push((d[i] + d[i + 1] + d[i + 2]) / 3); return out; }, png);
}
// spread of the grey levels in a strip of the top resource bar between the clock and the buttons: flat in a running
// game (plain bar, spread ~0), textured on the menus and the setup screen (map behind, spread > 8)
const HUD = [745, 6, 105, 16], HUD_LEVEL = 12;   // grey level of the bar is above that of a black loading screen
const spread = async (page, rect) => { const v = await grey(page, rect), m = v.reduce((a, b) => a + b, 0) / v.length; return Math.sqrt(v.reduce((a, b) => a + (b - m) ** 2, 0) / v.length); };
const texture = page => spread(page, HUD);
// a stretch of the bar that is plain in campaigns too (realms: their extra "objectives" button covers part of HUD)
const running = page => spread(page, C.plain || HUD);
const changed = (a, b) => a.reduce((s, v, i) => s + Math.abs(v - b[i]), 0) / a.length;
async function cheat(page, text) { await page.keyboard.press('Enter'); await page.waitForTimeout(200); await page.keyboard.type(text, { delay: 40 }); await page.keyboard.press('Enter'); await page.waitForTimeout(400); }
async function loadFirst(page) { await click(page, C.load); await page.waitForTimeout(3000); await click(page, C.first); await page.waitForTimeout(500); await click(page, C.go); await page.waitForTimeout(15000); }
// A unified save file from the previous edition (LGP_PREVIOUS_SAVE; such files stay outside the public tree): imported
// on the home page, converted there by the game's migrate-private.mjs, then loaded and played on in the game.
// LGP_PREVIOUS_CONVERTED: optional folder with the converted files the game's converter is expected to produce.
const stored = page => page.evaluate(() => Object.fromEntries((window.lucidRTSStorage.listAll?.() || window.lucidRTSStorage.list()).map(n => { const b = window.lucidRTSStorage.read(n); let s = ''; for (let i = 0; i < b.length; i += 32768) s += String.fromCharCode(...b.subarray(i, i + 32768)); return [n, btoa(s)]; })));
async function previousEdition(file, expected) {
  const prev = JSON.parse(fs.readFileSync(file, 'utf8'));
  // the stored names: those the converter produces when its output is given, otherwise the names in the file
  const names = (expected ? fs.readdirSync(expected) : Object.keys(Object.values(prev.games || {}).find(e => e?.files)?.files || {})).sort();
  const c = await browser.newContext({ locale: 'ko-KR', viewport: { width: 1280, height: C.height } }), p3 = await c.newPage(); watch(p3);
  await p3.goto(origin + '/'); await p3.waitForSelector('#saves[data-ready="1"]'); p3.on('dialog', d => d.accept());
  await p3.setInputFiles('#save-upload', file);
  await p3.waitForFunction(() => /적용했습니다|실패|아닙니다/.test(document.getElementById('save-status').textContent), null, { timeout: 180000 });
  const said = await p3.locator('#save-status').textContent();
  check(/변환했습니다: 게임 \d+개, 버린 항목 \d+개/.test(said) && !said.includes('실패'), 'previous-edition file converted and applied: ' + said);
  await p3.goto(origin + '/play/' + G + '/'); await engine(p3);
  const before = await stored(p3);
  check(names.length > 0 && names.every(n => n in before), 'converted saves are in the game: ' + names.join(', '));
  if (expected) check(names.every(n => before[n] === fs.readFileSync(expected + '/' + n).toString('base64')), 'stored files are the converted ones (public names), byte for byte');
  await click(p3, C.load); await p3.waitForTimeout(3000); await p3.screenshot({ path: work + '/rts-9-previous-list.png' });
  await click(p3, C.first); await p3.waitForTimeout(500); await click(p3, C.go); await p3.waitForTimeout(15000);
  const loadedPrev = await running(p3); await p3.screenshot({ path: work + '/rts-10-previous-loaded.png' });
  check(loadedPrev < 3, 'converted save loads (resource bar spread ' + loadedPrev.toFixed(0) + ')');
  if (C.convertsOnLoad) {   // the game converts the marked file once (with its notice), saves it anew and removes the old file
    const now = await stored(p3), sav = n => n.endsWith('.rsav'), gone = Object.keys(before).filter(n => sav(n) && !(n in now)), added = Object.keys(now).filter(n => sav(n) && !(n in before));
    check(gone.length === 1 && added.length === 1, 'converted once on loading: ' + gone.join(',') + ' -> ' + added.join(','));
    Object.assign(before, now); for (const n of gone) delete before[n];
  }
  await p3.waitForTimeout(10000); await p3.screenshot({ path: work + '/rts-11-previous-playing.png' });
  check(await running(p3) < 3, 'play goes on in the converted game');
  await p3.keyboard.press('F5'); await p3.waitForTimeout(3000);
  const after = await stored(p3), changedFiles = Object.keys(after).filter(n => n.endsWith('.rsav') && after[n] !== before[n]);
  check(changedFiles.length > 0, 'the continued game saves again: ' + changedFiles.join(', '));
  await c.close();
}
try {
  const a = await browser.newContext({ locale: 'ko-KR', viewport: { width: 1280, height: C.height }, acceptDownloads: true }), page = await a.newPage(); watch(page);
  const t0 = Date.now(); await page.goto(origin + '/play/' + G + '/'); await engine(page);
  const loadSeconds = (Date.now() - t0 - 4000) / 1000;   // engine() waits 4 s after "ready"; not counted
  top = Math.round((await page.locator('#lgp-game').boundingBox()).y);
  check(await bars(page) === 1, 'one home bar above ' + G);
  check(page.frames().some(f => /\/app\/\?lang=ko$/.test(f.url())), 'game started in the browser language (ko)');
  const menuTexture = await spread(page, [300, 100, 680, 500]); await page.screenshot({ path: work + '/rts-1-menu.png' });
  check(menuTexture > 15, 'main menu is drawn (picture spread ' + menuTexture.toFixed(0) + ')');
  await page.selectOption('select[data-lgp-lang]', 'en'); await engine(page);
  check(page.frames().some(f => /\/app\/\?lang=en$/.test(f.url())) && (await page.locator('#lgp-home').textContent()).includes('Home'), 'language switch reaches the bar and the game (en)');
  await page.screenshot({ path: work + '/rts-2-menu-en.png' });
  await page.selectOption('select[data-lgp-lang]', 'ko'); await engine(page);
  await click(page, C.skirmish); await page.waitForTimeout(2500); await page.screenshot({ path: work + '/rts-3-setup.png' });
  // time from "start" on the setup screen until the map is up (flat resource bar), polled every 0.5 s
  const t1 = Date.now(); await click(page, C.start);
  const trace = [];
  for (let i = 0; i < 240; i++) {
    const v = await grey(page, HUD), m = v.reduce((a, b) => a + b, 0) / v.length, sd = Math.sqrt(v.reduce((a, b) => a + (b - m) ** 2, 0) / v.length);
    trace.push(`${((Date.now() - t1) / 1000).toFixed(1)}:${sd.toFixed(0)}/${m.toFixed(0)}`);
    if (Date.now() - t1 > 3000 && sd < 3 && m > HUD_LEVEL) break;   // the plain bar of a running game, not a black loading screen
    await page.waitForTimeout(500);
  }
  if (process.env.RTS_TRACE) console.log('trace (seconds:spread/level) ' + trace.join(' '));
  const skirmishSeconds = (Date.now() - t1) / 1000;
  console.log(`time first load (page to main menu ready) ${loadSeconds.toFixed(1)} s, setup "start" to skirmish map ${skirmishSeconds.toFixed(1)} s`);
  await page.waitForTimeout(8000);   // let the opening settle before the checks that follow
  const inGame = await texture(page); await page.screenshot({ path: work + '/rts-4-skirmish.png' });
  check(inGame < 3, 'skirmish started (resource bar spread ' + inGame.toFixed(0) + ')');
  if (C.civInfo) {   // the civilisation information screen (F1, or its button on the top bar) opens over the map and closes again
    const I = C.civInfo, before = await grey(page, I.area);
    await page.keyboard.press('F1'); await page.waitForTimeout(1500);
    let shown = changed(before, await grey(page, I.area)), how = 'F1';
    if (shown < 8) { await click(page, I.button); await page.waitForTimeout(1500); shown = changed(before, await grey(page, I.area)); how = 'top-bar button'; }
    await page.screenshot({ path: work + '/rts-4b-civinfo.png' });
    check(shown > 8, 'civilisation information opens with ' + how + ' (picture changed by ' + shown.toFixed(1) + ')');
    await page.keyboard.press(how === 'F1' ? 'F1' : 'Escape'); await page.waitForTimeout(1500);
    let back = changed(before, await grey(page, I.area));
    if (back > 6) { await page.keyboard.press('Escape'); await page.waitForTimeout(1500); back = changed(before, await grey(page, I.area)); }
    await page.screenshot({ path: work + '/rts-4c-civinfo-closed.png' });
    check(back < 6 && await texture(page) < 3, 'civilisation information closes back to the map (difference ' + back.toFixed(1) + ')');
  }
  if (C.fortress) {
    const F = C.fortress;
    for (const c of F.cheats) await cheat(page, c);
    await page.waitForTimeout(800);
    for (const w of F.workers) { await click(page, w); await page.waitForTimeout(300); }
    for (const k of F.keys) { await page.keyboard.press(k); await page.waitForTimeout(500); }
    await click(page, F.place); await page.waitForTimeout(6000); await click(page, F.select); await page.waitForTimeout(1000);
    await page.screenshot({ path: work + '/rts-5-fortress.png' });
    const before = await grey(page, F.population);
    await page.keyboard.press('q'); await page.waitForTimeout(4000);
    const after = await grey(page, F.population); await page.screenshot({ path: work + '/rts-6-commander.png' });
    check(changed(before, after) > 3, 'fortress built and its commander trained (population counter changed by ' + changed(before, after).toFixed(1) + ')');
  }
  await page.keyboard.press('F5'); await page.waitForTimeout(3000);
  const saved = await files(page); check(saved.length === 1 && saved[0].endsWith('.rsav'), 'game saved: ' + saved.join(','));
  await page.reload(); await engine(page);
  check(JSON.stringify(await files(page)) === JSON.stringify(saved), 'save is still there after reloading the page');
  await loadFirst(page);
  const loaded = await texture(page); await page.screenshot({ path: work + '/rts-7-loaded.png' });
  check(loaded < 3, 'saved game loaded after the reload (resource bar spread ' + loaded.toFixed(0) + ')');
  await page.click('#lgp-home'); await page.waitForURL(origin + '/'); await page.waitForSelector('#saves[data-ready="1"]');
  check(page.frames().length === 1, 'home is not nested inside the game');
  const [download] = await Promise.all([page.waitForEvent('download'), page.click('#save-download')]);
  const file = work + '/' + download.suggestedFilename(); await download.saveAs(file);
  const data = JSON.parse(fs.readFileSync(file, 'utf8'));
  check(data.format === 'lucid-public-save' && data.games[G]?.files?.[saved[0]], 'unified save file holds the RTS save ' + saved[0]);
  await a.close();
  const b = await browser.newContext({ locale: 'ko-KR', viewport: { width: 1280, height: C.height } }), p2 = await b.newPage(); watch(p2);
  await p2.goto(origin + '/'); await p2.waitForSelector('#saves[data-ready="1"]'); p2.on('dialog', d => d.accept());
  await p2.setInputFiles('#save-upload', file);
  await p2.waitForFunction(() => /적용했습니다|실패/.test(document.getElementById('save-status').textContent), null, { timeout: 120000 });
  const said = await p2.locator('#save-status').textContent(); check(!said.includes('실패'), 'upload applied: ' + said);
  await p2.goto(origin + '/play/' + G + '/'); await engine(p2);
  check(JSON.stringify(await files(p2)) === JSON.stringify(saved), 'imported RTS save is in the game in the new browser');
  await loadFirst(p2);
  const imported = await texture(p2); await p2.screenshot({ path: work + '/rts-8-imported-loaded.png' });
  check(imported < 3, 'imported save loads in the new browser (resource bar spread ' + imported.toFixed(0) + ')');
  if (process.env.LGP_PREVIOUS_SAVE) await previousEdition(process.env.LGP_PREVIOUS_SAVE, process.env.LGP_PREVIOUS_CONVERTED);
  check(errors.length === 0, 'no page errors or failed requests ' + JSON.stringify(errors.slice(0, 5)));
} finally { await browser.close(); }
