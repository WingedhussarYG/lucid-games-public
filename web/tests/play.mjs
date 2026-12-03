// End-to-end check of browser play and the unified save file with Playwright Chromium.
//   node tests/play.mjs <origin> <work folder> [portable game id] [static game id, or - to skip the static game]
// The site must have been built with both games open. GAMES below says how each portable game starts a career.
import { createRequire } from 'node:module';
import fs from 'node:fs';
const { chromium } = createRequire(process.env.PLAYWRIGHT_REQUIRE || import.meta.url)('playwright');
const origin = process.argv[2] || 'http://127.0.0.1:8788', work = process.argv[3] || '.', P = process.argv[4] || 'pit-manager', S = (process.argv[5] || 'world-of-realms').replace(/^-$/, '');
const browser = await chromium.launch({ args: ['--use-gl=swiftshader', '--enable-unsafe-swiftshader'] });
const check = (ok, what) => { if (!ok) throw Error('FAILED: ' + what); console.log('ok   ' + what); };
const gameFrame = page => page.frames().find(f => f !== page.mainFrame() && /\/play\/[a-z-]+\/(frame|app)\//.test(f.url()));
const bars = async page => { let n = 0; for (const f of page.frames()) n += await f.locator('#lgp-bar, #portable-bar, #lucid-bar').count().catch(() => 0); return n; };
async function open(page, slug, query = '') {
  await page.goto(origin + '/play/' + slug + '/' + query);
  await page.waitForFunction(() => document.getElementById('lgp-status').dataset.state === 'stSaved', null, { timeout: 60000 });
  return gameFrame(page);
}
// How each portable game starts a career, and where it lists its save slots.
const GAMES = {
  'pit-manager': { api: '/api/saves', async start(frame) {        // name, then "start career"
    await frame.locator('input[type=text], input:not([type])').first().fill('E2E');
    await frame.getByRole('button', { name: /커리어 시작|Start career/ }).click(); } },
  'gridiron-manager': { api: '/api/saves', english: 'en-US', async start(frame) {   // name if asked, then "start career" with the default team
    await frame.getByPlaceholder(/이름 입력|Enter (your )?name|Name/).first().fill('E2E');
    await frame.getByRole('button', { name: /커리어 시작|Start career/ }).click(); } },
  'dugout-manager': { api: '/api/saves', async start(frame) {     // name, then "start career" with the default club
    await frame.locator('input[type=text], input:not([type])').first().fill('E2E');
    await frame.getByRole('button', { name: /커리어 시작|Start career/ }).click(); } },
  'touchline-manager': { api: '/api/saves', async start(frame) {  // slot 1, then take the default club job
    await frame.getByRole('button', { name: /SLOT 01/ }).click();
    await frame.getByRole('button', { name: /감독으로 부임하기|Take the job|Become manager/ }).click(); } },
  'e-champion-manager': { api: '/api/careers', async start(frame) { // "new career", then start with the first club in slot 1
    await frame.getByRole('button', { name: /^새 커리어$|^New career$/ }).click();
    await frame.getByRole('button', { name: /커리어 시작|Start career/ }).click(); } },
  // one group profile per player, created on first visit at week 1: progress is a saved week advance
  'sports-empire': { api: '/api/empire', list: j => j.state?.week > 1 ? ['week ' + j.state.week] : [], async start(frame) {
    await frame.getByRole('button', { name: /^(1주 진행|Advance 1 week|1 week)$/ }).click(); } },
};
if (!GAMES[P]) throw Error('tests/play.mjs does not know how to start ' + P);
const EN = GAMES[P].english || 'en-GB';   // the English the game uses (Gridiron: en-US)
async function start(frame) {
  await GAMES[P].start(frame);
  // poll from here: a waitForFunction predicate that returns a promise counts as true at once
  for (let i = 0; i < 120 && !(await slots(frame).catch(() => [])).length; i++) await frame.page().waitForTimeout(500);
}
const failed = [], errors = [], watch = page => { page.on('response', r => { if (r.status() >= 400) failed.push(r.status() + ' ' + new URL(r.url()).pathname); }); page.on('pageerror', e => errors.push(String(e).slice(0, 200))); };
// share of Hangul among the letters of the game frame, and the Korean lines that are left
async function english(frame) {
  const t = await frame.locator('body').innerText(), ko = (t.match(/[가-힣]/g) || []).length, latin = (t.match(/[A-Za-z]/g) || []).length;
  return { ko, latin, left: [...new Set(t.split('\n').filter(l => /[가-힣]/.test(l) && l.trim() !== '한국어').map(l => l.trim().slice(0, 40)))] };
}
const slots = async frame => { const j = await frame.evaluate(async api => (await fetch(api)).json(), GAMES[P].api); return GAMES[P].list ? GAMES[P].list(j) : j.slots.map(s => s.slot); };
try {
  { // first screen (slot choice / new career) for a browser set to English, before any career exists
    const e = await browser.newContext({ locale: EN, viewport: { width: 1280, height: 800 } }), pe = await e.newPage(); watch(pe);
    const fe = await open(pe, P); await fe.waitForFunction(en => document.documentElement.lang === en, EN, { timeout: 30000 }); await pe.waitForTimeout(3000);
    const r = await english(fe); await pe.screenshot({ path: work + '/first-screen-en.png' });
    if (r.left.length) console.log('note Korean left on the English first screen: ' + JSON.stringify(r.left.slice(0, 10)));
    check(r.latin > 60 && r.ko / (r.ko + r.latin) < 0.05, 'first screen is in English for an English browser (' + r.ko + ' Hangul of ' + (r.ko + r.latin) + ' letters)');
    await e.close(); }
  const a = await browser.newContext({ locale: 'ko-KR', viewport: { width: 1280, height: 800 }, acceptDownloads: true }), page = await a.newPage(); watch(page);
  let frame = await open(page, P);
  check(await bars(page) === 1, 'exactly one home bar above ' + P);
  check((await page.locator('#lgp-home').textContent()).includes('홈으로'), 'bar offers "home"');
  check((await frame.evaluate(() => document.documentElement.lang)).startsWith('ko'), 'game follows the browser language');
  { const t = await frame.locator('body').innerText(), m = t.match(/로그인|로그아웃|계정 변경|계정별|서버 저장|ChatGPT/); check(!m, 'no sign-in or account wording in ' + P + (m ? ': ' + t.slice(Math.max(0, m.index - 30), m.index + 30) : '')); }
  await start(frame); const made = await slots(frame); check(made.length === 1, 'career started in ' + P + ' (slots ' + JSON.stringify(made) + ')');
  await page.selectOption('select[data-lgp-lang]', 'en'); await page.waitForTimeout(1500);
  await page.waitForFunction(() => document.getElementById('lgp-status').dataset.state === 'stSaved'); frame = gameFrame(page);
  await frame.waitForFunction(en => document.documentElement.lang === en, EN, { timeout: 30000 });
  check((await page.locator('#lgp-home').textContent()).includes('Home'), 'language switch reaches the bar and the game');
  { await page.waitForTimeout(4000); const { ko, latin, left } = await english(frame);
    if (left.length) console.log('note Korean left on the English career screen: ' + JSON.stringify(left.slice(0, 10)));
    check(latin > 300 && ko / (ko + latin) < 0.05, 'career screen is in English (' + ko + ' Hangul of ' + (ko + latin) + ' letters)'); }
  check((await slots(frame)).length === 1, 'progress survives the reload');
  await frame.evaluate(() => { location.href = '/'; }); await page.waitForURL(origin + '/'); await page.waitForSelector('#saves[data-ready="1"]');
  check(page.frames().length === 1 && await bars(page) === 0, 'a game that navigates home does not nest the site inside the frame');
  await page.goto(origin + '/play/' + P + '/frame/?mode=player'); await page.waitForURL(origin + '/play/' + P + '/?mode=player');
  check(await bars(page) === 1, 'opening the inner frame address directly returns to the page with the bar');
  if (S) {
  frame = await open(page, S);
  check(await bars(page) === 1, 'exactly one home bar above ' + S);
  const engine = await page.waitForFunction(() => { const d = document.getElementById('lgp-game').contentDocument?.documentElement.dataset.engine; return d === 'ready' || d === 'error' ? d : false; }, null, { timeout: 180000 }).then(h => h.jsonValue()).catch(() => 'timeout');
  console.log('note ' + S + ' engine state: ' + engine + (engine === 'ready' ? '' : ' (WebGL in headless Chromium may be unavailable)'));
  await page.evaluate(() => window.lucidRTSStorage.write('e2e-marker.rsav', new TextEncoder().encode('marker-1')));
  await page.screenshot({ path: work + '/play-' + S + '.png' });
  }
  await page.click('#lgp-home'); await page.waitForURL(origin + '/'); await page.waitForSelector('#saves[data-ready="1"]');
  const [download] = await Promise.all([page.waitForEvent('download'), page.click('#save-download')]);
  const file = work + '/' + download.suggestedFilename(); await download.saveAs(file);
  check(/^Lucid-Public-Saves-\d{4}-\d\d-\d\d\.lpsave\.json$/.test(download.suggestedFilename()), 'save file name ' + download.suggestedFilename());
  const data = JSON.parse(fs.readFileSync(file, 'utf8'));
  check(data.format === 'lucid-public-save' && data.edition === 'public' && data.version === 1, 'save file format');
  check(data.games[P]?.saves.length === 1 && data.games[P].saves[0].format === 'lucid-public-slot' && (!S || data.games[S]?.files['e2e-marker.rsav']), 'save file holds ' + (S ? 'both games' : P));
  await a.close();
  // a different browser: nothing stored yet
  const b = await browser.newContext({ locale: 'ko-KR', viewport: { width: 1280, height: 800 } }), p2 = await b.newPage(); watch(p2);
  await p2.goto(origin + '/'); await p2.waitForSelector('#saves[data-ready="1"]');
  const bad = work + '/private-format.json'; fs.writeFileSync(bad, JSON.stringify({ ...data, format: 'unknown-save-format' }));
  await p2.setInputFiles('#save-upload', bad); await p2.waitForFunction(() => /아닙니다/.test(document.getElementById('save-status').textContent));
  check(true, 'a file in another edition\'s format is refused');
  p2.on('dialog', d => d.accept());
  await p2.setInputFiles('#save-upload', file);
  await p2.waitForFunction(() => /적용했습니다/.test(document.getElementById('save-status').textContent), null, { timeout: 120000 });
  const said = await p2.locator('#save-status').textContent(); check(!said.includes('실패'), 'upload applied: ' + said);
  frame = await open(p2, P); await frame.waitForFunction(() => window.__lgpWeb?.ready, null, { timeout: 60000 });
  check(JSON.stringify(await slots(frame)) === JSON.stringify(made), 'imported career is in the game in the new browser');
  await p2.screenshot({ path: work + '/play-' + P + '-imported.png' });
  if (S) { await open(p2, S);
  check(await p2.evaluate(() => new TextDecoder().decode(window.lucidRTSStorage.read('e2e-marker.rsav'))) === 'marker-1', 'imported strategy save file is in the game in the new browser'); }
  const p3 = await b.newPage(); await p3.goto(origin + '/play/' + P + '/');
  await p3.frameLocator('#lgp-game').locator('pre').waitFor({ timeout: 30000 }).catch(() => {});
  await p2.goto(origin + '/play/' + P + '/'); await p2.waitForTimeout(3000);
  const texts = await Promise.all([p2, p3].map(p => p.frameLocator('#lgp-game').locator('body').innerText().catch(() => '')));
  check(texts.some(t => t.includes('다른 탭')), 'the same game in a second tab is refused instead of overwriting saves');
  check(failed.length === 0, 'no failed requests ' + JSON.stringify(failed.slice(0, 5)));
  check(errors.length === 0, 'no page errors ' + JSON.stringify(errors.slice(0, 5)));
} finally { await browser.close(); }
