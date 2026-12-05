// Google Drive saves (runtime/drive.mjs) with Playwright Chromium, against a fake Google: the sign-in script and the Drive
// REST API are answered here (an in-memory Drive), so no Google account or network is needed.
//   node tests/drive.mjs <origin of a build with LUCID_PUBLIC_GOOGLE_CLIENT_ID set> [origin of a build without it] [strategy game id]
// The build must have the strategy game open (default world-of-realms); its saves are plain files, easy to set from here.
import { createRequire } from 'node:module';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
const { chromium } = createRequire(process.env.PLAYWRIGHT_REQUIRE || import.meta.url)('playwright');
const origin = process.argv[2] || 'http://127.0.0.1:8788', plain = process.argv[3] || '', S = process.argv[4] || 'world-of-realms';
const SCOPE = 'https://www.googleapis.com/auth/drive.file', FILE = S + '.lpsave.json';
const browser = await chromium.launch({ args: ['--use-gl=swiftshader', '--enable-unsafe-swiftshader'] });
const check = (ok, what) => { if (!ok) throw Error('FAILED: ' + what); console.log('ok   ' + what); };
const errors = [], outside = [];
// ---- fake Google ----
const GIS = `(() => {
  const o = {
    initTokenClient(cfg) { window.__gisConfig = { client_id: cfg.client_id, scope: cfg.scope };
      return { requestAccessToken(opts) { window.__gisPrompt = opts && opts.prompt; const mode = window.__gisMode || 'ok';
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
const drive = { files: new Map(), next: 1, revoked: [], killedBefore: 0, scripts: 0 };
const CORS = { 'Access-Control-Allow-Origin': '*', 'Access-Control-Allow-Headers': 'Authorization, Content-Type', 'Access-Control-Allow-Methods': 'GET, POST, PATCH, OPTIONS' };
const reply = (route, status, body, type = 'application/json') => route.fulfill({ status, headers: { ...CORS, 'Content-Type': type }, body: typeof body === 'string' ? body : JSON.stringify(body) });
function matches(f, q) {
  if (/trashed=false/.test(q) && f.trashed) return false;
  const p = /'([^']+)' in parents/.exec(q); if (p && !f.parents.includes(p[1])) return false;
  const n = /name='([^']+)'/.exec(q); if (n && f.name !== n[1]) return false;
  const m = /mimeType='([^']+)'/.exec(q); if (m && f.mimeType !== m[1]) return false;
  const a = /appProperties has \{ key='([^']+)' and value='([^']+)' \}/.exec(q); if (a && f.appProperties?.[a[1]] !== a[2]) return false;
  return true;
}
const multipart = (req) => { const b = /boundary=(\S+)/.exec(req.headers()['content-type'])[1], parts = req.postData().split('--' + b); const body = s => s.slice(s.indexOf('\r\n\r\n') + 4).replace(/\r\n$/, ''); return { meta: JSON.parse(body(parts[1])), content: body(parts[2]) }; };
async function googleapis(route) {
  const req = route.request(), u = new URL(req.url()), method = req.method();
  if (method === 'OPTIONS') return route.fulfill({ status: 204, headers: CORS });
  if (u.pathname === '/__fake/revoke') { drive.revoked.push(req.postData()); return reply(route, 200, {}); }
  const token = /^Bearer (fake-token-(\d+)-\w+)$/.exec(req.headers()['authorization'] || '');
  if (!token || Number(token[2]) < drive.killedBefore || drive.revoked.includes(token[1])) return reply(route, 401, { error: { code: 401, message: 'Invalid Credentials' } });
  let m;
  if (method === 'GET' && u.pathname === '/drive/v3/files') return reply(route, 200, { files: [...drive.files.values()].filter(f => matches(f, u.searchParams.get('q') || '')).map(f => ({ id: f.id, name: f.name, appProperties: f.appProperties })) });
  if (method === 'GET' && (m = /^\/drive\/v3\/files\/([^/]+)$/.exec(u.pathname))) {
    const f = drive.files.get(m[1]); if (!f) return reply(route, 404, { error: { code: 404 } });
    return u.searchParams.get('alt') === 'media' ? reply(route, 200, f.content, f.mimeType) : reply(route, 200, { id: f.id, trashed: f.trashed });
  }
  if (method === 'POST' && u.pathname === '/drive/v3/files') { const meta = JSON.parse(req.postData()), id = 'f' + drive.next++; drive.files.set(id, { id, parents: [], content: '', trashed: false, ...meta }); return reply(route, 200, { id }); }
  if (method === 'POST' && (m = /^\/drive\/v3\/files\/([^/]+)\/copy$/.exec(u.pathname))) {
    const f = drive.files.get(m[1]), meta = JSON.parse(req.postData()), id = 'f' + drive.next++; if (!f) return reply(route, 404, {});
    drive.files.set(id, { ...f, ...meta, id, appProperties: { ...f.appProperties, ...meta.appProperties } }); return reply(route, 200, { id });
  }
  if (u.pathname.startsWith('/upload/drive/v3/files') && u.searchParams.get('uploadType') === 'multipart') {
    if (drive.full) return reply(route, 403, { error: { code: 403, message: 'The user\'s Drive storage quota has been exceeded.', errors: [{ domain: 'usageLimits', reason: 'storageQuotaExceeded' }] } });
    const { meta, content } = multipart(req);
    if (method === 'POST') { const id = 'f' + drive.next++; drive.files.set(id, { id, parents: [], trashed: false, ...meta, content }); return reply(route, 200, { id }); }
    if (method === 'PATCH' && (m = /^\/upload\/drive\/v3\/files\/([^/]+)$/.exec(u.pathname))) {
      const f = drive.files.get(m[1]); if (!f) return reply(route, 404, {});
      Object.assign(f, meta, { appProperties: { ...f.appProperties, ...meta.appProperties }, content }); return reply(route, 200, { id: f.id });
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
function watch(page) {
  page.on('pageerror', e => errors.push(page.url() + ': ' + e));
  // a 401 or 403 from Drive is logged by the browser as a failed resource; both are part of the test
  page.on('console', m => { if (m.type() === 'error' && !/status of 40[13]/.test(m.text())) errors.push(page.url() + ': ' + m.text()); });
  page.on('dialog', d => { page.lastDialog = d.message(); d.accept(); });
  return page;
}
const home = async (page, o = origin) => { await page.goto(o + '/'); await page.waitForSelector('#saves[data-ready="1"]'); };
const status = page => page.locator('#drive-status').textContent();
const settle = page => page.waitForFunction(() => !document.body.classList.contains('busy') && !/맞추는 중/.test(document.getElementById('drive-status').textContent), null, { timeout: 300000 });
const named = name => [...drive.files.values()].find(f => f.name === name && !f.trashed);
const content = name => JSON.parse(named(name).content);
const marker = (name = FILE) => Buffer.from(content(name).games[S].files['e2e-marker.rsav'], 'base64').toString();
const local = page => page.evaluate(async s => { const f = (await window.lgpRts.files(s)).get('e2e-marker.rsav'); return f ? new TextDecoder().decode(f) : null; }, S);
const setLocal = (page, text) => page.evaluate(async ([s, t]) => window.lgpRts.store(s, [['e2e-marker.rsav', new TextEncoder().encode(t)]]), [S, text]);
async function play(page) { await page.goto(origin + '/play/' + S + '/'); await page.waitForFunction(() => document.getElementById('lgp-status').dataset.state === 'stSaved', null, { timeout: 60000 }); }
const bar = page => page.locator('#lgp-drive').getAttribute('data-state');
try {
  if (plain) {
    const c0 = await context(), p0 = watch(await c0.newPage()); const before = drive.scripts;
    await home(p0, plain);
    check(await p0.locator('#drive').isHidden() && await p0.locator('#drive-connect').isHidden(), 'without a client ID the Drive section is hidden');
    await p0.goto(plain + '/play/' + S + '/'); await p0.waitForFunction(() => document.getElementById('lgp-status').dataset.state === 'stSaved', null, { timeout: 60000 });
    check(await p0.locator('#lgp-drive').isHidden(), 'without a client ID the game bar has no Drive button');
    check(drive.scripts === before && !outside.length, 'without a client ID nothing is loaded from Google or any other site');
    await c0.close();
  }
  // ---- browser A ----
  const a = await context(), pa = watch(await a.newPage());
  await home(pa);
  check(await pa.locator('#drive').isVisible() && await pa.locator('#drive-connect').isVisible() && await pa.locator('#drive-reconnect').isHidden(), 'with a client ID the home page offers "Connect Google Drive"');
  check(drive.scripts === 0, 'Google\'s script is not loaded before the visitor presses connect');
  check(/저장 공간/.test(await pa.locator('#drive [data-t=driveSpace]').textContent()) && await pa.locator('#drive [data-t=driveSpace]').isVisible(), 'next to "Connect Google Drive": a line on the Google storage space it needs and the size of a save');
  check(!(await pa.locator('#saves').textContent()).includes('클라우드') && await pa.locator('#storage').count() === 0 && await pa.locator('#saves a[href="#downloads"]').count() === 0, 'one save section: no separate notice, no download button in it');
  check(await pa.locator('#saves a[href="/saves/"]').count() === 1 && await pa.locator('footer a[href="/saves/"]').count() === 1, 'the unified saves area and the footer link to the page on how saves work');
  { const g = await a.newPage(); watch(g); await g.goto(origin + '/saves/'); const t = await g.locator('main').innerText();
    check(await g.locator('.warn').count() === 4 && t.includes('저장 공간') && t.includes('Gmail') && t.includes('Lucid Games Public') && t.includes('drive.file') && t.includes('.sandbox.lpsave.json') && t.includes('창이나 탭을 닫는 것') && t.includes('closing a normal window'), 'the saves page loads with its warning boxes (browser-only saves, Google storage space), the Drive folder and file names, in Korean and English');
    await g.close(); }
  for (const [mode, word, what] of [['popup', '팝업을 허용', 'a blocked pop-up'], ['deny', '허용되지 않았습니다', 'refused consent'], ['cookies', '서드 파티 쿠키', 'blocked third-party cookies'], ['closed', '닫혔습니다', 'a closed Google window']]) {
    await pa.evaluate(m => { window.__gisMode = m; }, mode); await pa.click('#drive-connect');
    await pa.waitForFunction(w => document.getElementById('drive-status').textContent.includes(w), word);
    check(await pa.locator('#drive-connect').isVisible() && await pa.locator('#save-download').isEnabled() && !localStorageHas(await pa.evaluate(() => ({ ...localStorage })), 'lgp.drive'), `${what} shows a clear message and leaves the rest working`);
  }
  await pa.evaluate(() => { window.__gisMode = 'ok'; }); await pa.click('#drive-connect'); await settle(pa);
  const cfg = await pa.evaluate(() => window.__gisConfig);
  check(cfg.scope === SCOPE && /^\d+-\w+\.apps\.googleusercontent\.com$/.test(cfg.client_id), 'the token is asked for the configured client ID with scope drive.file only: ' + JSON.stringify(cfg));
  const folders = [...drive.files.values()].filter(f => f.mimeType === 'application/vnd.google-apps.folder');
  check(folders.length === 1 && folders[0].name === 'Lucid Games Public' && folders[0].appProperties.lgp === 'public-saves', 'connecting creates the "Lucid Games Public" folder');
  check(/4초/.test(await pa.locator('#drive [data-t=driveAuto]').textContent()) && await pa.locator('#drive-save').isVisible(), 'next to the Drive controls: "Save to Google Drive now" and a line on how auto-save works');
  check(await pa.locator('#drive-sync').isVisible() && await pa.locator('#drive-disconnect').isVisible() && /연결됨/.test(await status(pa)), 'connected: "Sync now" and "Disconnect" shown: ' + await status(pa));
  const stored = await pa.evaluate(() => JSON.stringify({ ...localStorage }) + JSON.stringify({ ...sessionStorage }));
  check(!stored.includes('fake-token') && JSON.parse(await pa.evaluate(() => localStorage.getItem('lgp.drive'))).folder === folders[0].id, 'the browser remembers the folder ID, never the token');
  // a game save goes up a few seconds later, after one click on the game bar
  await play(pa);
  await pa.waitForFunction(() => document.getElementById('lgp-drive').dataset.state, null, { timeout: 20000 }).catch(() => {});   // drive.mjs loads after the game on a slow network
  check(await bar(pa) === 'driveBarConnect', 'the game bar offers "Connect Drive" (the token lives in page memory only)');
  await pa.click('#lgp-drive'); await pa.waitForFunction(() => document.getElementById('lgp-drive').dataset.state === 'driveBarOn');
  await pa.evaluate(() => window.lucidRTSStorage.write('e2e-marker.rsav', new TextEncoder().encode('marker-1')));
  await pa.waitForFunction(() => document.getElementById('lgp-status').dataset.state === 'stSaved');
  for (let i = 0; i < 60 && !(named(FILE) && marker() === 'marker-1'); i++) await pa.waitForTimeout(500);
  const up = named(FILE);
  check(up && up.parents[0] === folders[0].id && up.appProperties.game === S && up.appProperties.mode === 'player' && marker() === 'marker-1'
    && content(FILE).format === 'lucid-public-save' && content(FILE).edition === 'public' && content(FILE).version === 1, `the game's save is uploaded as ${FILE} in the folder, in the unified save format`);
  await pa.click('#lgp-home'); await pa.waitForURL(origin + '/'); await pa.waitForSelector('#saves[data-ready="1"]');
  check(await pa.locator('#drive-reconnect').isVisible() && await pa.locator('#drive-disconnect').isVisible() && await pa.locator('#drive-connect').isHidden(), 'back on the home page (new page, no token) it offers "Reconnect"');
  // ---- browser B: another device ----
  const b = await context(), pb = watch(await b.newPage());
  await home(pb); await pb.click('#drive-connect'); await settle(pb);
  check((pb.lastDialog || '').includes('바꿉니다') && await local(pb) === 'marker-1', 'a second browser asks with the usual import confirmation and then imports the save from Drive: ' + JSON.stringify(pb.lastDialog));
  check((await pb.locator('#save-status').textContent()).includes('적용했습니다'), 'the import went through the usual checks: ' + await pb.locator('#save-status').textContent());
  await pb.click('#drive-sync'); await settle(pb);
  check(/같습니다/.test(await status(pb)), 'synced again: nothing to do: ' + await status(pb));
  // both browsers change the same game: Drive's copy is kept as a conflict file
  await setLocal(pb, 'marker-B'); await pb.click('#drive-sync'); await settle(pb);
  check(marker() === 'marker-B' && /올렸습니다/.test(await status(pb)), 'a change in the second browser is uploaded: ' + await status(pb));
  await setLocal(pa, 'marker-A'); pa.lastDialog = ''; await pa.click('#drive-reconnect'); await settle(pa);
  const conflict = [...drive.files.values()].find(f => f.name.startsWith(S + '.conflict-') && f.name.endsWith('.lpsave.json'));
  check(conflict && Buffer.from(JSON.parse(conflict.content).games[S].files['e2e-marker.rsav'], 'base64').toString() === 'marker-B' && marker() === 'marker-A' && await local(pa) === 'marker-A' && !pa.lastDialog,
    'changes on both sides overwrite nothing: Drive\'s version is kept as ' + conflict?.name + ' and this browser\'s is uploaded');
  check((await status(pa)).includes(conflict.name) && /따로 보관/.test(await status(pa)), 'the visitor is told about the conflict copy: ' + await status(pa));
  // the token runs out while playing: uploads pause, the bar offers to reconnect, the save stays in the browser
  await play(pa); await pa.evaluate(() => { window.__gisExpires = 4; }); await pa.click('#lgp-drive');
  await pa.waitForFunction(() => document.getElementById('lgp-drive').dataset.state === 'driveBarOn');
  await pa.waitForFunction(() => document.getElementById('lgp-drive').dataset.state === 'driveBarAsk', null, { timeout: 15000 });
  await pa.evaluate(() => window.lucidRTSStorage.write('e2e-marker.rsav', new TextEncoder().encode('marker-X')));
  await pa.waitForFunction(() => document.getElementById('lgp-status').dataset.state === 'stSaved'); await pa.waitForTimeout(6000);
  check(await bar(pa) === 'driveBarAsk' && (await pa.locator('#lgp-drive').textContent()).includes('다시 연결') && marker() === 'marker-A', 'after the token expires uploads pause and the bar shows "Reconnect Drive"');
  check(await local(pa) === 'marker-X', 'the save made meanwhile is kept in the browser');
  // "Save to Drive now" in the bar with the token expired: the same click asks Google again, then uploads and shows the time
  await pa.evaluate(() => { window.__gisExpires = 10; }); await pa.click('#lgp-drive-now');
  // (read at once: this token lasts five seconds, then the bar goes back to "Reconnect")
  const now = await pa.waitForFunction(() => { const n = document.getElementById('lgp-drive-note').textContent; return /저장했습니다/.test(n) && { n, state: document.getElementById('lgp-drive').dataset.state }; }, null, { timeout: 30000, polling: 50 }).then(h => h.jsonValue());
  check(marker() === 'marker-X' && /\d/.test(now.n), 'the bar\'s "Save to Drive now" reconnects in the same click when the token has expired, uploads, and shows the time: ' + now.n);
  await pa.waitForFunction(() => document.getElementById('lgp-drive').dataset.state === 'driveBarAsk', null, { timeout: 15000 });
  await pa.evaluate(() => window.lucidRTSStorage.write('e2e-marker.rsav', new TextEncoder().encode('marker-Y')));
  await pa.waitForFunction(() => document.getElementById('lgp-status').dataset.state === 'stSaved');
  await pa.evaluate(() => { window.__gisExpires = 3599; }); await pa.click('#lgp-drive');
  for (let i = 0; i < 40 && marker() !== 'marker-Y'; i++) await pa.waitForTimeout(500);
  check(marker() === 'marker-Y' && await bar(pa) === 'driveBarOn', 'reconnecting from the bar uploads the save made while the token had expired');
  await pa.click('#lgp-home'); await pa.waitForURL(origin + '/'); await pa.waitForSelector('#saves[data-ready="1"]');
  // Google refuses the token (expired or revoked elsewhere): the home page says so and offers to reconnect
  await pa.click('#drive-reconnect'); await settle(pa);
  // importing a save file while connected replaces Drive's copy by a normal upload, even though Drive changed meanwhile
  await setLocal(pb, 'marker-B2'); await pb.click('#drive-sync'); await settle(pb);
  check(marker() === 'marker-B2', 'the other browser changed the Drive file meanwhile');
  const conflictsBefore = [...drive.files.values()].filter(f => f.name.includes('.conflict-')).length;
  const imported = path.join(fs.mkdtempSync(path.join(os.tmpdir(), 'lgp-drive-')), 'import.lpsave.json');
  fs.writeFileSync(imported, JSON.stringify({ format: 'lucid-public-save', version: 1, edition: 'public', games: { [S]: { files: { 'e2e-marker.rsav': Buffer.from('marker-F').toString('base64') } } } }));
  pa.lastDialog = ''; await pa.setInputFiles('#save-upload', imported);
  await pa.waitForFunction(() => /적용했습니다/.test(document.getElementById('save-status').textContent), null, { timeout: 60000 });
  for (let i = 0; i < 60 && marker() !== 'marker-F'; i++) await pa.waitForTimeout(500);
  await settle(pa);
  check((pa.lastDialog || '').includes('바꿉니다') && await local(pa) === 'marker-F', 'a save file imported with the usual confirmation replaces the slots in this browser');
  check(marker() === 'marker-F' && [...drive.files.values()].filter(f => f.name.includes('.conflict-')).length === conflictsBefore && /올렸습니다/.test(await status(pa)) && !/따로 보관/.test(await status(pa)),
    'the imported save then overwrites the Drive file as a normal upload, with no conflict copy: ' + await status(pa));
  // "Save to Google Drive now" on the home page: every game goes up at once and replaces Drive's files, no conflict copy
  // (the other browser changes the file once more; it had not seen the import, so its own sync keeps a conflict copy)
  await setLocal(pb, 'marker-B3'); await pb.click('#drive-sync'); await settle(pb);
  const conflictsNow = [...drive.files.values()].filter(f => f.name.includes('.conflict-')).length;
  await setLocal(pa, 'marker-N'); await pa.click('#drive-save'); await settle(pa);
  check(marker() === 'marker-N' && [...drive.files.values()].filter(f => f.name.includes('.conflict-')).length === conflictsNow && /저장했습니다\(.*\d.*\): .*왕국의 세계/.test(await status(pa)),
    '"Save to Google Drive now" overwrites the Drive file changed elsewhere, with no conflict copy, and shows the time: ' + await status(pa));
  // ... and with the token expired, the same click reconnects first
  await pa.click('#drive-disconnect'); await pa.waitForFunction(() => !document.getElementById('drive-connect').hidden);
  await pa.evaluate(() => { window.__gisExpires = 4; }); await pa.click('#drive-connect'); await settle(pa);
  await pa.waitForFunction(() => !document.getElementById('drive-reconnect').hidden, null, { timeout: 15000 });
  await pa.evaluate(() => { window.__gisExpires = 3599; }); await setLocal(pa, 'marker-E');
  await pa.click('#drive-save'); await settle(pa);
  check(marker() === 'marker-E' && /저장했습니다/.test(await status(pa)) && await pa.locator('#drive-sync').isVisible(), '"Save to Google Drive now" with the token expired reconnects in the same click and uploads: ' + await status(pa));
  check(named(FILE) && [...drive.files.values()].filter(f => f.mimeType === 'application/vnd.google-apps.folder').length === 1, 'reconnecting after a disconnect finds the same folder again');
  // a full Drive (403 storageQuotaExceeded): a clear message, the save stays in the browser, it goes up once there is space
  drive.full = true; await setLocal(pa, 'marker-Q'); await pa.click('#drive-save'); await settle(pa);
  check(/가득 차/.test(await status(pa)) && /지금 구글 드라이브에 저장/.test(await status(pa)) && marker() === 'marker-E' && await local(pa) === 'marker-Q', 'a full Google Drive shows its own message, uploads nothing and keeps the save in the browser: ' + await status(pa));
  drive.full = false; await pa.click('#drive-save'); await settle(pa);
  check(marker() === 'marker-Q' && /저장했습니다/.test(await status(pa)), 'once there is space, "Save to Google Drive now" uploads it');
  await setLocal(pa, 'marker-E');
  drive.killedBefore = Date.now() + 1; await pa.click('#drive-sync'); await settle(pa);
  check(await pa.locator('#drive-reconnect').isVisible() && /1시간/.test(await status(pa)), 'a token Google no longer accepts shows "Reconnect" and a clear message: ' + await status(pa));
  check(await local(pa) === 'marker-E', 'local saves are untouched by the expired token');
  // disconnect: Google revokes the token, the browser forgets the folder, Drive keeps the files
  await pa.click('#drive-reconnect'); await settle(pa);
  const filesBefore = drive.files.size, revokedBefore = drive.revoked.length;
  await pa.click('#drive-disconnect'); await pa.waitForFunction(() => !document.getElementById('drive-connect').hidden);
  check(drive.revoked.length === revokedBefore + 1 && drive.revoked.at(-1).startsWith('fake-token-'), 'disconnect revokes the token with Google');
  check(await pa.evaluate(() => localStorage.getItem('lgp.drive')) === null && drive.files.size === filesBefore && named(FILE), 'disconnect forgets the folder ID and leaves the Drive files in place');
  check(/권한을 취소/.test(await status(pa)), 'disconnect says what happened: ' + await status(pa));
  await play(pa); check(await pa.locator('#lgp-drive').isHidden(), 'after disconnecting the game bar has no Drive button');
  await a.close(); await b.close();
  check(!outside.length, 'no request to any other site: ' + outside.slice(0, 5).join(' '));
  check(errors.length === 0, 'no page errors ' + JSON.stringify(errors.slice(0, 5)));
} finally { await browser.close(); }
function localStorageHas(o, k) { return Object.prototype.hasOwnProperty.call(o, k); }
