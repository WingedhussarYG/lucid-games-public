// End-to-end check with the three voyage games (azure-voyage, bluewater-command, chronica-divina): play, export the
// unified save file, import it in a fresh browser and see it in the games.  node tests/voyage.mjs <origin> <work folder>
import { createRequire } from 'node:module';
import fs from 'node:fs';
const { chromium } = createRequire(process.env.PLAYWRIGHT_REQUIRE || import.meta.url)('playwright');
const origin = process.argv[2] || 'http://127.0.0.1:8792', work = process.argv[3] || '.';
const G = ['azure-voyage', 'bluewater-command', 'chronica-divina'];
const browser = await chromium.launch({ args: ['--use-gl=swiftshader', '--enable-unsafe-swiftshader'] });
const check = (ok, what) => { if (!ok) throw Error('FAILED: ' + what); console.log('ok   ' + what); };
const errors = [];
const watch = page => { page.on('pageerror', e => errors.push(String(e).slice(0, 200))); page.on('response', r => { if (r.status() >= 400) errors.push(r.status() + ' ' + r.url()); }); };
const gameFrame = page => page.frames().find(f => f !== page.mainFrame() && /\/play\/[a-z-]+\/(frame|app)\//.test(f.url()));
const bars = async page => { let n = 0; for (const f of page.frames()) n += await f.locator('#lgp-bar, #portable-bar, #lucid-bar').count().catch(() => 0); return n; };
const saved = page => page.waitForFunction(() => document.getElementById('lgp-status').dataset.state === 'stSaved', null, { timeout: 120000 });
async function open(page, slug, q = '') { await page.goto(origin + '/play/' + slug + '/' + q); await saved(page); await page.waitForTimeout(3000); return gameFrame(page); }
const body = f => f.locator('body').innerText();
const ACCOUNT = /로그인|로그아웃|계정 변경|계정별|서버 저장|ChatGPT|sign[ -]?in|log ?out/i;   // no accounts on the public site
const accountless = async (f, slug) => { const t = await body(f), m = t.match(ACCOUNT); check(!m, 'no sign-in or account wording in ' + slug + (m ? ': ' + t.slice(Math.max(0, m.index - 30), m.index + 30) : '')); };
try {
  const a = await browser.newContext({ locale: 'ko-KR', viewport: { width: 1280, height: 800 }, acceptDownloads: true }), page = await a.newPage(); watch(page);
  // 1. Azure Voyage: choose the first starting admiral
  let f = await open(page, G[0]);
  check(await bars(page) === 1, 'one home bar above ' + G[0]); await accountless(f, G[0]);
  await f.getByRole('button', { name: '이 제독으로 출항' }).first().click();
  await f.waitForFunction(() => !document.body.innerText.includes('제독을 선택하세요'), null, { timeout: 60000 }); await page.waitForTimeout(1500); await saved(page);
  const azText = (await body(f)); check(azText.includes('이사벨 데 로하스'), 'admiral chosen in ' + G[0]);
  await page.selectOption('select[data-lgp-lang]', 'en'); await page.waitForTimeout(2500); await saved(page); f = gameFrame(page);
  await f.waitForFunction(() => document.documentElement.lang.startsWith('en'), null, { timeout: 30000 });
  check((await page.locator('#lgp-home').textContent()).includes('Home') && !(await body(f)).includes('제독을 선택하세요'), 'language switch reaches the bar and the game, progress kept');
  await page.selectOption('select[data-lgp-lang]', 'ko'); await page.waitForTimeout(2500); await saved(page);
  await page.screenshot({ path: work + '/a-' + G[0] + '.png' });
  // 2. the other two: open, look, leave
  const seen = {};
  for (const slug of G.slice(1)) { f = await open(page, slug); check(await bars(page) === 1, 'one home bar above ' + slug); seen[slug] = (await body(f)).length; check(seen[slug] > 300, slug + ' rendered its first screen'); await accountless(f, slug); await page.screenshot({ path: work + '/a-' + slug + '.png' }); }
  // sandbox mode is separate
  f = await open(page, G[0], '?mode=sandbox'); check((await body(f)).length > 300 && await page.locator('#lgp-bar').innerText().then(t => /샌드박스/.test(t)), 'sandbox mode opens with its badge');
  await page.click('#lgp-home'); await page.waitForURL(origin + '/'); await page.waitForSelector('#saves[data-ready="1"]');
  const [download] = await Promise.all([page.waitForEvent('download'), page.click('#save-download')]);
  const file = work + '/' + download.suggestedFilename(); await download.saveAs(file);
  const data = JSON.parse(fs.readFileSync(file, 'utf8'));
  check(data.format === 'lucid-public-save' && data.edition === 'public', 'save file format (' + (fs.statSync(file).size / 1024 | 0) + ' KiB)');
  for (const slug of G) check(data.games[slug], 'save file holds ' + slug + ': ' + Object.keys(data.games[slug]).join(','));
  await a.close();
  // 3. another browser
  const b = await browser.newContext({ locale: 'ko-KR', viewport: { width: 1280, height: 800 }, acceptDownloads: true }), p2 = await b.newPage(); watch(p2);
  f = await open(p2, G[0]); check((await body(f)).includes('당신의 항해를 이끌 제독'), 'a fresh browser starts ' + G[0] + ' from the beginning');
  await p2.goto(origin + '/'); await p2.waitForSelector('#saves[data-ready="1"]');
  p2.on('dialog', d => d.accept());
  await p2.setInputFiles('#save-upload', file);
  await p2.waitForFunction(() => /적용했습니다|실패/.test(document.getElementById('save-status').textContent), null, { timeout: 180000 });
  const said = await p2.locator('#save-status').textContent(); check(!said.includes('실패'), 'upload applied: ' + said);
  f = await open(p2, G[0]); const t2 = await body(f);
  check(t2.includes('이사벨 데 로하스') && !t2.includes('당신의 항해를 이끌 제독'), 'imported voyage (chosen admiral) is in the game in the new browser');
  await p2.screenshot({ path: work + '/b-' + G[0] + '-imported.png' });
  for (const slug of G.slice(1)) { f = await open(p2, slug); check((await body(f)).length > 300, slug + ' runs on the imported save'); }
  await p2.goto(origin + '/'); await p2.waitForSelector('#saves[data-ready="1"]');
  const [d2] = await Promise.all([p2.waitForEvent('download'), p2.click('#save-download')]); const file2 = work + '/second-export.json'; await d2.saveAs(file2);
  const again = JSON.parse(fs.readFileSync(file2, 'utf8'));
  for (const slug of G) check(Object.keys(again.games[slug] || {}).join() === Object.keys(data.games[slug]).join(), 're-export from the new browser holds ' + slug);
  check(errors.length === 0, 'no page errors or failed requests ' + JSON.stringify(errors.slice(0, 5)));
} finally { await browser.close(); }
