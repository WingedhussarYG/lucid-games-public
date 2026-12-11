// Browser check of the strategy games' pointer handling: edge scrolling, the top-bar buttons and fullscreen, in a browser
// that misreports its screen and window the way Brave's fingerprinting protection does (screen.*, outer*, screenX/Y and
// the events' screenX/Y are wrong; only clientX/Y and element sizes are true).
//   node tests/rts-edge.mjs <origin> <work folder> [world-of-realms|colliding-worlds]
// The game is drawn on a canvas, so the steps use fixed positions inside the game frame for a 1280x800 window and the
// checks compare pictures of the map. Screenshots are left in the work folder.
// RTS_EDGE_BROWSER: another Chromium-family browser to run instead (for example a Brave binary).
import { createRequire } from 'node:module';
const { chromium } = createRequire(process.env.PLAYWRIGHT_REQUIRE || import.meta.url)('playwright');
const origin = process.argv[2] || 'http://127.0.0.1:8788', work = process.argv[3] || '.', G = process.argv[4] || 'world-of-realms';
// positions in the game frame, 1280 wide: menu screens (frame 760 high for world-of-realms, 720 for colliding-worlds),
// and in the running game: a blank stretch of the top bar, the menu button on it, a map rectangle clear of the panels, the minimap
const GAMES = {
  'world-of-realms': { height: 800, skirmish: [640, 362], start: [1133, 687], bar: [700, 20], menu: [1230, 13], map: [330, 150, 560, 330], mini: [8, 590, 276, 140] },
  'colliding-worlds': { height: 760, skirmish: [640, 347], start: [1130, 665], bar: [700, 20], menu: [1230, 13], map: [330, 150, 560, 300], mini: [992, 562, 284, 150] },
};
const C = GAMES[G]; if (!C) throw Error('tests/rts-edge.mjs has no screen positions for ' + G);
const W = 1280, H = C.height;
const browser = await chromium.launch({ executablePath: process.env.RTS_EDGE_BROWSER || undefined, args: ['--use-gl=swiftshader', '--enable-unsafe-swiftshader', '--ignore-gpu-blocklist'] });
const check = (ok, what) => { if (!ok) throw Error('FAILED: ' + what); console.log('ok   ' + what); };
const errors = [];
// what Brave reports instead of the truth, in every frame: a screen about the size of the window, the window at the
// corner of it, and event screen positions that do not match the pointer
function misreport() {
  const seed = 3 + (location.pathname.length % 5), val = (o, k, f) => { try { Object.defineProperty(o, k, { get: f, configurable: true }); } catch {} };
  for (const [k, f] of Object.entries({ width: () => innerWidth + seed, height: () => innerHeight + seed + 2, availWidth: () => innerWidth + seed, availHeight: () => innerHeight + seed, availLeft: () => 0, availTop: () => 0 })) val(Screen.prototype, k, f);
  for (const [k, f] of Object.entries({ outerWidth: () => innerWidth + seed, outerHeight: () => innerHeight + seed, screenX: () => seed, screenY: () => seed + 1, screenLeft: () => seed, screenTop: () => seed + 1 })) val(window, k, f);
  const cx = Object.getOwnPropertyDescriptor(MouseEvent.prototype, 'clientX').get, cy = Object.getOwnPropertyDescriptor(MouseEvent.prototype, 'clientY').get;
  val(MouseEvent.prototype, 'screenX', function () { return cx.call(this) + seed * 7; }); val(MouseEvent.prototype, 'screenY', function () { return cy.call(this) + seed * 11; });
}
try {
  const context = await browser.newContext({ locale: 'ko-KR', viewport: { width: W, height: H } }); await context.addInitScript(misreport);
  const page = await context.newPage();
  page.on('pageerror', e => errors.push(String(e).slice(0, 200))); page.on('response', r => { if (r.status() >= 400) errors.push(r.status() + ' ' + r.url()); });
  await page.goto(origin + '/play/' + G + '/');
  await page.waitForFunction(() => document.getElementById('lgp-game')?.contentDocument?.documentElement?.dataset.engine === 'ready', null, { timeout: 240000 });
  await page.evaluate(() => document.getElementById('lgp-notice-close')?.click()); await page.waitForTimeout(4000);
  let top = Math.round((await page.locator('#lgp-game').boundingBox()).y);
  const game = () => page.frames().find(f => /\/game\/index\.html/.test(f.url())), shell = () => page.frames().find(f => /\/app\/(\?|$)/.test(f.url()));
  check(await game().evaluate(() => screen.width !== 1920 && outerWidth !== innerWidth), 'the browser misreports its screen and window in the game frame');
  // the page around the game must not scroll: a scrollbar there covers the right edge of the game
  const fit = await shell().evaluate(() => { const d = document.documentElement, f = document.querySelector('iframe'); return { over: d.scrollHeight - d.clientHeight, frame: f.getBoundingClientRect().width, view: innerWidth, flow: getComputedStyle(d).overflowY }; });
  check(fit.over <= 0 && fit.frame === fit.view && fit.flow === 'hidden', 'the game fills its frame, nothing to scroll there ' + JSON.stringify(fit));
  const click = ([x, y]) => page.mouse.click(x, y + top);
  async function grey([x, y, width, height]) {
    const png = (await page.screenshot({ clip: { x, y: y + top, width, height } })).toString('base64');
    return page.evaluate(async src => { const b = await createImageBitmap(await (await fetch('data:image/png;base64,' + src)).blob()), c = new OffscreenCanvas(b.width, b.height), x = c.getContext('2d'); x.drawImage(b, 0, 0); const d = x.getImageData(0, 0, b.width, b.height).data, out = []; for (let i = 0; i < d.length; i += 4) out.push((d[i] + d[i + 1] + d[i + 2]) / 3); return out; }, png);
  }
  const changed = (a, b) => a.reduce((s, v, i) => s + Math.abs(v - b[i]), 0) / a.length;
  // the view: the map picture and the minimap (its frame of the view moves even where the map shows nothing, beyond the world;
  // a few of its pixels change anyway as units walk and land is explored)
  const view = async () => [await grey(C.map), await grey(C.mini)];
  const moved = (a, b) => { const map = changed(a[0], b[0]), mini = a[1].reduce((n, v, i) => n + (Math.abs(v - b[1][i]) > 40), 0); return { map, mini, yes: map > 4 || mini >= 180, no: map < 1.5 && mini < 150, text: `map ${map.toFixed(1)}, minimap pixels ${mini}` }; };
  await click(C.skirmish); await page.waitForTimeout(2500); await click(C.start);
  for (let i = 0; i < 120; i++) { await page.waitForTimeout(1000); const now = await grey([745, 6, 105, 16]), m = now.reduce((a, b) => a + b, 0) / now.length, sd = Math.sqrt(now.reduce((a, b) => a + (b - m) ** 2, 0) / now.length); if (i > 3 && sd < 3 && m > 12) break; }
  await page.waitForTimeout(6000); await page.screenshot({ path: work + '/edge-1-game.png' });
  // what the view does when the pointer goes from the middle of the map to (x,y) of the page and rests there
  const centre = () => page.mouse.move(W / 2, top + (H - top) / 2, { steps: 4 });
  async function go(x, y, ms = 2600) {
    await centre(); await page.waitForTimeout(900); const a = await view();
    await page.mouse.move(x, y, { steps: 8 }); await page.waitForTimeout(ms); const d = moved(a, await view()); await centre(); return d;
  }
  // the pointer already rests at (x,y): what the view does from now on
  async function drift(x, y, ms = 2200) {
    await page.mouse.move(x, y, { steps: 8 }); await page.waitForTimeout(900);
    const a = await view(); await page.waitForTimeout(ms); return moved(a, await view());
  }
  // each edge in turn, briefly (the map scrolls fast and there is nothing to see beyond the world), opposite edges in pairs
  // H: the view goes back to the player's first building
  const home = async () => { await page.keyboard.press('h'); await page.waitForTimeout(700); };
  async function edges(label, points) {
    await home();
    for (const [name, x, y] of points) { const d = await go(x, y, 800); check(d.yes, `${label}: pointer at the ${name} edge scrolls the map (${d.text})`); }
  }
  async function menuButton(label) {
    await home();
    const still = await go(C.menu[0], C.menu[1] + top);
    check(still.no, `${label}: the map stays put under the menu button (${still.text})`);
    await page.mouse.move(C.menu[0], C.menu[1] + top, { steps: 8 }); await page.waitForTimeout(600);
    const before = await grey(C.map); await page.mouse.down(); await page.waitForTimeout(80); await page.mouse.up(); await page.waitForTimeout(1500);
    const open = changed(before, await grey(C.map)); await page.screenshot({ path: `${work}/edge-menu-${label.replace(/\W+/g, '-')}.png` });
    check(open > 6, `${label}: one click on the menu button opens the menu (picture changed ${open.toFixed(1)})`);
    await page.mouse.down(); await page.waitForTimeout(80); await page.mouse.up(); await page.waitForTimeout(1500);
    check(changed(before, await grey(C.map)) < 3, `${label}: a second click on it closes the menu`);
  }
  // 1) in the page: the frame is below the site's bar
  await edges('window', [['right', W - 3, top + 380], ['left', 2, top + 380], ['bottom', W / 2, H - 3], ['top', C.bar[0], top + 3]]);
  await home(); await centre();
  await page.mouse.move(W - 3, top + 380, { steps: 6 }); await page.waitForTimeout(500);   // scrolling right, then out of the frame
  let d = await drift(W - 3, top - 20); await go(2, top + 380, 500); check(d.no, `window: the map stops when the pointer leaves the frame for the site's bar (${d.text})`);
  await menuButton('window');
  // 2) fullscreen through the game's own key: the game fills the screen
  await centre(); await page.mouse.click(W / 2, top + 380); await page.keyboard.press('F11');
  await game().waitForFunction(() => document.fullscreenElement?.tagName === 'CANVAS', null, { timeout: 15000 }); await page.waitForTimeout(2500);
  const full = await game().evaluate(() => { const r = document.querySelector('canvas').getBoundingClientRect(); return [r.left, r.top, r.width, r.height, innerWidth, innerHeight]; });
  check(full[0] === 0 && full[1] === 0 && full[2] === full[4] && full[3] === full[5], 'fullscreen: the canvas covers the whole view ' + JSON.stringify(full));
  top = 0; await page.screenshot({ path: work + '/edge-2-fullscreen.png' });
  await edges('fullscreen', [['right', W - 1, H / 2], ['left', 0, H / 2], ['bottom', W / 2, H - 1], ['top', C.bar[0], 0]]);
  d = await go(C.bar[0], C.bar[1]); check(d.no, `fullscreen: the map stays put while the pointer is on the top bar, on the way to its buttons (${d.text})`);
  await menuButton('fullscreen');
  await page.keyboard.press('F11'); await game().waitForFunction(() => !document.fullscreenElement, null, { timeout: 15000 }); await page.waitForTimeout(2000);
  // 3) fullscreen of the page around the game (a site bar stays above the frame, as on sites that put their own
  //    toolbar in the fullscreen view): pushing the pointer to the top of the screen leaves the frame, and still scrolls
  await page.evaluate(() => document.querySelector('#lgp-bar .name').addEventListener('click', () => document.documentElement.requestFullscreen(), { once: true }));
  await page.click('#lgp-bar .name'); await page.waitForFunction(() => !!document.fullscreenElement, null, { timeout: 15000 }); await page.waitForTimeout(2000);
  top = Math.round((await page.locator('#lgp-game').boundingBox()).y); check(top > 20, 'page fullscreen: the site bar is above the game frame (' + top + ' px)');
  await centre(); await page.mouse.click(W / 2, top + 380); await page.waitForTimeout(500);
  d = await go(C.bar[0], 1, 800); check(d.yes, `page fullscreen: pointer at the top of the screen, over the site bar, scrolls the map (${d.text})`);
  d = await drift(C.bar[0], top - 12); check(d.no, `page fullscreen: the map stops when the pointer is on the site bar away from the screen edge (${d.text})`);
  d = await go(C.bar[0], top + C.bar[1]); check(d.no, `page fullscreen: the map stays put on the game's top bar (${d.text})`);
  await edges('page fullscreen', [['bottom', W / 2, H - 1], ['right', W - 1, top + 380], ['left', 0, top + 380]]);
  await menuButton('page fullscreen');
  check(errors.length === 0, 'no page errors or failed requests ' + JSON.stringify(errors.slice(0, 5)));
} finally { await browser.close(); }
