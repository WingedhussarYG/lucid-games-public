// Google Drive saves (runtime/drive.mjs) with Playwright Chromium, against a fake Google: the sign-in script and the Drive
// REST API are answered here (an in-memory Drive), so no Google account or network is needed.
//   node tests/drive.mjs <origin of a build with a googleClientId> [origin of a build without it] [strategy game id] [portable game id, or -]
// The build must have the strategy game open (default world-of-realms; its saves are plain files, easy to set from here)
// and the portable game (default pit-manager: a career is started in it to check the prompt on opening a game, which
// goes through the transfer page's import).
import { createRequire } from 'node:module';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
const { chromium } = createRequire(process.env.PLAYWRIGHT_REQUIRE || import.meta.url)('playwright');
const origin = process.argv[2] || 'http://127.0.0.1:8788', plain = process.argv[3] || '', S = process.argv[4] || 'world-of-realms', P = (process.argv[5] || 'pit-manager').replace(/^-$/, '');
const SCOPE = 'https://www.googleapis.com/auth/drive.file', FILE = S + '.lpsave.json', FOLDER_TYPE = 'application/vnd.google-apps.folder';
const browser = await chromium.launch({ args: ['--use-gl=swiftshader', '--enable-unsafe-swiftshader'] });
let checks = 0;
const check = (ok, what) => { if (!ok) throw Error('FAILED: ' + what); checks++; console.log('ok   ' + what); };
const errors = [], outside = [];
// ---- fake Google ----
const GIS = `(() => {
  const o = {
    initTokenClient(cfg) { window.__gisConfig = { client_id: cfg.client_id, scope: cfg.scope };
      return { requestAccessToken(opts) { window.__gisPrompt = opts && opts.prompt; window.__gisAsked = (window.__gisAsked || 0) + 1; const mode = window.__gisMode || 'ok';
        setTimeout(() => {
          if (mode === 'popup') cfg.error_callback && cfg.error_callback({ type: 'popup_failed_to_open' });
          else if (mode === 'closed') cfg.error_callback && cfg.error_callback({ type: 'popup_closed' });
          else if (mode === 'cookies') cfg.error_callback && cfg.error_callback({ type: 'unknown' });
          else if (mode === 'deny') cfg.callback({ error: 'access_denied' });
          else cfg.callback({ access_token: 'fake-token-' + Date.now() + '-' + Math.random().toString(36).slice(2), expires_in: window.__gisExpires || 3599, scope: cfg.scope, token_type: 'Bearer' });
        }, 50); } }; },
    hasGrantedAllScopes(r, ...s) { return s.every(x => String(r.scope || '').split(' ').includes(x)); },
    revoke(token, done) { fetch('https://www.googleapis.com/__fake/revoke', { method: 'POST', body: token }).then(() => done && done({ successful: true })); },
  };
  window.google = { accounts: { oauth2: o } };
})();`;
const drive = { files: new Map(), next: 1, revoked: [], killedBefore: 0, scripts: 0, uploads: [], deleted: [] };
const CORS = { 'Access-Control-Allow-Origin': '*', 'Access-Control-Allow-Headers': 'Authorization, Content-Type', 'Access-Control-Allow-Methods': 'GET, POST, PATCH, DELETE, OPTIONS' };
const reply = (route, status, body, type = 'application/json') => route.fulfill({ status, headers: { ...CORS, 'Content-Type': type }, body: typeof body === 'string' ? body : JSON.stringify(body) });
function matches(f, q) {
  if (/trashed=false/.test(q) && f.trashed) return false;
  const p = /'([^']+)' in parents/.exec(q); if (p && !f.parents.includes(p[1])) return false;
  const n = /name='([^']+)'/.exec(q); if (n && f.name !== n[1]) return false;
  const m = /mimeType='([^']+)'/.exec(q); if (m && f.mimeType !== m[1]) return false;
  const a = /appProperties has \{ key='([^']+)' and value='([^']+)' \}/.exec(q); if (a && f.appProperties?.[a[1]] !== a[2]) return false;
  return true;
}
const row = f => ({ id: f.id, name: f.name, appProperties: f.appProperties, size: String(Buffer.byteLength(f.content || '')), createdTime: f.createdTime });
const multipart = (req) => { const b = /boundary=(\S+)/.exec(req.headers()['content-type'])[1], parts = req.postData().split('--' + b); const body = s => s.slice(s.indexOf('\r\n\r\n') + 4).replace(/\r\n$/, ''); return { meta: JSON.parse(body(parts[1])), content: body(parts[2]) }; };
const add = f => { const id = 'f' + drive.next++; drive.files.set(id, { id, parents: [], content: '', trashed: false, createdTime: new Date().toISOString(), ...f }); return id; };
async function googleapis(route) {
  const req = route.request(), u = new URL(req.url()), method = req.method();
  if (method === 'OPTIONS') return route.fulfill({ status: 204, headers: CORS });
  if (u.pathname === '/__fake/revoke') { drive.revoked.push(req.postData()); return reply(route, 200, {}); }
  const token = /^Bearer (fake-token-(\d+)-\w+)$/.exec(req.headers()['authorization'] || '');
  if (!token || Number(token[2]) < drive.killedBefore || drive.revoked.includes(token[1])) return reply(route, 401, { error: { code: 401, message: 'Invalid Credentials' } });
  let m;
  if (method === 'GET' && u.pathname === '/drive/v3/files') return reply(route, 200, { files: [...drive.files.values()].filter(f => matches(f, u.searchParams.get('q') || '')).map(row) });
  if (method === 'GET' && (m = /^\/drive\/v3\/files\/([^/]+)$/.exec(u.pathname))) {
    const f = drive.files.get(m[1]); if (!f) return reply(route, 404, { error: { code: 404 } });
    return u.searchParams.get('alt') === 'media' ? reply(route, 200, f.content, f.mimeType) : reply(route, 200, { id: f.id, trashed: f.trashed });
  }
  if (method === 'POST' && u.pathname === '/drive/v3/files') return reply(route, 200, { id: add(JSON.parse(req.postData())) });
  if (method === 'PATCH' && (m = /^\/drive\/v3\/files\/([^/]+)$/.exec(u.pathname))) {
    const f = drive.files.get(m[1]), meta = JSON.parse(req.postData() || '{}'); if (!f) return reply(route, 404, {});
    const addP = u.searchParams.get('addParents'), removeP = u.searchParams.get('removeParents');
    if (removeP) f.parents = f.parents.filter(p => !removeP.split(',').includes(p)); if (addP) f.parents.push(...addP.split(','));
    Object.assign(f, meta, { appProperties: { ...f.appProperties, ...meta.appProperties } }); return reply(route, 200, { id: f.id });
  }
  if (method === 'DELETE' && (m = /^\/drive\/v3\/files\/([^/]+)$/.exec(u.pathname))) {
    if (!drive.files.delete(m[1])) return reply(route, 404, {}); drive.deleted.push(m[1]); return route.fulfill({ status: 204, headers: CORS, body: '' });
  }
  if (u.pathname.startsWith('/upload/drive/v3/files') && u.searchParams.get('uploadType') === 'multipart') {
    if (drive.full) return reply(route, 403, { error: { code: 403, message: 'The user\'s Drive storage quota has been exceeded.', errors: [{ domain: 'usageLimits', reason: 'storageQuotaExceeded' }] } });
    const { meta, content } = multipart(req);
    if (method === 'POST') { const id = add({ ...meta, content }); drive.uploads.push({ id, name: meta.name, at: Date.now() }); return reply(route, 200, { id }); }
    if (method === 'PATCH' && (m = /^\/upload\/drive\/v3\/files\/([^/]+)$/.exec(u.pathname))) {
      const f = drive.files.get(m[1]); if (!f) return reply(route, 404, {});
      Object.assign(f, meta, { appProperties: { ...f.appProperties, ...meta.appProperties }, content }); drive.uploads.push({ id: f.id, name: f.name, at: Date.now() }); return reply(route, 200, { id: f.id });
    }
  }
  return reply(route, 400, { error: { code: 400, message: 'fake drive: unhandled ' + method + ' ' + u.pathname } });
}
async function context(locale = 'ko-KR') {
  const ctx = await browser.newContext({ locale, viewport: { width: 1280, height: 900 } });
  await ctx.route(u => !u.href.startsWith(origin) && !(plain && u.href.startsWith(plain)), async route => {
    const u = new URL(route.request().url());
    if (u.href === 'https://accounts.google.com/gsi/client') { drive.scripts++; return route.fulfill({ status: 200, contentType: 'text/javascript', body: GIS }); }
    if (u.host === 'www.googleapis.com') return googleapis(route);
    outside.push(u.href); return route.abort();
  });
  return ctx;
}
// dialogs: every message is logged in page.dialogs; page.plan says how to answer the next ones ('accept' when empty)
function watch(page) {
  page.dialogs = []; page.plan = [];
  page.on('pageerror', e => errors.push(page.url() + ': ' + e));
  // a 401 or 403 from Drive is logged by the browser as a failed resource; both are part of the test
  page.on('console', m => { if (m.type() === 'error' && !/status of 40[13]/.test(m.text())) errors.push(page.url() + ': ' + m.text()); });
  page.on('dialog', d => { page.dialogs.push(d.message()); (page.plan.shift() || 'accept') === 'accept' ? d.accept() : d.dismiss(); });
  return page;
}
const home = async (page, o = origin) => { await page.goto(o + '/'); await page.waitForSelector('#saves[data-ready="1"]'); };
const status = page => page.locator('#drive-status').textContent();
const settle = page => page.waitForFunction(() => !document.body.classList.contains('busy') && !/맞추는 중/.test(document.getElementById('drive-status').textContent), null, { timeout: 300000 });
const live = () => [...drive.files.values()].filter(f => !f.trashed);
const named = name => live().find(f => f.name === name);
const content = name => JSON.parse(named(name).content);
const fileOf = (f, n = 'e2e-marker.rsav') => { const b = JSON.parse(f.content).games[S]?.files[n]; return b === undefined ? undefined : Buffer.from(b, 'base64').toString(); };
const marker = (n = 'e2e-marker.rsav') => fileOf(named(FILE), n);
const mainFolder = () => live().find(f => f.mimeType === FOLDER_TYPE && f.appProperties?.lgp === 'public-saves');
const backupFolders = () => live().filter(f => f.mimeType === FOLDER_TYPE && f.appProperties?.lgp === 'backups');
const backups = (game = S, mode = 'player') => live().filter(f => f.appProperties?.lgp === 'backup' && f.appProperties.game === game && f.appProperties.mode === mode);
const uploadsOf = (name = FILE) => drive.uploads.filter(u => u.name === name).length;
const local = (page, n = 'e2e-marker.rsav') => page.evaluate(async ([s, n]) => { const f = (await window.lgpRts.files(s)).get(n); return f ? new TextDecoder().decode(f) : null; }, [S, n]);
const setLocal = (page, text, n = 'e2e-marker.rsav') => page.evaluate(async ([s, t, n]) => window.lgpRts.store(s, [[n, new TextEncoder().encode(t)]]), [S, text, n]);
const backdate = (page, n = 'e2e-marker.rsav') => page.evaluate(([s, n]) => { const t = JSON.parse(localStorage.getItem('lgp.rtsTimes.' + s)); t[n] = '2020-01-01T00:00:00.000Z'; localStorage.setItem('lgp.rtsTimes.' + s, JSON.stringify(t)); }, [S, n]);
const gameWrite = (page, text, n = 'e2e-marker.rsav') => page.evaluate(([t, n]) => window.lucidRTSStorage.write(n, new TextEncoder().encode(t)), [text, n]);
const saved = page => page.waitForFunction(() => document.getElementById('lgp-status').dataset.state === 'stSaved', null, { timeout: 60000 });
async function play(page, slug = S) { await page.goto(origin + '/play/' + slug + '/'); await saved(page); }
const bar = page => page.locator('#lgp-drive').getAttribute('data-state');
const leave = page => page.evaluate(() => dispatchEvent(new PageTransitionEvent('pagehide')));
const backHome = async page => { await page.click('#lgp-home'); await page.waitForURL(origin + '/'); await page.waitForSelector('#saves[data-ready="1"]'); };
const until = async (fn, what, n = 80) => { for (let i = 0; i < n; i++) { if (await fn()) return true; await new Promise(r => setTimeout(r, 250)); } throw Error('FAILED (timeout): ' + what); };
const stamp = ms => new Date(ms).toISOString().replace(/[-:]/g, '').replace(/\.\d+Z$/, 'Z');
const unified = (id, files) => JSON.stringify({ format: 'lucid-public-save', version: 1, edition: 'public', games: { [id]: { files } } });
const OVERWRITE = '드라이브에 이 기기보다 새 기록이 있습니다. 그래도 덮어쓸까요?';
try {
  if (plain) {
    const c0 = await context(), p0 = watch(await c0.newPage()); const before = drive.scripts;
    await home(p0, plain);
    check(await p0.locator('#drive').isHidden() && await p0.locator('#drive-connect').isHidden(), 'without a client ID the Drive section is hidden');
    await p0.goto(plain + '/play/' + S + '/'); await saved(p0);
    check(await p0.locator('#lgp-drive').isHidden(), 'without a client ID the game bar has no Drive button');
    check(drive.scripts === before && !outside.length, 'without a client ID nothing is loaded from Google or any other site');
    await c0.close();
  }
  // ---- browser A ----
  const a = await context(), pa = watch(await a.newPage());
  await home(pa);
  check(await pa.locator('#drive').isVisible() && await pa.locator('#drive-connect').isVisible() && await pa.locator('#drive-match').isHidden(), 'with a client ID the home page offers "구글 드라이브 연결"');
  check(await pa.locator('#drive-reconnect, #drive-save, #drive-sync').count() === 0, 'the old buttons (다시 연결, 지금 구글 드라이브에 저장, 지금 동기화) are gone');
  check(drive.scripts === 0, 'Google\'s script is not loaded before the visitor presses connect');
  check(/저장 공간/.test(await pa.locator('#drive [data-t=driveSpace]').textContent()) && await pa.locator('#drive [data-t=driveSpace]').isVisible(), 'next to the Drive buttons: a line on the Google storage space it needs');
  check(!(await pa.locator('#saves').textContent()).includes('클라우드') && await pa.locator('#storage').count() === 0 && await pa.locator('#saves a[href="#downloads"]').count() === 0, 'one save section: no separate notice, no download button in it');
  check(await pa.locator('a[href="/saves/"]').count() === 1 && await pa.locator('footer a[href="/saves/"]').count() === 0
    && await pa.evaluate(() => { const l = document.querySelector('#saves a[href="/saves/"]'), d = document.getElementById('drive'); return !!l && !!(l.compareDocumentPosition(d) & Node.DOCUMENT_POSITION_FOLLOWING) && l.classList.contains('guide-link'); }),
    'one link to the page on how saves work, prominent and directly above the Google Drive block; none in the footer');
  // the guide: only inside the Drive section, in seven languages, naming the real buttons
  check(await pa.locator('#drive-guide').isVisible() && await pa.locator('[data-t^=driveGuide]').count() === 6 && await pa.locator('#drive [data-t^=driveGuide]').count() === 6, 'the guide "구글 드라이브로 세이브 지키기" is inside the Google Drive section, and nowhere else');
  for (const lang of ['ko', 'en', 'fr', 'de', 'es', 'ja', 'zh']) {
    await pa.selectOption('select[data-lgp-lang]', lang);
    const g = await pa.evaluate(() => Object.fromEntries([...document.querySelectorAll('#drive-guide [data-t]')].map(e => [e.dataset.t, e.textContent])));
    const connect = await pa.locator('#drive-connect').textContent(), match = await pa.locator('#drive-match').textContent(), load = await pa.evaluate(() => window.lgpI18n.t('driveLoad')), again = await pa.evaluate(() => window.lgpI18n.t('driveBarAsk'));
    const quoted = (g.driveGuideTip1.match(/[“"«„「](.+?)[”"»“」]/) || [])[1]?.trim();
    check(Object.values(g).every(t => t.length > 10) && g.driveGuide1.includes('[' + connect + ']') && g.driveGuide3.includes('[' + connect + ']') && g.driveGuide3.includes('[' + load + ']')
      && quoted && again.includes(quoted) && !/4\s?(초|s\b|Sek|秒)/.test(Object.values(g).join(' ')) && (await pa.locator('#saves .guide-link').textContent()).trim().length > 4,
      `guide in ${lang}: names the real buttons [${connect}] and [${load}] and the bar's "${quoted}"; the button to sync is "${match}"`);
  }
  await pa.selectOption('select[data-lgp-lang]', 'ko');
  check(!/4초|지금 구글 드라이브에 저장|지금 동기화/.test(await pa.locator('main').innerText()), 'no old text about 4 seconds or the old buttons on the home page');
  { const g = await a.newPage(); watch(g); await g.goto(origin + '/saves/'); const t = await g.locator('main').innerText();
    check(await g.locator('.warn').count() === 4 && t.includes('저장 공간') && t.includes('Gmail') && t.includes('Lucid Games Public') && t.includes('drive.file') && t.includes('.sandbox.lpsave.json') && t.includes('창이나 탭을 닫는 것') && t.includes('closing a normal window')
      && t.includes('드라이브와 맞추기') && t.includes('Sync with Drive') && t.includes('백업') && t.includes('2분') && t.includes('2 minutes') && !/4초|지금 구글 드라이브에 저장|지금 동기화|Save to Google Drive now|4 seconds/.test(t),
      'the saves page loads with its warning boxes, the Drive folder, backup folder and file names, and describes the new buttons, in Korean and English');
    await g.goto(origin + '/privacy/'); const pv = await g.locator('main').innerText();
    check(pv.includes('sessionStorage') && /1시간/.test(pv) && /about an hour/.test(pv) && !/메모리에만|browser's memory/.test(pv), 'the privacy page says the token is kept in sessionStorage for about an hour (ko and en)');
    await g.close(); }
  for (const [mode, word, what] of [['popup', '팝업을 허용', 'a blocked pop-up'], ['deny', '허용되지 않았습니다', 'refused consent'], ['cookies', '서드 파티 쿠키', 'blocked third-party cookies'], ['closed', '닫혔습니다', 'a closed Google window']]) {
    await pa.evaluate(m => { window.__gisMode = m; }, mode); await pa.click('#drive-connect');
    await pa.waitForFunction(w => document.getElementById('drive-status').textContent.includes(w), word);
    check(await pa.locator('#drive-connect').isVisible() && await pa.locator('#save-download').isEnabled() && await pa.evaluate(() => localStorage.getItem('lgp.drive') === null && sessionStorage.getItem('lgp.drive.token') === null), `${what} shows a clear message and leaves the rest working`);
  }
  await pa.evaluate(() => { window.__gisMode = 'ok'; }); await pa.click('#drive-connect'); await settle(pa);
  const cfg = await pa.evaluate(() => window.__gisConfig);
  check(cfg.scope === SCOPE && /^\d+-\w+\.apps\.googleusercontent\.com$/.test(cfg.client_id), 'the token is asked for the configured client ID with scope drive.file only: ' + JSON.stringify(cfg));
  check(live().filter(f => f.mimeType === FOLDER_TYPE).length === 1 && mainFolder().name === 'Lucid Games Public', 'connecting creates the "Lucid Games Public" folder (and no backup folder yet)');
  check(await pa.locator('#drive-match').isVisible() && await pa.locator('#drive-disconnect').isVisible() && await pa.locator('#drive-connect').isHidden() && /연결됨/.test(await status(pa)), 'connected: "드라이브와 맞추기" and "연결 해제": ' + await status(pa));
  const kept = await pa.evaluate(() => ({ local: JSON.stringify({ ...localStorage }), session: sessionStorage.getItem('lgp.drive.token') }));
  check(!kept.local.includes('fake-token') && JSON.parse(kept.session).token.startsWith('fake-token-') && JSON.parse(kept.session).expires > Date.now() + 50 * 60000, 'the token is kept in sessionStorage for its lifetime, never in localStorage');
  // ---- the sign-in carries to the game page; uploads are throttled ----
  await play(pa);
  await pa.waitForFunction(() => document.getElementById('lgp-drive').dataset.state, null, { timeout: 20000 });
  check(await bar(pa) !== 'driveBarAsk' && await pa.locator('#lgp-drive-now').count() === 0 && drive.scripts === 1, 'the game page uses the home page\'s sign-in at once (no second sign-in, no "Save to Drive now"): ' + await bar(pa));
  await pa.waitForTimeout(2500);
  const u0 = uploadsOf();
  for (const t of ['marker-1', 'marker-2', 'marker-3']) { await gameWrite(pa, t); await saved(pa); await pa.waitForTimeout(1200); }
  await pa.waitForTimeout(4000);
  const during = uploadsOf() - u0;
  check(during <= 1, `while playing, at most one upload per 2 minutes: ${during} upload(s) for three saves`);
  await leave(pa); await until(() => named(FILE) && marker() === 'marker-3', 'upload on leaving');
  check(uploadsOf() - u0 - during === 1, 'leaving the game uploads once more, with the last save');
  const up = named(FILE);
  check(up.parents[0] === mainFolder().id && up.appProperties.game === S && up.appProperties.mode === 'player' && content(FILE).format === 'lucid-public-save' && content(FILE).edition === 'public' && content(FILE).games[S].times['e2e-marker.rsav'],
    `the save is uploaded as ${FILE} in the folder, in the unified save format (with when each file was saved)`);
  await backHome(pa);
  check(await pa.locator('#drive-match').isVisible() && /연결됨/.test(await status(pa)), 'back on the home page the sign-in is still there');
  // ---- browser B: another device ----
  const b = await context(), pb = watch(await b.newPage());
  await home(pb); await pb.click('#drive-connect'); await settle(pb);
  check((pb.dialogs.at(-1) || '').includes('바꿉니다') && await local(pb) === 'marker-3', 'a second device asks with the usual import confirmation, then loads the save from Drive');
  check((await pb.locator('#save-status').textContent()).includes('적용했습니다'), 'the import went through the usual checks: ' + await pb.locator('#save-status').textContent());
  const rowB = pb.locator(`#drive-games li[data-game="${S}"]`);
  check(/드라이브 .+ \/ 이 기기 .+ · 같음/.test(await rowB.textContent()) && /드라이브 사용량: 세이브 [\d.]+MB · 백업 0개/.test(await pb.locator('#drive-usage').textContent()), 'per game: "드라이브 hh:mm / 이 기기 hh:mm" and which side is newer, and the Drive usage: ' + await rowB.textContent() + ' | ' + await pb.locator('#drive-usage').textContent());
  await pb.click('#drive-match'); await settle(pb);
  check(/같습니다/.test(await status(pb)), 'matched again: nothing to do: ' + await status(pb));
  // ---- opening a game when Drive is newer ----
  await play(pa); await gameWrite(pa, 'marker-A1'); await saved(pa); await leave(pa); await until(() => marker() === 'marker-A1', 'A uploads');
  await pb.goto(origin + '/play/' + S + '/');
  await pb.waitForSelector('#lgp-ask:not([hidden])', { timeout: 30000 });
  check(/^드라이브에 더 최근 세이브가 있습니다 \(.*\d.*\)\. 불러올까요\?$/.test(await pb.locator('#lgp-ask-text').textContent()) && await pb.locator('#lgp-ask-load').textContent() === '불러오기' && await pb.locator('#lgp-ask-keep').textContent() === '이 기기 것 유지'
    && !(await pb.locator('#lgp-status').getAttribute('data-state')) && !(await pb.locator('#lgp-game').getAttribute('src')),
    'opening the game on the other device asks before the game loads its save: ' + await pb.locator('#lgp-ask-text').textContent());
  await pb.click('#lgp-ask-load'); await saved(pb);
  check(await local(pb) === 'marker-A1' && await pb.evaluate(() => new TextDecoder().decode(window.lucidRTSStorage.read('e2e-marker.rsav'))) === 'marker-A1' && /불러왔습니다/.test(await pb.locator('#lgp-drive-note').textContent()), '"불러오기" loads Drive\'s save, then the game starts with it');
  // ---- an older device cannot overwrite newer Drive saves unseen ----
  await gameWrite(pb, 'other-B', 'e2e-other.rsav'); await saved(pb); await leave(pb); await until(() => marker('e2e-other.rsav') === 'other-B', 'B uploads its new file');
  await pa.goto(origin + '/play/' + S + '/'); await pa.waitForSelector('#lgp-ask:not([hidden])', { timeout: 30000 });
  await pa.click('#lgp-ask-keep'); await saved(pa);
  check(await bar(pa) === 'driveBarNewer' && await local(pa, 'e2e-other.rsav') === null, '"이 기기 것 유지" keeps this device\'s save and the bar says Drive is newer');
  const u1 = drive.uploads.length;
  await gameWrite(pa, 'marker-A2'); await saved(pa); await leave(pa); await pa.waitForTimeout(3000);
  check(drive.uploads.length === u1 && marker() === 'marker-A1' && marker('e2e-other.rsav') === 'other-B' && /자동 업로드를 멈췄습니다/.test(await pa.locator('#lgp-drive-note').textContent()), 'a device behind Drive does not upload over Drive\'s newer save, during play or on leaving');
  pa.plan.push('dismiss'); await pa.click('#lgp-drive'); await pa.waitForSelector('#lgp-ask:not([hidden])'); await pa.click('#lgp-ask-keep');
  await until(() => pa.dialogs.length && pa.dialogs.at(-1).startsWith(OVERWRITE), 'the overwrite warning');
  await pa.waitForTimeout(1000);
  check(marker('e2e-other.rsav') === 'other-B' && drive.uploads.length === u1 && await bar(pa) === 'driveBarNewer', 'the button asks again; refusing the warning "' + OVERWRITE + '" leaves Drive as it is');
  check(backupFolders().length === 0, 'no backup folder is made while nothing is replaced');
  await pa.click('#lgp-drive'); await pa.waitForSelector('#lgp-ask:not([hidden])'); await pa.click('#lgp-ask-keep');
  await until(() => marker() === 'marker-A2', 'overwrite after the warning');
  const [bf] = backupFolders(), [b1] = backups();
  check(pa.dialogs.at(-1).startsWith(OVERWRITE) && marker('e2e-other.rsav') === undefined && bf && bf.name === '백업' && bf.parents[0] === mainFolder().id && b1 && b1.parents[0] === bf.id
    && fileOf(b1, 'e2e-other.rsav') === 'other-B' && fileOf(b1) === 'marker-A1' && /\.backup-\d{8}T\d{6}Z\.lpsave\.json$/.test(b1.name),
    'after the warning Drive is overwritten, and Drive\'s version was first kept as ' + b1?.name + ' in the "백업" subfolder');
  await until(async () => /백업/.test(await pa.locator('#lgp-drive-note').textContent()), 'the bar note');
  check(/^driveBar(Saved|On)$/.test(await bar(pa)), 'the bar says the other version was kept as a backup: ' + await pa.locator('#lgp-drive-note').textContent());
  // ---- only one backup per game and mode ----
  await backHome(pa);
  bf.name = 'renamed by the visitor';
  await home(pb); await setLocal(pb, 'marker-B2'); await pb.click('#drive-match'); await settle(pb);
  const [b2] = backups();
  check(backups().length === 1 && b2.id !== b1.id && drive.deleted.includes(b1.id) && fileOf(b2) === 'marker-A2' && marker() === 'marker-B2' && marker('e2e-other.rsav') === 'other-B' && !pb.dialogs.some(d => d.startsWith(OVERWRITE)),
    'a device whose progress diverged uploads its newer slots, keeping Drive\'s replaced version as the one backup; the earlier backup is deleted');
  check(backupFolders().length === 1 && b2.parents[0] === bf.id, 'the backup subfolder is found by its appProperties after a rename');
  check(/백업/.test(await status(pb)) && /백업 사본이 있습니다 \(.*\d.*\)/.test(await pb.locator(`#drive-games li[data-game="${S}"]`).textContent()) && /백업 1개/.test(await pb.locator('#drive-usage').textContent()),
    'the home page says plainly that a backup copy exists, with its date: ' + await pb.locator(`#drive-games li[data-game="${S}"]`).textContent());
  // ---- "드라이브와 맞추기" takes each slot from the side that saved it later ----
  await setLocal(pb, 'third-B', 'e2e-third.rsav'); await pb.click('#drive-match'); await settle(pb);    // Drive gains a file A does not have
  await setLocal(pa, 'marker-M');                                                                       // A saves the marker later than Drive
  pa.dialogs.length = 0; await pa.click('#drive-match'); await settle(pa);
  check(pa.dialogs.length === 1 && pa.dialogs[0].includes('바꿉니다') && await local(pa) === 'marker-M' && await local(pa, 'e2e-third.rsav') === 'third-B' && await local(pa, 'e2e-other.rsav') === 'other-B'
    && marker() === 'marker-M' && marker('e2e-third.rsav') === 'third-B' && marker('e2e-other.rsav') === 'other-B',
    'one button merges both ways per slot: the slot newer here goes up, the slots newer on Drive come down after the usual confirmation');
  check(backups().length === 1, 'still one backup for the game: ' + backups().map(f => f.name).join(', '));
  // ---- an older device at home: download refused -> warning -> backup ----
  await setLocal(pb, 'marker-B3'); await pb.click('#drive-match'); await settle(pb);
  await setLocal(pa, 'marker-old'); await backdate(pa);
  pa.dialogs.length = 0; pa.plan.push('dismiss', 'dismiss'); await pa.click('#drive-match'); await settle(pa);
  check(pa.dialogs.length === 2 && pa.dialogs[0].includes('바꿉니다') && pa.dialogs[1].startsWith(OVERWRITE) && marker() === 'marker-B3' && await local(pa) === 'marker-old' && /불러오지 않았고/.test(await status(pa)),
    'an older device at home: refusing the download, then the warning, changes nothing on either side: ' + await status(pa));
  const before3 = backups()[0];
  pa.dialogs.length = 0; pa.plan.push('dismiss', 'accept'); await pa.click('#drive-match'); await settle(pa);
  const [b3] = backups();
  check(pa.dialogs[1]?.startsWith(OVERWRITE) && marker() === 'marker-old' && backups().length === 1 && b3.id !== before3.id && fileOf(b3) === 'marker-B3' && /백업/.test(await status(pa)),
    'accepting the warning overwrites Drive only after keeping Drive\'s newer save as the one backup');
  // ---- backups older than 7 days; old conflict copies move into the subfolder ----
  const main = mainFolder().id, day = 864e5, now = Date.now(), body = unified(S, { 'e2e-marker.rsav': Buffer.from('old').toString('base64') });
  const oldBackup = add({ name: 'touchline-manager.backup-' + stamp(now - 8 * day) + '.lpsave.json', parents: [bf.id], mimeType: 'application/json', content: body, appProperties: { lgp: 'backup', game: 'touchline-manager', mode: 'player', at: new Date(now - 8 * day).toISOString() } });
  const keptBackup = add({ name: 'gridiron-manager.backup-' + stamp(now - 2 * day) + '.lpsave.json', parents: [bf.id], mimeType: 'application/json', content: body, appProperties: { lgp: 'backup', game: 'gridiron-manager', mode: 'player', at: new Date(now - 2 * day).toISOString() } });
  const c1 = add({ name: 'dugout-manager.conflict-' + stamp(now - 3 * day) + '.lpsave.json', parents: [main], mimeType: 'application/json', content: body, appProperties: { lgp: 'conflict', game: 'dugout-manager', mode: 'player' } });
  const c2 = add({ name: 'dugout-manager.conflict-' + stamp(now - 1 * day) + '.lpsave.json', parents: [main], mimeType: 'application/json', content: body, appProperties: { lgp: 'conflict', game: 'dugout-manager', mode: 'player' } });
  const c3 = add({ name: 'dugout-manager.sandbox.conflict-' + stamp(now - 10 * day) + '.lpsave.json', parents: [main], mimeType: 'application/json', content: body, appProperties: { lgp: 'conflict' } });
  const c4 = add({ name: S + '.conflict-' + stamp(now - 1 * day) + '.lpsave.json', parents: [main], mimeType: 'application/json', content: body, appProperties: { lgp: 'conflict', game: S, mode: 'player' } });
  await pa.click('#drive-match'); await settle(pa);
  check(!drive.files.has(oldBackup) && drive.files.has(keptBackup), 'a backup older than 7 days is deleted; a 2-day-old one stays');
  check(live().filter(f => f.parents.includes(main) && f.name.includes('.conflict-')).length === 0, 'old conflict copies no longer sit next to the save files');
  check(drive.files.has(c2) && drive.files.get(c2).parents[0] === bf.id && drive.files.get(c2).appProperties.lgp === 'backup' && !drive.files.has(c1) && !drive.files.has(c3) && !drive.files.has(c4) && backups().length === 1 && backups()[0].id === b3.id,
    'old conflict copies move into "백업" with the same retention: the newest per game and mode stays, older ones or any over 7 days are deleted');
  check(backupFolders().length === 1 && live().filter(f => f.appProperties?.lgp === 'backup').every(f => f.parents[0] === bf.id), 'every backup is in the one backup subfolder');
  check(/백업 3개/.test(await pa.locator('#drive-usage').textContent()), 'the usage line counts the backups: ' + await pa.locator('#drive-usage').textContent());
  // ---- the sign-in runs out while playing ----
  await pa.evaluate(() => { const t = JSON.parse(sessionStorage.getItem('lgp.drive.token')); t.expires = Date.now() + 8000; sessionStorage.setItem('lgp.drive.token', JSON.stringify(t)); });
  await play(pa);
  await pa.waitForFunction(() => document.getElementById('lgp-drive').dataset.state === 'driveBarAsk', null, { timeout: 20000 });
  check((await pa.locator('#lgp-drive').textContent()).includes('다시 연결해 주세요') && await pa.evaluate(() => sessionStorage.getItem('lgp.drive.token')) === null, 'when the sign-in runs out the bar shows "다시 연결해 주세요" and the token is removed from sessionStorage');
  const u2 = drive.uploads.length; await gameWrite(pa, 'marker-X'); await saved(pa); await leave(pa); await pa.waitForTimeout(2000);
  check(drive.uploads.length === u2 && await local(pa) === 'marker-X', 'the save made meanwhile stays in the browser, nothing is uploaded');
  await pa.click('#lgp-drive'); await until(() => marker() === 'marker-X', 'upload after reconnecting');
  check(await pa.evaluate(() => window.__gisPrompt) === '' && /^driveBar(Saved|On)$/.test(await bar(pa)), 'one click on the bar signs in again and uploads the save');
  // a game opened without a live sign-in still starts, with the reconnect button
  await pa.evaluate(() => sessionStorage.removeItem('lgp.drive.token')); await play(pa);
  check(await bar(pa) === 'driveBarAsk' && await pa.locator('#lgp-ask').isHidden(), 'without a live sign-in the game starts at once, and the bar offers to reconnect');
  await backHome(pa);
  check(/다시 연결해 주세요/.test(await status(pa)) && await pa.locator('#drive-match').isVisible(), 'the home page says to reconnect and keeps the one button');
  await setLocal(pa, 'marker-H'); const asked = await pa.evaluate(() => window.__gisAsked || 0);
  await pa.click('#drive-match'); await settle(pa);
  check(marker() === 'marker-H' && await pa.evaluate(() => window.__gisAsked) === asked + 1 && /연결됨/.test(await status(pa)), '"드라이브와 맞추기" signs in first when the sign-in has run out, then matches');
  // ---- importing a save file while connected ----
  const imported = path.join(fs.mkdtempSync(path.join(os.tmpdir(), 'lgp-drive-')), 'import.lpsave.json');
  fs.writeFileSync(imported, unified(S, { 'e2e-marker.rsav': Buffer.from('marker-F').toString('base64') }));
  pa.dialogs.length = 0; await pa.setInputFiles('#save-upload', imported);
  await pa.waitForFunction(() => /적용했습니다/.test(document.getElementById('save-status').textContent), null, { timeout: 60000 }); await settle(pa);
  await until(() => marker() === 'marker-F', 'the imported save goes up');
  check(pa.dialogs.length === 1 && await local(pa) === 'marker-F' && /적용했습니다/.test(await pa.locator('#save-status').textContent()), 'an imported save file is applied with the usual confirmation, then matched with Drive (it is newer, so it goes up)');
  // ---- a full Drive, then a token Google refuses ----
  drive.full = true; await setLocal(pa, 'marker-Q'); await pa.click('#drive-match'); await settle(pa);
  check(/가득 차/.test(await status(pa)) && /드라이브와 맞추기/.test(await status(pa)) && marker() === 'marker-F' && await local(pa) === 'marker-Q', 'a full Google Drive shows its own message, uploads nothing and keeps the save in the browser: ' + await status(pa));
  drive.full = false; await pa.click('#drive-match'); await settle(pa);
  check(marker() === 'marker-Q' && /올렸습니다/.test(await status(pa)), 'once there is space, "드라이브와 맞추기" uploads it');
  drive.killedBefore = Date.now() + 1; await setLocal(pa, 'marker-K'); await pa.click('#drive-match'); await settle(pa);
  check(/1시간/.test(await status(pa)) && await pa.evaluate(() => sessionStorage.getItem('lgp.drive.token')) === null && await local(pa) === 'marker-K', 'a token Google no longer accepts is dropped with a clear message; local saves are untouched: ' + await status(pa));
  // ---- the portable game: the prompt on opening goes through the transfer page's import ----
  if (P) {
    drive.killedBefore = 0;
    await home(pb); await pb.click('#drive-match'); await settle(pb);         // B: a fresh sign-in in this tab
    await play(pb, P);
    const frame = pb.frames().find(f => /\/play\/[a-z-]+\/frame\//.test(f.url()));
    await frame.locator('input[type=text], input:not([type])').first().fill('E2E', { timeout: 60000 }); await frame.getByRole('button', { name: /커리어 시작|Start career/ }).click();
    await until(async () => ((await frame.evaluate(async () => (await (await fetch('/api/saves')).json()).slots?.length).catch(() => 0)) > 0), 'a career is saved', 480);
    await saved(pb); await leave(pb); await until(() => named(P + '.lpsave.json'), 'the career goes up', 480);
    const career = content(P + '.lpsave.json').games[P].saves;
    check(career.length === 1 && career[0].format === 'lucid-public-slot' && career[0].payload.mode === 'player', 'the portable game\'s save goes up as one slot in the unified format');
    const c = await context(), pc = watch(await c.newPage()); await home(pc); pc.plan.push('dismiss'); await pc.click('#drive-connect'); await settle(pc);
    await pc.goto(origin + '/play/' + P + '/'); await pc.waitForSelector('#lgp-ask:not([hidden])', { timeout: 60000 });
    check(!(await pc.locator('#lgp-game').getAttribute('src')), 'a third device opening the portable game is asked before the game starts');
    await pc.click('#lgp-ask-load'); await saved(pc);
    const fc = pc.frames().find(f => /\/play\/[a-z-]+\/frame\//.test(f.url())); await fc.waitForFunction(() => window.__lgpWeb?.ready, null, { timeout: 60000 });
    const got = await fc.evaluate(async () => (await (await fetch('/api/saves')).json()).slots.map(s => s.slot));
    check(got.length === 1 && got[0] === career[0].payload.slot, '"불러오기" imports the career through the transfer page\'s checks: slots ' + JSON.stringify(got));
    await c.close();
  }
  // ---- disconnect ----
  drive.killedBefore = 0;
  await home(pa); await pa.click('#drive-match'); await settle(pa);
  const filesBefore = drive.files.size, revokedBefore = drive.revoked.length;
  await pa.click('#drive-disconnect'); await pa.waitForFunction(() => !document.getElementById('drive-connect').hidden);
  check(drive.revoked.length === revokedBefore + 1 && drive.revoked.at(-1).startsWith('fake-token-'), 'disconnect revokes the token with Google');
  check(await pa.evaluate(() => localStorage.getItem('lgp.drive') === null && sessionStorage.getItem('lgp.drive.token') === null) && drive.files.size === filesBefore && named(FILE), 'disconnect clears the token from sessionStorage, forgets the folder and leaves the Drive files in place');
  check(/권한을 취소/.test(await status(pa)), 'disconnect says what happened: ' + await status(pa));
  await play(pa); check(await pa.locator('#lgp-drive').isHidden(), 'after disconnecting the game bar has no Drive button');
  await a.close(); await b.close();
  check(!outside.length, 'no request to any other site: ' + outside.slice(0, 5).join(' '));
  check(errors.length === 0, 'no page errors ' + JSON.stringify(errors.slice(0, 5)));
  console.log(checks + ' checks passed');
} finally { await browser.close(); }
