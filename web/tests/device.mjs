// Games that need a keyboard and a mouse (catalog.json "requires": "keyboard-mouse"; runtime/device.js) with Playwright
// Chromium:   node tests/device.mjs [origin] [screenshot folder] [part,part...]
// The site must have been built with all games open. Parts (all when none is named):
//   desktop    desktop browser: notice on the home page and the play page, the games start
//   allowed    desktop browsers that must not be blocked: narrow window, laptop with a touch screen
//   handheld   phones and tablets (device descriptors and two disguised tablets): listed with the reason, not started,
//              none of the game's files requested, also when a page of the game itself is opened
//   saves      unified save file with a save of such a game: exported and imported on a phone
//   others     every other game still starts on a phone
//   languages  the notices in seven languages at 360 px width, without overflow (screenshots)
import { createRequire } from 'node:module';
import fs from 'node:fs';
const { chromium, devices } = createRequire(process.env.PLAYWRIGHT_REQUIRE || import.meta.url)('playwright');
const origin = process.argv[2] || 'http://127.0.0.1:8788', shots = process.argv[3] || '.', parts = (process.argv[4] || 'desktop,allowed,handheld,saves,others,languages').split(',');
const browser = await chromium.launch({ args: ['--use-gl=swiftshader', '--enable-unsafe-swiftshader', '--ignore-gpu-blocklist'] });
const check = (ok, what) => { if (!ok) throw Error('FAILED: ' + what); console.log('ok   ' + what); };
const data = await (await fetch(origin + '/_site/site-data.json')).json();
const NEED = Object.keys(data.games).filter(id => data.games[id].requires === 'keyboard-mouse'), REST = Object.keys(data.games).filter(id => !NEED.includes(id));
const LANGS = ['ko', 'en', 'es', 'ja', 'zh', 'fr', 'de'];
const WORD = { ko: '키보드', en: 'keyboard', es: 'teclado', ja: 'キーボード', zh: '键盘', fr: 'clavier', de: 'Tastatur' };   // in every notice
const errors = [];
const device = name => { const { defaultBrowserType, ...d } = devices[name]; return d; };
const MAC = 'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.5 Safari/605.1.15';
const WINDOWS = devices['Desktop Chrome'].userAgent, LINUX = WINDOWS.replace(/\(Windows[^)]*\)/, '(X11; Linux x86_64)');
// iPadOS presents itself as Safari on a Mac; an Android tablet in "desktop site" mode as desktop Linux
const ipados = { userAgent: MAC, viewport: { width: 834, height: 1194 }, deviceScaleFactor: 2, isMobile: true, hasTouch: true,
  init: () => { Object.defineProperty(Navigator.prototype, 'platform', { get: () => 'MacIntel' }); Object.defineProperty(Navigator.prototype, 'maxTouchPoints', { get: () => 5 }); } };
