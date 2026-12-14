// Home page check with Playwright Chromium: node tests/home.mjs [origin] [screenshot folder]
import { createRequire } from 'node:module';
const require = createRequire(process.env.PLAYWRIGHT_REQUIRE || import.meta.url);
const { chromium } = require('playwright');
const origin = process.argv[2] || 'http://127.0.0.1:8788', shots = process.argv[3] || '.';
const browser = await chromium.launch(), errors = [];
const check = (ok, what) => { if (!ok) throw Error('FAILED: ' + what); console.log('ok   ' + what); };
try {
  const ctx = await browser.newContext({ locale: 'ko-KR', viewport: { width: 1280, height: 900 } }), page = await ctx.newPage();
  page.on('pageerror', e => errors.push(String(e))); page.on('console', m => { if (m.type() === 'error') errors.push(m.text()); });
  await page.goto(origin + '/'); await page.waitForSelector('#saves[data-ready="1"]');
  check(await page.locator('article.game').count() === 12, 'twelve games listed');
  check(await page.locator('.shelf').count() === 3, 'three categories');
  check(await page.locator('article.game[data-requires="keyboard-mouse"] .req').count() === 2 && await page.locator('article.game[data-blocked]').count() === 0 && await page.locator('.shelf-note').count() === 1, 'the two strategy games say they need a keyboard and mouse, and stay playable on a desktop');
  check((await page.locator('.hero h1').textContent()).includes('열두'), 'Korean chosen from the browser language');
  check(await page.locator('meta[name=robots]').getAttribute('content') === 'noindex,nofollow', 'noindex while unreleased');
  await page.screenshot({ path: shots + '/home-ko.png', fullPage: true });
  for (const [code, word] of [['en', 'Twelve'], ['fr', 'Douze'], ['de', 'Zwölf'], ['es', 'Doce'], ['ja', '12本'], ['zh', '十二']]) {
    await page.selectOption('select[data-lgp-lang]', code);
    check((await page.locator('.hero h1').textContent()).includes(word), 'language ' + code);
  }
  await page.reload(); await page.waitForSelector('#saves[data-ready="1"]');
  check(await page.locator('html').getAttribute('lang') === 'zh-Hans', 'language choice is remembered');
  await page.selectOption('select[data-lgp-lang]', 'en'); await page.screenshot({ path: shots + '/home-en.png', fullPage: true });
  await page.click('#filters button:nth-child(4)'); check(await page.locator('article.game').count() === 2, 'category filter');
  const text = await page.content();
  check(!/private developer|비공개|chatgpt|lucid:lang/i.test(text), 'no private-edition wording');
  const phone = await browser.newContext({ locale: 'en-GB', viewport: { width: 390, height: 844 }, deviceScaleFactor: 2, isMobile: true }), p2 = await phone.newPage();
  await p2.goto(origin + '/'); await p2.waitForSelector('#saves[data-ready="1"]');
  check(await p2.evaluate(() => document.documentElement.scrollWidth <= innerWidth), 'no sideways scroll at phone width');
  await p2.screenshot({ path: shots + '/home-phone.png', fullPage: true });
  await p2.goto(origin + '/wiki/'); check(await p2.locator('#lgp-home, a[href="/"]').count() >= 1, 'wiki page links back to the home page');
  check((await (await ctx.request.get(origin + '/nope')).status()) === 404, 'unknown address gives 404');
  check(errors.length === 0, 'no page errors ' + errors.join(' | '));
} finally { await browser.close(); }