// A touch screen together with a mouse or trackpad. Chromium's touch emulation (hasTouch) always takes the mouse away
// ("any-pointer: fine" stops matching), which is the touch-only case; what a laptop with a touch screen reports
// (Windows: ten touch points and a fine pointer) is put back by this page script.
const withMouse = () => {
  const real = window.matchMedia.bind(window), fake = q => ({ matches: true, media: q, onchange: null, addEventListener() {}, removeEventListener() {}, addListener() {}, removeListener() {}, dispatchEvent: () => false });
  window.matchMedia = q => /\((any-)?pointer:\s*fine\)|\((any-)?hover:\s*hover\)/.test(q) ? fake(q) : real(q);
  if (navigator.maxTouchPoints < 2) Object.defineProperty(Navigator.prototype, 'maxTouchPoints', { get: () => 10 });
};
// the same tablet with a trackpad attached (fine pointer): still a tablet
const ipadosTrackpad = { ...ipados, isMobile: false, init: [withMouse, ipados.init] };
const androidDesktopSite = { userAgent: LINUX, viewport: { width: 800, height: 1280 }, deviceScaleFactor: 2, isMobile: true, hasTouch: true };
async function open(options, locale = 'ko-KR') {
  const { init, ...rest } = options, ctx = await browser.newContext({ locale, acceptDownloads: true, ...rest }), page = await ctx.newPage(), requests = [];
  for (const script of [init].flat().filter(Boolean)) await ctx.addInitScript(script);
  page.on('pageerror', e => errors.push(String(e).slice(0, 200))); page.on('request', r => requests.push(new URL(r.url()).pathname));
  page.on('response', r => { if (r.status() >= 400) errors.push(r.status() + ' ' + r.url()); });
  return { ctx, page, requests };
}
const home = async page => { await page.goto(origin + '/'); await page.waitForSelector('#saves[data-ready="1"]'); };
const facts = page => page.evaluate(() => ({ handheld: window.lgpDevice.handheld(), touch: navigator.maxTouchPoints, fine: matchMedia('(any-pointer: fine)').matches, width: innerWidth }));
const gameFiles = (requests, id) => requests.filter(p => p.startsWith('/play/' + id + '/') && p !== '/play/' + id + '/');
// nothing wider than the window, and no text cut off inside the given elements (the game title in the bar is
// shortened with an ellipsis by design)
const fits = (page, selector) => page.evaluate(sel => {
  const bad = []; if (document.documentElement.scrollWidth > innerWidth) bad.push('page ' + document.documentElement.scrollWidth + ' > ' + innerWidth);
  for (const root of document.querySelectorAll(sel)) for (const n of [root, ...root.querySelectorAll('*')]) {
    const r = n.getBoundingClientRect(); if (!r.width) continue;
    if (r.left < -0.5 || r.right > innerWidth + 0.5 || n.scrollWidth > n.clientWidth + 1 && getComputedStyle(n).overflowX !== 'visible' && getComputedStyle(n).textOverflow !== 'ellipsis' && n.tagName !== 'SELECT') bad.push(n.tagName + '.' + n.className + ' ' + Math.round(r.left) + '..' + Math.round(r.right) + ' scroll ' + n.scrollWidth + '/' + n.clientWidth);
  }
  return bad;
}, selector);
// home page of a browser that may play: notice, working play link
async function homeAllowed(page, what) {
  await home(page);
  for (const id of NEED) {
    const card = page.locator(`article.game[data-game="${id}"]`);
    check(await card.getAttribute('data-blocked') === null && await card.locator(`a.btn[href="/play/${id}/"]`).count() === 1 && (await card.locator('.req').textContent()).includes(WORD.ko), what + ': ' + id + ' has its play button and the keyboard and mouse notice');
  }
}
// play page of a browser that may play: the game's frame is started and its files are requested
async function playAllowed(t, id, what, engine = false) {
  t.requests.length = 0; await t.page.goto(origin + '/play/' + id + '/');
  await t.page.waitForFunction(() => /\/app\/\?lang=/.test(document.getElementById('lgp-game').src), null, { timeout: 30000 });
  check(await t.page.locator('#lgp-blocked').isHidden() && await t.page.locator('#lgp-game').isVisible(), what + ': ' + id + ' is not blocked');
  if (engine) await t.page.waitForFunction(() => document.getElementById('lgp-game')?.contentDocument?.documentElement?.dataset.engine === 'ready', null, { timeout: 240000 });
  else for (let i = 0; i < 300 && !gameFiles(t.requests, id).some(p => p.includes('/app/game/')); i++) await t.page.waitForTimeout(200);
  check(gameFiles(t.requests, id).some(p => p.includes('/app/game/')), what + ': ' + id + (engine ? ' started (engine ready)' : ' starts loading') + ', ' + gameFiles(t.requests, id).length + ' game requests');
}
try {
  check(NEED.length === 2 && NEED.includes('world-of-realms') && NEED.includes('colliding-worlds') && REST.length === 9, 'catalog marks the two strategy games: ' + NEED.join(', '));
  if (parts.includes('desktop')) {
    const t = await open({ viewport: { width: 1280, height: 800 } });
    await homeAllowed(t.page, 'desktop');
    check((await facts(t.page)).handheld === false, 'desktop browser is not a handheld device');
    check(await t.page.locator('article.game .req').count() === 2 && await t.page.locator('article.game[data-blocked]').count() === 0, 'only those two cards carry the notice');
    check((await t.page.locator('.shelf-note').allTextContents()).join('|') === '데스크톱 컴퓨터에서 키보드와 마우스로 플레이해야 원활합니다.', 'the strategy heading carries the notice, the other headings none');
    await t.page.locator('.shelf').last().screenshot({ path: shots + '/desktop-home-shelf-ko.png' });
    for (const id of NEED) {
      await t.page.evaluate(() => { localStorage.removeItem('lgp.saveNotice'); localStorage.removeItem('lgp.kbmNotice'); });   // closing the strip is remembered per browser
      await playAllowed(t, id, 'desktop', true);
      check(await t.page.locator('#lgp-need').isVisible() && (await t.page.locator('#lgp-need').textContent()).includes('키보드와 마우스'), 'play page of ' + id + ' shows the notice line');
      await t.page.screenshot({ path: shots + '/desktop-play-' + id + '.png' });
      await t.page.click('#lgp-notice-close'); await t.page.reload();
      await t.page.waitForFunction(() => /\/app\/\?lang=/.test(document.getElementById('lgp-game').src));
      check(await t.page.locator('#lgp-notice').isHidden(), 'the notice strip stays closed after it was closed');
    }
    await t.page.goto(origin + '/play/' + REST[0] + '/'); await t.page.waitForFunction(() => document.getElementById('lgp-status').dataset.state === 'stSaved', null, { timeout: 60000 });
    check(await t.page.locator('#lgp-need').isHidden(), 'a game without the mark shows no such line (' + REST[0] + ')');
    await t.ctx.close();
  }
  if (parts.includes('allowed')) {
    const cases = [
      ['narrow desktop window (360 px)', { viewport: { width: 360, height: 640 } }],
      ['laptop with a touch screen and a trackpad', { userAgent: WINDOWS, viewport: { width: 1280, height: 800 }, hasTouch: true, init: withMouse }],
      ['narrow window on a laptop with a touch screen', { userAgent: WINDOWS, viewport: { width: 400, height: 700 }, hasTouch: true, init: withMouse }],
      ['Linux laptop with a touch screen and a mouse', { userAgent: LINUX, viewport: { width: 1366, height: 768 }, hasTouch: true, init: withMouse }],
      ['Mac (no touch screen)', { userAgent: MAC, viewport: { width: 1280, height: 800 }, init: () => Object.defineProperty(Navigator.prototype, 'platform', { get: () => 'MacIntel' }) }],
    ];
    for (const [what, options] of cases) {
      const t = await open(options); await homeAllowed(t.page, what);
      const f = await facts(t.page);
      check(!f.handheld && (!options.hasTouch || f.touch > 0 && f.fine), what + ': not a handheld device (touch points ' + f.touch + ', fine pointer ' + f.fine + ', width ' + f.width + ')');
      for (const id of NEED) await playAllowed(t, id, what);
      await t.ctx.close();
    }
  }
  if (parts.includes('handheld')) {
    const cases = [['Pixel 7', device('Pixel 7')], ['iPhone 14', device('iPhone 14')], ['iPad (gen 7)', device('iPad (gen 7)')], ['iPad Pro 11', device('iPad Pro 11')], ['Galaxy Tab S4', device('Galaxy Tab S4')],
      ['iPadOS as desktop Safari', ipados], ['iPadOS as desktop Safari with a trackpad', ipadosTrackpad], ['Android tablet in desktop-site mode', androidDesktopSite]];
    for (const [what, options] of cases) {
      const t = await open(options), file = what.replace(/[^A-Za-z0-9]+/g, '-').toLowerCase(); await home(t.page);
      const f = await facts(t.page); check(f.handheld, what + ': handheld device (touch points ' + f.touch + ', fine pointer ' + f.fine + ')');
      check(await t.page.locator('article.game').count() === 11, what + ': all eleven games are listed');
      for (const id of NEED) {
        const card = page => page.locator(`article.game[data-game="${id}"]`), c = card(t.page);
        check(await c.getAttribute('data-blocked') === '1' && await c.locator('a').count() === 0 && await c.locator('.btn[aria-disabled=true]').textContent() === '이 기기에서는 플레이 불가' && (await c.locator('.req').textContent()).includes('휴대폰·태블릿에서는 플레이할 수 없습니다'),
          what + ': ' + id + ' is listed, its button disabled with the reason');
      }
      check(await t.page.locator('article.game a.btn[href^="/play/"]').count() === 9 + 9 && await t.page.locator('article.game[data-blocked]').count() === 2, what + ': the other nine games keep their buttons');
      check(!await t.page.locator('#save-download').isDisabled() && !await t.page.locator('#save-upload').isDisabled(), what + ': save export and import stay available');
      await t.page.locator('.shelf').last().screenshot({ path: shots + '/blocked-home-' + file + '.png' });
      for (const id of NEED) {
        t.requests.length = 0; await t.page.goto(origin + '/play/' + id + '/'); await t.page.waitForSelector('#lgp-blocked:not([hidden])'); await t.page.waitForTimeout(1500);
        const text = await t.page.locator('#lgp-blocked').innerText();
        check(await t.page.locator('#lgp-game').isHidden() && !await t.page.locator('#lgp-game').getAttribute('src') && t.page.frames().every(fr => !fr.url().includes('/app/')), what + ': ' + id + ' is not started');
        check(text.includes('휴대폰과 태블릿에서는 플레이할 수 없습니다') && text.includes('키보드와 마우스') && text.includes('세이브에는 영향이 없습니다') && await t.page.locator('#lgp-blocked a[href="/"]').isVisible() && await t.page.locator('#lgp-notice').isHidden(),
          what + ': ' + id + ' says what is needed, that saves are not affected, and links home');
        check(await t.page.locator('#lgp-blocked a:not([href="/"]), #lgp-blocked button').count() === 0, what + ': no way around the message');
        check(gameFiles(t.requests, id).length === 0, what + ': no file of ' + id + ' was requested ' + JSON.stringify(gameFiles(t.requests, id).slice(0, 5)));
        if (id === NEED[0]) await t.page.screenshot({ path: shots + '/blocked-play-' + file + '.png' });
        // The game's own pages, opened directly, lead back to the message. Nothing of the game is loaded, except that the
        // browser may already have asked for the 17 KB script loader named in the inner page before the guard ran.
        for (const inner of ['app/', 'app/?lang=ko', 'app/game/index.html']) {
          t.requests.length = 0; await t.page.goto(origin + '/play/' + id + '/' + inner).catch(() => {}); await t.page.waitForURL(origin + '/play/' + id + '/'); await t.page.waitForSelector('#lgp-blocked:not([hidden])'); await t.page.waitForTimeout(1000);
          const got = gameFiles(t.requests, id).filter(p => p !== '/play/' + id + '/' + inner.split('?')[0] && p !== '/play/' + id + '/app/index.html' && p !== '/play/' + id + '/' + inner.split('?')[0].replace(/index\.html$/, ''));   // a host may answer index.html with a redirect to its folder
          check(got.every(p => p.endsWith('/app/game/wasm_exec.js')) && !got.some(p => /\.wasm|\/fonts\//.test(p)), what + ': ' + id + '/' + inner + ' goes back to the message, the game and its fonts are not requested ' + JSON.stringify(got.slice(0, 5)));
        }
      }
      await t.page.click('#lgp-blocked a[href="/"]'); await t.page.waitForURL(origin + '/'); check(true, what + ': the link leads back to the home page');
      await t.ctx.close();
    }
  }
  if (parts.includes('saves')) {
    const id = NEED[0], name = 'device-test.rsav', bytes = [1, 2, 3, 4, 5, 250, 251];
    const a = await open(device('Pixel 7')); await home(a.page);
    await a.page.evaluate(([id, name, bytes]) => window.lgpRts.store(id, [[name, new Uint8Array(bytes)]]), [id, name, bytes]);
    const [download] = await Promise.all([a.page.waitForEvent('download'), a.page.click('#save-download')]);
    const file = shots + '/' + download.suggestedFilename(); await download.saveAs(file);
    const saved = JSON.parse(fs.readFileSync(file, 'utf8'));
    check(saved.format === 'lucid-public-save' && saved.games[id]?.files?.[name] === Buffer.from(bytes).toString('base64'), 'phone: unified save file exported with the save of ' + id);
    await a.ctx.close();
    const b = await open(device('iPhone 14')); await home(b.page); b.page.on('dialog', d => d.accept());
    await b.page.setInputFiles('#save-upload', file);
    await b.page.waitForFunction(() => /적용했습니다|실패|아닙니다/.test(document.getElementById('save-status').textContent), null, { timeout: 120000 });
    const said = await b.page.locator('#save-status').textContent();
    const got = await b.page.evaluate(async ([id, name]) => { const f = await window.lgpRts.files(id); return f.has(name) ? [...f.get(name)] : null; }, [id, name]);
    check(!said.includes('실패') && JSON.stringify(got) === JSON.stringify(bytes), 'other phone: the file is imported and the save of ' + id + ' is stored (' + said + ')');
    check(gameFiles(b.requests, id).every(p => /migrate/.test(p)), 'importing requested no game file ' + JSON.stringify(gameFiles(b.requests, id).slice(0, 5)));
    await b.ctx.close(); fs.unlinkSync(file);
  }
  if (parts.includes('others')) {
    const t = await open(device('Pixel 7'));
    for (const id of REST) {
      const before = errors.length; await t.page.goto(origin + '/play/' + id + '/');
      await t.page.waitForFunction(() => document.getElementById('lgp-status').dataset.state === 'stSaved', null, { timeout: 90000 });
      const frame = t.page.frames().find(f => f.url().includes('/play/' + id + '/frame/'));
      check(!!frame && await t.page.locator('#lgp-blocked').isHidden() && await t.page.locator('#lgp-game').isVisible(), 'phone: ' + id + ' is not blocked');
      await frame.waitForFunction(() => document.body && document.body.innerText.trim().length > 30 && document.querySelectorAll('button, a, input, select').length > 0, null, { timeout: 90000 });
      check(errors.length === before, 'phone: ' + id + ' started, its first screen is drawn, no errors ' + JSON.stringify(errors.slice(before, before + 3)));
      await t.page.screenshot({ path: shots + '/phone-play-' + id + '.png' });
    }
    await t.ctx.close();
  }
  if (parts.includes('languages')) {
    const phone = { ...device('Pixel 7'), viewport: { width: 360, height: 740 } }, narrow = { viewport: { width: 360, height: 740 } };
    for (const lang of LANGS) {
      const t = await open(phone, 'en-GB'); await t.page.goto(origin + '/?lang=' + lang); await t.page.waitForSelector('#saves[data-ready="1"]');
      const shelf = t.page.locator('.shelf').last(), texts = await shelf.locator('.shelf-note, .req, .btn').allTextContents();
      check(texts.length === 5 && texts.every(s => s && !/^kbm/.test(s)) && texts.filter(s => s.includes(WORD[lang])).length === 3, lang + ' phone home: notice under the heading and reason on both cards');
      let bad = await fits(t.page, '.shelf'); check(bad.length === 0, lang + ' phone home: nothing overflows at 360 px ' + JSON.stringify(bad.slice(0, 4)));
      await shelf.scrollIntoViewIfNeeded(); await shelf.screenshot({ path: shots + '/lang-phone-home-' + lang + '.png' });
      for (const id of NEED) {
        await t.page.goto(origin + '/play/' + id + '/'); await t.page.waitForSelector('#lgp-blocked:not([hidden])');
        const said = await t.page.locator('#lgp-blocked').innerText();
        check(said.includes(WORD[lang]) && !/kbm/.test(said) && (await t.page.locator('#lgp-blocked').locator('h1, p').allTextContents()).every(s => s.trim().length >= 4), lang + ' phone play ' + id + ': message is translated');
        bad = await fits(t.page, '#lgp-bar, #lgp-blocked'); check(bad.length === 0, lang + ' phone play ' + id + ': nothing overflows at 360 px ' + JSON.stringify(bad.slice(0, 4)));
        if (id === NEED[0]) await t.page.screenshot({ path: shots + '/lang-phone-play-' + lang + '.png', fullPage: true });
      }
      await t.ctx.close();
      const d = await open(narrow, 'en-GB'); await d.page.goto(origin + '/?lang=' + lang); await d.page.waitForSelector('#saves[data-ready="1"]');
      const dshelf = d.page.locator('.shelf').last(), dtexts = await dshelf.locator('.shelf-note, .req').allTextContents();
      check(dtexts.length === 3 && dtexts.every(s => s.includes(WORD[lang])) && await dshelf.locator('a.btn').count() === 2, lang + ' narrow desktop home: notice under the heading and on both cards, play buttons live');
      bad = await fits(d.page, '.shelf'); check(bad.length === 0, lang + ' narrow desktop home: nothing overflows at 360 px ' + JSON.stringify(bad.slice(0, 4)));
      await dshelf.scrollIntoViewIfNeeded(); await dshelf.screenshot({ path: shots + '/lang-desktop-home-' + lang + '.png' });
      await d.page.goto(origin + '/play/' + NEED[1] + '/'); await d.page.waitForFunction(() => /\/app\/\?lang=/.test(document.getElementById('lgp-game').src));
      check(await d.page.locator('#lgp-need').isVisible() && (await d.page.locator('#lgp-need').textContent()).includes(WORD[lang]), lang + ' narrow desktop play: notice line shown');
      bad = await fits(d.page, '#lgp-bar, #lgp-notice'); check(bad.length === 0, lang + ' narrow desktop play: nothing overflows at 360 px ' + JSON.stringify(bad.slice(0, 4)));
      await d.page.screenshot({ path: shots + '/lang-desktop-play-' + lang + '.png' });
      await d.ctx.close();
    }
  }
  check(errors.length === 0, 'no page errors or failed requests ' + JSON.stringify(errors.slice(0, 5)));
} finally { await browser.close(); }
