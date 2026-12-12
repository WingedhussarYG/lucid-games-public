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
// "7일 진행" hands the next week to the staff; the result is kept with "경기 결과 확정" (touchline, dugout)
async function delegate7(frame) {
  await frame.getByRole('button', { name: /^(7일 진행|Advance 7 days)$/ }).first().click();
  await frame.getByRole('button', { name: /경기 결과 확정|Confirm (?:match |game )?results?/ }).first().click({ timeout: 180000 });
}
// Dugout: "대회 일정 · 대진표" -> the league's "· 포스트시즌" competition -> "라운드별 대진표"; opens with no page error, and with
// rounds drawn when the season has reached its postseason (needRounds: the converted sample ends with the regular season)
async function postseason(frame, how, needRounds) {
  const e0 = errors.length, c0 = consoleErrors.length;
  await frame.locator('button, a, [role=tab], [role=menuitem]', { hasText: /^\s*(대회 일정 · 대진표|Competition schedule · Brackets)\s*$/ }).first().click();
  const tb = frame.locator('.tournament-browser'); await tb.waitFor({ timeout: 15000 });
  const pick = tb.locator('select').last(), options = await pick.locator('option').evaluateAll(o => o.map(x => ({ value: x.value, text: x.textContent })));
  const ps = options.find(o => /포스트시즌|Postseason/.test(o.text)); if (ps) { await pick.selectOption(ps.value); await frame.page().waitForTimeout(800); }
  const byRound = tb.getByRole('button', { name: /라운드별 대진표|Bracket by round/ }); if (await byRound.count()) await byRound.first().click();
  await frame.page().waitForTimeout(1500);
  const rounds = await tb.locator('.tb-round').count(), games = await tb.locator('.tb-round article').count(), shown = (await tb.innerText()).trim().length;
  await frame.page().screenshot({ path: work + '/bracket-' + how.replace(/\W+/g, '-') + '.png' });
  const news = [...errors.slice(e0), ...consoleErrors.slice(c0)];
  check(ps && shown > 40 && !news.length && (!needRounds || games > 0), `postseason bracket opens in the ${how} with no page error: ${ps?.text.trim() ?? 'no postseason listed'}, ${rounds} rounds, ${games} games` + (news.length ? ': ' + JSON.stringify(news.slice(0, 3)) : ''));
}
// How each portable game starts a career, and where it lists its save slots.
const GAMES = {
  // the career library in German: each slot's "Gespeichert <date>" in German date order
  'pit-manager': { api: '/api/saves', dateLabel: [{ lang: 'en', re: /SAVED CAREERS\s*Saved careers/, what: 'its saved-careers heading', open: f => f.locator('button, [role=tab], a').filter({ hasText: /^Career saves/ }).first().click() }, { lang: 'de', re: /Gespeichert \d{1,2}\.\d{1,2}\.\d{4}/, open: f => f.locator('button, [role=tab], a').filter({ hasText: /^Karriere-Speicherst/ }).first().click() }], async start(frame) {        // name, then "start career"
    await frame.locator('input[type=text], input:not([type])').first().fill('E2E');
    await frame.getByRole('button', { name: /커리어 시작|Start career/ }).click(); }, advance: delegate7 },
  'gridiron-manager': { dateLabel: { lang: 'de', re: /Gespeichert \d{1,2}\.\d{1,2}\.\d{4}/, open: f => f.locator('[role=tab], button').filter({ hasText: /^Speichern$/ }).first().click() }, api: '/api/saves', english: 'en-US', async start(frame) {   // name if asked, then "start career" with the default team
    await frame.getByPlaceholder(/이름 입력|Enter (your |a )?name|Name/).first().fill('E2E');
    await frame.getByRole('button', { name: /커리어 시작|Start career/ }).click(); }, advance: delegate7,
    tabs: [/^(구단·국가 정보|Teams & countries)$/] },   // the Teams & countries tab crashed before v36-public.9
  'dugout-manager': { dateLabel: { lang: 'de', re: /Gespeichert \d{1,2}\.\d{1,2}\.\d{4}/, open: f => f.locator('button, [role=tab], a').filter({ hasText: /^Karriere-Speicherst/ }).first().click() }, api: '/api/saves', async start(frame) {     // name, then "start career" with the default club
    await frame.locator('input[type=text], input:not([type])').first().fill('E2E');
    await frame.getByRole('button', { name: /커리어 시작|Start career/ }).click(); }, advance: delegate7, view: postseason },
  'touchline-manager': { api: '/api/saves', async start(frame) {  // slot 1, then take the default club job
    await frame.getByRole('button', { name: /SLOT 01/ }).click();
    await frame.getByRole('button', { name: /감독으로 부임하기|Take the job|Take charge as manager|Become manager/ }).click(); }, advance: delegate7,
    async roster(frame, team) {   // "전체 로스터·등번호", then the club's squad
      await frame.getByRole('button', { name: /^(전체 로스터·등번호|Full rosters?.*)$/ }).first().click(); await frame.page().waitForTimeout(2000);
      const pick = frame.locator('select').filter({ has: frame.locator(`option[value="${team}"]`) }).first();
      await pick.selectOption(team); await frame.page().waitForTimeout(2000); } },
  'e-champion-manager': { api: '/api/careers', async start(frame) { // "new career", then start with the first club in slot 1
    await frame.getByRole('button', { name: /^새 커리어$|^New career$/ }).click();
    await frame.getByRole('button', { name: /커리어 시작|Start career/ }).click(); },
    // "자동 진행" with the 7-day period, then "결과 적용" in the results dialog; twice
    played: 'two weeks played', async advance(frame) {
      for (let k = 0; k < 2; k++) {
        await frame.getByRole('button', { name: /^(자동 진행|Auto advance|Advance time)$/ }).first().click();
        await frame.getByRole('button', { name: /^(결과 적용|Apply results)$/ }).first().click({ timeout: 300000 }); await frame.page().waitForTimeout(3000);
      } },
    async enView(frame) {   // "Fixtures · Results": each played match labelled with the winner's short name ("LN win")
      await frame.getByRole('button', { name: /^(경기 일정|Fixtures)/ }).first().click(); await frame.page().waitForTimeout(3000);
      return [await frame.locator('body').innerText()]; },
    // after play: the date has passed LGP_PREVIOUS_PAST (day of year) and a Swiss stage drawn since then has its fixtures
    async afterPlay(frame) {
      const st = await frame.evaluate(async () => { const r = await (await fetch('/api/careers?slot=1')).json(); return typeof r.state === 'string' ? JSON.parse(r.state) : r.state; });
      const past = Number(process.env.LGP_PREVIOUS_PAST || 0), date = d => new Date(Date.UTC(st.year, 0, 1 + d)).toISOString().slice(0, 10);
      const swiss = st.competitions.filter(c => c.kind === 'swiss' && c.start > past).map(c => ({ name: c.name, teams: c.teams.length, drawn: st.fixtures.filter(f => f.comp === c.id).length, played: st.fixtures.filter(f => f.comp === c.id && f.result).length }));
      check(st.day > past && swiss.some(c => c.teams > 0 && c.drawn > 0), `play passes ${date(past)} (now ${date(st.day)}) and the Swiss stage is drawn: ` + JSON.stringify(swiss));
    } },
  // chronica: pick the first offered leader, then "문명 창설 · 출항"; time runs by itself (10 s a day), so "advance" waits for days
  'chronica-divina': { api: '/api/game', stateUrl: () => '/api/game', strictEnglish: true, list: j => j.state?.started ? ['started'] : [], async start(frame) {
    await frame.getByRole('button', { name: /(탐사|Exploration) \d+ · (지식|Knowledge) \d+/ }).first().click();
    await frame.getByRole('button', { name: /문명 창설 · 출항|Found .*|Set sail/ }).click(); },
    played: 'days pass', async advance(frame) {
      const day = async () => (await frame.evaluate(async () => (await (await fetch('/api/game')).json()).state)).day, d0 = await day();
      for (let i = 0; i < 90 && await day() < d0 + 2; i++) await frame.page().waitForTimeout(1000); },
    async roster(frame) {   // "제국·외교": the empires of the galaxy
      await frame.getByRole('tab', { name: /(제국·외교|Empire.*Diplomacy)/ }).first().click(); await frame.page().waitForTimeout(2000); },
    async enView(frame) {   // every tab: galaxy, planets, trade, fleets, empires, research, megastructures
      const out = [await frame.locator('body').innerText()], tabs = frame.getByRole('tab'), n = await tabs.count();
      for (let i = 0; i < n; i++) { await tabs.nth(i).click().catch(() => {}); await frame.page().waitForTimeout(1500); out.push(await frame.locator('body').innerText()); }
      return out; } },
  // azure: choose the first starting admiral; play is an inn night (or a day's work in the square) through the game's own action
  // API, as its buttons send it; a GET answer carries the server clock, so advance itself checks that the saved revision moved
  'azure-voyage': { api: '/api/game?mode=player', stateUrl: () => '/api/game?mode=player', list: j => j.state && j.state.admiral !== null ? ['player'] : [], async start(frame) {
    await frame.getByRole('button', { name: /^(이 제독으로 출항|Set sail with this admiral)$/ }).first().click(); },
    played: 'a day in port', async advance(frame) {
      const r = await frame.evaluate(async () => {
        const get = async () => (await fetch('/api/game?mode=player', { cache: 'no-store' })).json(), j0 = await get(), said = [];
        for (const action of [{ type: 'rest' }, { type: 'work' }, { type: 'pray' }]) {
          const j = await get(), r = await fetch('/api/game?mode=player', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ action, revision: j.revision }) });
          const b = await r.json(); said.push(action.type + ' ' + r.status + ' ' + (b.error || ''));
          if (r.ok) return { ok: b.revision > j0.revision, said };
        }
        return { ok: false, said };
      });
      check(r.ok, 'a day passes in port and saves: ' + r.said.join('; ')); await frame.page().waitForTimeout(2000); },
    async roster(frame) {   // "항구": the port the fleet lies in, with this week's raid boss of that port
      await frame.getByRole('tab', { name: /^(항구|Port)$/ }).first().click(); await frame.page().waitForTimeout(2000); },
    async named(frame) {    // "함대": the fleets and ships under the names the player gave them
      await frame.getByRole('tab', { name: /^(함대|Fleets?)$/ }).first().click(); await frame.page().waitForTimeout(2000); } },
  // bluewater: no career to found; play is a sortie, left at once from the pause menu ("작전 포기 · 항구로"), which saves
  'bluewater-command': { api: '/api/game?mode=player', stateUrl: () => '/api/game?mode=player', list: j => j.revision > 0 || j.profile?.xp > 0 || j.history?.length ? ['player'] : [],
    async start(frame) { await GAMES['bluewater-command'].advance(frame); },
    async roster(frame) {   // "강적 토벌": the raid bosses and the raid history under their public names
      await frame.getByRole('tab', { name: /^(강적 토벌|Raids?.*)$/ }).first().click(); await frame.page().waitForTimeout(2500); },
    played: 'a sortie', async advance(frame) {   // from the "항구" (port) tab, where the sortie button is
      await frame.getByRole('tab', { name: /^(항구|Port|Harbou?r)$/ }).first().click({ timeout: 5000 }).catch(() => {}); await frame.page().waitForTimeout(1500);
      await frame.getByRole('button', { name: /^(출항|Sortie|Set sail)$/ }).first().click(); await frame.page().waitForTimeout(8000);
      await frame.getByRole('button', { name: /^(일시정지|Pause)$/ }).first().click(); await frame.page().waitForTimeout(1500);
      await frame.getByRole('button', { name: /작전 포기|Abandon/ }).first().click(); await frame.page().waitForTimeout(4000); },
    // "강적 토벌" (raids), "전투 기록" (battle log) and "함장 · 제독" (officers): the raid history and the people under the public
    // names; for the converted career (converted true) LGP_PREVIOUS_VIEW_EXPECT names (separated by |) must be on these tabs
    async view(frame, how, converted) {
      const seen = [];
      for (const [label, name] of [['강적 토벌', /^(강적 토벌|Raids?.*)$/], ['전투 기록', /^(전투 기록|Battle (log|record).*)$/], ['함장 · 제독', /^(함장 · 제독|Captains.*)$/]]) {
        const e0 = errors.length; await frame.getByRole('tab', { name }).first().click(); await frame.page().waitForTimeout(2500);
        const t = await frame.locator('body').innerText(), hit = leaks(t, forbidden()); seen.push(t);
        await frame.page().screenshot({ path: work + '/view-' + how.replace(/\W+/g, '-') + '-' + seen.length + '.png' });
        check(errors.length === e0 && t.length > 300 && !hit.length, `"${label}" tab (${how}) opens with no page error and none of the listed names` + (hit.length ? ': ' + hit.slice(0, 5).join(', ') : ''));
      }
      const want = converted ? (process.env.LGP_PREVIOUS_VIEW_EXPECT || '').split('|').filter(Boolean) : [];
      if (want.length) {   // the officers of the other era ("현대전", modern): each era keeps its own fleet and people
        const era = name => frame.getByRole('tab', { name }).first();
        await era(/^(현대전|Modern.*)$/).click(); await frame.page().waitForTimeout(2500);
        await frame.getByRole('tab', { name: /^(함장 · 제독|Captains.*)$/ }).first().click(); await frame.page().waitForTimeout(2500);
        const t = await frame.locator('body').innerText(), hit = leaks(t, forbidden()); seen.push(t);
        await frame.page().screenshot({ path: work + '/view-' + how.replace(/\W+/g, '-') + '-modern-officers.png' });
        check(t.length > 300 && !hit.length, `"함장 · 제독" tab of the modern era (${how}) shows none of the listed names` + (hit.length ? ': ' + hit.slice(0, 5).join(', ') : ''));
        // names not seen so far, looked up in the captain roster ("함선별 함장"), which lists every captain of the era
        const rest = want.filter(n => !seen.join('\n').includes(n));
        if (rest.length) {
          await frame.getByRole('button', { name: /^(함선별 함장|By ship.*)$/ }).first().click().catch(() => {}); await frame.page().waitForTimeout(1500);
          for (const n of rest) { const box = frame.getByPlaceholder(/이름|name/i).first(); await box.fill(n); await frame.page().waitForTimeout(1500);
            const r = await frame.locator('body').innerText(); seen.push(r); check(!leaks(r, forbidden()).length, `the captain roster found by "${n}" (${how}) shows none of the listed names`); }
          await frame.getByPlaceholder(/이름|name/i).first().fill(''); await frame.page().screenshot({ path: work + '/view-' + how.replace(/\W+/g, '-') + '-roster.png' });
        }
        await era(/^(역사전|Historical.*)$/).click(); await frame.page().waitForTimeout(2000);
      }
      if (want.length) { const all = seen.join('\n'), missing = want.filter(n => !all.includes(n)); check(!missing.length, 'the converted career shows the public names on these tabs: ' + want.join(', ') + (missing.length ? ' (missing ' + missing.join(', ') + ')' : '')); }
    } },
  // one group profile per player, created on first visit at week 1: progress is a saved week advance
  'sports-empire': { api: '/api/empire', dateLabel: { lang: 'en', re: /Auto-save · \d{1,2}:\d{2}/, open: async () => {} }, list: j => j.state?.week > 1 ? ['week ' + j.state.week] : [], async start(frame) {
    await frame.getByRole('button', { name: /^(1주 진행|Advance 1 week|1 week)$/ }).click(); },
    played: 'a month played', async advance(frame) { await frame.getByRole('button', { name: /^(1개월 진행|Advance 1 month|1 month)$/ }).first().click(); },
    // "구단 포트폴리오": the owned clubs on screen, each club's name, stake kind and share from the game's own state, and
    // (club given) that club's "경영실", which shows the stake held
    async portfolio(frame, club) {
      const nav = () => frame.getByRole('button', { name: /^(구단 포트폴리오|Club portfolio|Portfolio)$/ }).first();
      await nav().click(); await frame.page().waitForTimeout(2500);
      const j = await frame.evaluate(async () => (await fetch('/api/empire')).json()), screen = await frame.locator('body').innerText();
      let office = '';
      if (club) {
        // the "경영실" button inside the club's own card (the nearest ancestor holding the name and a single such button)
        const buttons = frame.getByRole('button', { name: /경영실|Office/ }), i = await buttons.evaluateAll((bs, club) => bs.findIndex(b => {
          for (let e = b.parentElement; e; e = e.parentElement) if (e.innerText.includes(club)) return [...e.querySelectorAll('button')].filter(x => /경영실|Office/.test(x.textContent)).length === 1; return false; }), club);
        if (i >= 0) { await buttons.nth(i).click(); await frame.page().waitForTimeout(2500);
          office = await frame.locator('[role=dialog]').first().innerText().catch(() => frame.locator('body').innerText()); await frame.page().screenshot({ path: work + '/portfolio-office.png' });
          await frame.page().keyboard.press('Escape'); await frame.page().waitForTimeout(1000); }
      }
      return { screen, office, week: j.state.week, clubs: j.state.clubs.map(c => ({ name: c.name, kind: c.acquisition?.kind || 'full', share: c.acquisition?.share ?? 100 })) };
    } },
};
if (!GAMES[P]) throw Error('tests/play.mjs does not know how to start ' + P);
const EN = GAMES[P].english || 'en-GB';   // the English the game uses (Gridiron: en-US)
async function start(frame) {
  await GAMES[P].start(frame);
  // poll from here: a waitForFunction predicate that returns a promise counts as true at once
  for (let i = 0; i < 120 && !(await slots(frame).catch(() => [])).length; i++) await frame.page().waitForTimeout(500);
}
const failed = [], errors = [], consoleErrors = [], watch = page => { page.on('response', r => { if (r.status() >= 400) failed.push(r.status() + ' ' + new URL(r.url()).pathname); }); page.on('pageerror', e => errors.push(String(e).slice(0, 200))); page.on('console', m => { if (m.type() === 'error') consoleErrors.push(m.text().slice(0, 200)); }); };
// GAMES[P].tabs: tabs of the career screen that must open without a page error (and leave the screen drawn)
async function openTabs(frame, how) {
  for (const name of GAMES[P].tabs || []) {
    const e0 = errors.length, c0 = consoleErrors.length, tab = frame.getByRole('tab', { name }).first();
    await tab.click(); await frame.page().waitForTimeout(3000);
    // a crash unmounts the whole screen, tab included: report that instead of waiting on the missing tab
    const selected = await tab.getAttribute('aria-selected', { timeout: 5000 }).catch(() => 'gone'), label = (await tab.innerText({ timeout: 2000 }).catch(() => String(name))).trim(), shown = (await frame.locator('body').innerText()).trim().length;
    await frame.page().screenshot({ path: work + '/tab-' + how + '.png' });
    const news = [...errors.slice(e0), ...consoleErrors.slice(c0)];
    check(selected === 'true' && shown > 200 && !news.length, `"${label}" tab opens (${how}) with no page error (${shown} characters on screen` + (selected === 'gone' ? ', tab no longer on screen' : '') + ')' + (news.length ? ': ' + JSON.stringify(news.slice(0, 3)) : ''));
  }
}
// GAMES[P].enView(frame): the screens to read once the game is switched to English with the bar's language menu (it
// returns their texts); none may keep a line with Hangul, and the given names (expect) must be among them
async function englishPass(p, how, expect = []) {
  await p.selectOption('select[data-lgp-lang]', 'en'); await p.waitForTimeout(1500);
  await p.waitForFunction(() => document.getElementById('lgp-status').dataset.state === 'stSaved'); const f = gameFrame(p);
  await f.waitForFunction(en => document.documentElement.lang === en, EN, { timeout: 30000 }); await p.waitForTimeout(3000);
  const texts = await GAMES[P].enView(f), all = texts.join('\n'), missing = expect.filter(n => !all.includes(n));
  const left = [...new Set(all.split('\n').filter(l => /[가-힣]/.test(l) && l.trim() !== '한국어').map(l => l.trim().slice(0, 60)))];
  await p.screenshot({ path: work + '/english-' + how.replace(/\W+/g, '-') + '.png' });
  if (left.length || missing.length) fs.writeFileSync(work + '/english-' + how.replace(/\W+/g, '-') + '.txt', texts.map((t, i) => '=== screen ' + i + '\n' + t).join('\n'));
  check(!left.length && !missing.length, `the ${how} in English keeps no Hangul on ${texts.length} screen(s)` + (expect.length ? ' and shows ' + expect.join(', ') : '') + (left.length ? ': ' + JSON.stringify(left.slice(0, 6)) : '') + (missing.length ? ' (missing ' + missing.join(', ') + ')' : ''));
}
// GAMES[P].dateLabel { lang, re, open }: a saved-at label in another language (switched with the bar's language menu), on
// the screen open(frame) shows; afterwards the bar goes back to Korean
async function dateLabel(p, how) {
  const saved = () => p.waitForFunction(() => document.getElementById('lgp-status').dataset.state === 'stSaved');
  for (const d of [GAMES[P].dateLabel].flat()) {   // one spec or a list of them, each in its own language
    await p.selectOption('select[data-lgp-lang]', d.lang); await p.waitForTimeout(1500); await saved(); const f = gameFrame(p);
    await f.waitForFunction(l => document.documentElement.lang.startsWith(l), d.lang, { timeout: 30000 }); await p.waitForTimeout(3000);
    await d.open(f); await p.waitForTimeout(2500); const m = (await f.locator('body').innerText()).match(d.re);
    await p.screenshot({ path: work + '/date-label-' + d.lang + '.png' });
    check(!!m, `the ${how} shows ${d.what || 'its saved-at label'} in ${d.lang}: ` + (m ? m[0].replace(/\s+/g, ' ') : 'missing /' + d.re.source + '/'));
    await p.selectOption('select[data-lgp-lang]', 'ko'); await p.waitForTimeout(1500); await saved();
  }
}
// share of Hangul among the letters of the game frame, and the Korean lines that are left
async function english(frame) {
  const t = await frame.locator('body').innerText(), ko = (t.match(/[가-힣]/g) || []).length, latin = (t.match(/[A-Za-z]/g) || []).length;
  return { ko, latin, left: [...new Set(t.split('\n').filter(l => /[가-힣]/.test(l) && l.trim() !== '한국어').map(l => l.trim().slice(0, 40)))] };
}
// Korean runs on an English screen that are not names stored in the game (GAMES[P].campaignNames: names made in the
// campaign's own language stay as stored); null when the game has no such names
async function foreignRuns(frame, left) {
  if (!GAMES[P].campaignNames) return null;
  const stored = (await frame.evaluate(async u => await (await fetch(u)).text(), GAMES[P].api)).replace(/\s+/g, '');
  return left.flatMap(l => l.match(/[가-힣][가-힣0-9]*(?:\s+[가-힣0-9]+)*/g) || []).filter(r => !stored.includes(r.replace(/\s+/g, '')));
}
const slots = async frame => { const j = await frame.evaluate(async api => (await fetch(api)).json(), GAMES[P].api); return GAMES[P].list ? GAMES[P].list(j) : j.slots.map(s => s.slot); };
// A unified save file from the previous edition (LGP_PREVIOUS_SAVE; such files stay outside the public tree): imported on
// the home page, where the game's migrate-private.mjs converts it; then the career opens under the public names
// (LGP_PREVIOUS_EXPECT: names that must be on the screen, separated by |) and goes on: a week is played and saved.
// LGP_PREVIOUS_FORBID: path of a file (kept outside the public tree) with one name per line that must not appear,
// neither on the screen after the import nor anywhere in the saved career (checked in a unified save file export).
// A forbid list <name>.txt is read together with <name>-sports.txt next to it when that exists (the sports team's own list).
// Either file may be missing, but not both. LGP_FORBID_CASE=sensitive matches the names case-sensitively (sports' e-champ list).
const forbidList = f => { if (!f) return []; const files = [...new Set([f, f.replace(/\.txt$/, '-sports.txt')])].filter(x => fs.existsSync(x));
  if (!files.length) throw Error('no forbid list at ' + f);
  return [...new Set(files.flatMap(x => fs.readFileSync(x, 'utf8').split('\n').map(l => l.trim()).filter(l => l && !l.startsWith('#'))))]; };
const forbidden = () => forbidList(process.env.LGP_PREVIOUS_FORBID);
// a name with a Latin letter or digit at an edge only counts there as a whole word (a short name is not matched inside a longer word); Hangul
// edges stay plain substrings, so a name followed by a particle still counts
const leaks = (text, names) => names.filter(n => new RegExp((/^[a-z0-9]/i.test(n) ? '(?<![A-Za-z0-9])' : '') + n.replace(/[.*+?^${}()|[\]\\]/g, '\\$&') + (/[a-z0-9]$/i.test(n) ? '(?![A-Za-z0-9])' : ''), process.env.LGP_FORBID_CASE === 'sensitive' ? '' : 'i').test(text));
async function previousEdition(file, expect) {
  const forbid = forbidden();
  const c = await browser.newContext({ locale: 'ko-KR', viewport: { width: 1280, height: 800 }, acceptDownloads: true }), p = await c.newPage(); watch(p);
  await p.goto(origin + '/'); await p.waitForSelector('#saves[data-ready="1"]'); p.on('dialog', d => d.accept());
  // the progress bar is watched from before the upload: a quick conversion shows it for less than a polling interval
  await p.evaluate(() => { const el = document.getElementById('save-progress'); window.__lgpBarSeen = !!el && !el.hidden;
    if (el) new MutationObserver(() => { if (!el.hidden) window.__lgpBarSeen = true; }).observe(el, { attributes: true, attributeFilter: ['hidden'] }); });
  const t0 = Date.now();
  await p.setInputFiles('#save-upload', file);
  for (let i = 0; i < 600 && !/적용했습니다|실패|아닙니다/.test(await p.locator('#save-status').textContent()); i++) await p.waitForTimeout(500);
  const bar = await p.evaluate(() => window.__lgpBarSeen);
  const seconds = (Date.now() - t0) / 1000, said = await p.locator('#save-status').textContent();
  console.log(`time previous-edition import (file chosen to applied) ${seconds.toFixed(1)} s`);
  check(/변환했습니다: 게임 \d+개, 버린 항목 \d+개/.test(said) && !said.includes('실패'), 'previous-edition file converted and applied: ' + said);
  check(bar, 'a progress bar is shown while the file is converted and applied');
  const frame = await open(p, P); await frame.waitForFunction(() => window.__lgpWeb?.ready, null, { timeout: 60000 }); await p.waitForTimeout(4000);
  const api = () => frame.evaluate(async u => JSON.stringify(await (await fetch(u)).json()), GAMES[P].api);
  const before = await api(), text = await frame.locator('body').innerText();
  check((await slots(frame)).length > 0, 'converted career is in the game: ' + JSON.stringify(await slots(frame)));
  if (expect.length) check(expect.every(n => text.includes(n) || before.includes(n)), 'public names shown: ' + expect.join(', '));
  // LGP_PREVIOUS_KEEP: names the player typed in the old game (a ship or fleet name) stay as typed even when they hold a word
  // from the list; they must be there, and the rest of the screen and state is checked without them
  const keepPrev = (process.env.LGP_PREVIOUS_KEEP || '').split('|').filter(Boolean);
  if (keepPrev.length) check(keepPrev.every(n => (text + before).includes(n)), 'the converted career keeps the player-typed names ' + JSON.stringify(keepPrev));
  const hay = keepPrev.reduce((t, n) => t.split(n).join(' '), text + before);
  if (forbid.length) { const hit = leaks(hay, forbid); if (hit.length) fs.writeFileSync(work + '/forbid-hit.txt', text + '\n=== state\n' + before); check(!hit.length, `none of the ${forbid.length} listed names on the screen` + (hit.length ? ': ' + hit.slice(0, 5).join(', ') : '')); }
  await p.screenshot({ path: work + '/previous-' + P + '-opened.png' });
  // LGP_PREVIOUS_STAKE "club:share": a minority stake that the converted portfolio must hold, before and after the play below
  const stake = (process.env.LGP_PREVIOUS_STAKE || '').split(':'), owned = async when => {
    const f = await GAMES[P].portfolio(frame, stake[0]), s = f.clubs.find(c => c.name === stake[0]);
    await p.screenshot({ path: work + '/previous-' + P + '-portfolio-' + when.replace(/\W+/g, '-') + '.png' });
    check(expect.every(n => f.screen.includes(n)) && !leaks(f.screen, forbid).length, `portfolio (${when}) shows the public clubs: ` + f.clubs.map(c => `${c.name} ${c.kind} ${c.share}%`).join(', '));
    if (stake[0]) check(s && s.kind === 'minority' && s.share === Number(stake[1]) && new RegExp('지분 ' + stake[1] + '%|/ ' + stake[1] + '%').test(f.office) && !leaks(f.office, forbid).length, `the ${stake[1]}% stake in ${stake[0]} is held and shown in its office (${when}): ` + JSON.stringify(s));
    return f;
  };
  const start = GAMES[P].portfolio ? await owned('converted') : null;
  if (GAMES[P].advance) {
    await GAMES[P].advance(frame);
    let after = before; for (let i = 0; i < 60 && after === before; i++) { await p.waitForTimeout(1000); after = await api(); }
    await p.screenshot({ path: work + '/previous-' + P + '-continued.png' });
    check(after !== before, 'the converted career goes on and saves (' + (GAMES[P].played || 'a week played') + ')');
    if (start) { const end = await owned('after ' + (GAMES[P].played || 'play')); check(end.week >= start.week + 4, `a month of play: week ${start.week} -> ${end.week}`); }
    if (GAMES[P].afterPlay) await GAMES[P].afterPlay(frame);
    if (GAMES[P].view) await GAMES[P].view(frame, 'converted career', true);
  }
  if (GAMES[P].dateLabel) await dateLabel(p, 'converted career');
  // LGP_PREVIOUS_EN_EXPECT: names (separated by |) the converted career shows in English (GAMES[P].enView)
  if (GAMES[P].enView) await englishPass(p, 'converted career', (process.env.LGP_PREVIOUS_EN_EXPECT || '').split('|').filter(Boolean));
  if (forbid.length) {   // the whole saved career, as the unified save file holds it
    await p.goto(origin + '/'); await p.waitForSelector('#saves[data-ready="1"]');
    const [download] = await Promise.all([p.waitForEvent('download', { timeout: 300000 }), p.click('#save-download')]);
    const saved = fs.readFileSync(await download.path(), 'utf8'), hit = leaks(keepPrev.reduce((t, n) => t.split(n).join(' '), saved), forbid);
    if (keepPrev.length) check(keepPrev.every(n => saved.includes(n)), 'the saved career keeps the player-typed names ' + JSON.stringify(keepPrev));
    check(saved.length > 1000 && !hit.length, `none of the ${forbid.length} listed names in the saved career` + (hit.length ? ': ' + hit.slice(0, 5).join(', ') : ''));
  }
  await c.close();
}
// A public save made on an older build (LGP_PUBLIC_SAVE; kept in scratch), whose career holds names a later build renames.
// LGP_PUBLIC_FORBID: file (kept outside the public tree) with the old names, which the file must hold before the import
// and which must be gone after it; LGP_PUBLIC_EXPECT: new names (separated by |), one of which must be on the screen and
// in the stored career; LGP_PUBLIC_TEAM: club whose squad (GAMES[P].roster) lists the renamed player.
async function publicRename(file) {
  const old = forbidList(process.env.LGP_PUBLIC_FORBID);
  const expect = (process.env.LGP_PUBLIC_EXPECT || '').split('|').filter(Boolean), raw = fs.readFileSync(file, 'utf8');
  // LGP_PUBLIC_SAME=1: a save from a build that already had the expected name (nothing to rename) must keep it, and the
  // listed names (a later build's names for it) must not appear
  if (process.env.LGP_PUBLIC_SAME === '1') check(old.length && expect.some(n => raw.includes(n)) && !leaks(raw, old).length, 'the older public save already holds the expected name: ' + expect.filter(n => raw.includes(n)).join(', '));
  else check(old.length && expect.length && leaks(raw, old).length > 0, `the older public save holds the old name (${leaks(raw, old).length} of ${old.length} forms)`);
  const c = await browser.newContext({ locale: 'ko-KR', viewport: { width: 1280, height: 800 }, acceptDownloads: true }), p = await c.newPage(); watch(p);
  await p.goto(origin + '/'); await p.waitForSelector('#saves[data-ready="1"]'); p.on('dialog', d => d.accept());
  await p.setInputFiles('#save-upload', file);
  for (let i = 0; i < 600 && !/적용했습니다|실패|아닙니다/.test(await p.locator('#save-status').textContent()); i++) await p.waitForTimeout(500);
  const said = await p.locator('#save-status').textContent(); check(said.includes('적용했습니다') && !said.includes('실패'), 'older public save imported: ' + said);
  let frame = await open(p, P); await p.waitForTimeout(4000);
  const slot = (await slots(frame))[0], url = GAMES[P].stateUrl ? GAMES[P].stateUrl(slot) : GAMES[P].api + '/' + slot, stored = () => frame.evaluate(async u => await (await fetch(u)).text(), url);
  const loaded = await stored();
  if (leaks(loaded, old).length || !expect.some(n => loaded.includes(n))) fs.writeFileSync(work + '/public-rename-loaded.json', loaded);
  check(!leaks(loaded, old).length && expect.some(n => loaded.includes(n)), 'the loaded career has the new name and not the old one' + (leaks(loaded, old).length ? ': still ' + leaks(loaded, old).join(', ') : ''));
  await GAMES[P].roster(frame, process.env.LGP_PUBLIC_TEAM);
  const screen = await frame.locator('body').innerText(); await p.screenshot({ path: work + '/public-rename-roster.png' });
  // LGP_PUBLIC_SCREEN_EXPECT: names for that screen when they differ from LGP_PUBLIC_EXPECT ('-': the new name is not on any
  // fixed screen, e.g. a raid boss of another week; the screen must still be free of the old name)
  const onScreen = process.env.LGP_PUBLIC_SCREEN_EXPECT === '-' ? null : (process.env.LGP_PUBLIC_SCREEN_EXPECT || '').split('|').filter(Boolean);
  const want = onScreen?.length ? onScreen : expect;
  check(!leaks(screen, old).length && (!onScreen || want.some(n => screen.includes(n))), 'the squad screen shows ' + (onScreen ? 'the new name and ' : '') + 'not the old one: ' + want.filter(n => screen.includes(n)).join(', '));
  // LGP_PUBLIC_KEEP: names the player typed in the older build (ship, fleet ...), which must come through the import as typed,
  // also where they contain a word that the build renames elsewhere (GAMES[P].named: the screen that lists them)
  const keep = (process.env.LGP_PUBLIC_KEEP || '').split('|').filter(Boolean);
  if (keep.length) {
    check(keep.every(n => raw.includes(n)), 'the older public save holds the player-typed names ' + JSON.stringify(keep));
    const lost = keep.filter(n => !loaded.includes(n)); check(!lost.length, 'the loaded career keeps the player-typed names as typed' + (lost.length ? ', changed: ' + JSON.stringify(lost) : ''));
    if (GAMES[P].named) { await GAMES[P].named(frame); const t = await frame.locator('body').innerText(), gone = keep.filter(n => !t.includes(n)); await p.screenshot({ path: work + '/public-rename-named.png' });
      check(!gone.length, 'the screen shows the player-typed names as typed' + (gone.length ? ', missing: ' + JSON.stringify(gone) : '')); }
  }
  // A game whose state keeps an action guard (saveControl.lastActionRevision; requests below it are refused as stale): the
  // import must store a revision at or above it, and a slot left under it by an earlier import must be repaired on load.
  // Here the slot is put under its guard (revision 3, as the import of earlier site builds left it), then the game reloads.
  const guard = (() => { try { const j = JSON.parse(loaded); return (j.state || j)?.saveControl?.lastActionRevision; } catch { return undefined; } })();
  if (Number.isSafeInteger(guard) && guard > 3) {
    const rev = async () => (await frame.evaluate(async u => (await (await fetch(u, { cache: 'no-store' })).json()).revision, url));
    const r0 = await rev(); check(r0 >= guard, `the import stores a revision at or above the game's action guard (${r0} >= ${guard})`);
    const stuck = await frame.evaluate(async ({ slug, url }) => {
      const db = window.__lgpWeb.db; let rows = 0;
      for (const [t] of db.exec("SELECT name FROM sqlite_master WHERE type='table'")[0].values) {
        const cols = (db.exec('PRAGMA table_info("' + t + '")')[0]?.values || []).map(r => r[1]);
        if (cols.includes('state') && cols.includes('revision')) { db.run('UPDATE "' + t + '" SET revision=3 WHERE instr(state, \'"lastActionRevision"\') > 0'); rows += db.getRowsModified(); }
      }
      const bytes = db.export(); db.run('PRAGMA foreign_keys=ON');
      await new Promise((res, rej) => { const r = indexedDB.open('lgp-game-' + slug + '-player', 1); r.onerror = () => rej(r.error); r.onsuccess = () => { const t = r.result.transaction('kv', 'readwrite'); t.objectStore('kv').put(bytes, 'sqlite'); t.oncomplete = () => { r.result.close(); res(); }; t.onerror = () => rej(t.error); }; });
      const j = await (await fetch(url, { cache: 'no-store' })).json();
      const r = await fetch(url, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ action: { type: 'rest' }, revision: j.revision }) });
      return { rows, revision: j.revision, refused: r.status === 409 };
    }, { slug: P, url });
    check(stuck.rows === 1 && stuck.revision < guard && stuck.refused, `a slot put under its action guard (revision ${stuck.revision} < ${guard}) refuses actions, as imports of earlier builds left it`);
    frame = await open(p, P); await p.waitForTimeout(4000);
    const r1 = await rev(); check(r1 >= guard, `the stuck slot is repaired when the game loads (revision ${r1} >= ${guard})`);
  }
  const before = await stored(); await GAMES[P].advance(frame);
  let after = before; for (let i = 0; i < 60 && after === before; i++) { await p.waitForTimeout(1000); after = await stored(); }
  check(after !== before, 'the renamed career goes on and saves (' + (GAMES[P].played || 'a week played') + ')');
  if (GAMES[P].enView) await englishPass(p, 'renamed career');
  await p.goto(origin + '/'); await p.waitForSelector('#saves[data-ready="1"]');
  const [download] = await Promise.all([p.waitForEvent('download', { timeout: 300000 }), p.click('#save-download')]);
  const saved = fs.readFileSync(await download.path(), 'utf8');
  check(saved.length > 1000 && !leaks(saved, old).length && expect.some(n => saved.includes(n)), 'the saved career (unified save file) has the new name and not the old one');
  if (keep.length) check(keep.every(n => saved.includes(n)), 'the saved career keeps the player-typed names ' + JSON.stringify(keep));
  await c.close();
}
try {
  { // first screen (slot choice / new career) for a browser set to English, before any career exists
    const e = await browser.newContext({ locale: EN, viewport: { width: 1280, height: 800 } }), pe = await e.newPage(); watch(pe);
    const fe = await open(pe, P); await fe.waitForFunction(en => document.documentElement.lang === en, EN, { timeout: 30000 }); await pe.waitForTimeout(3000);
    const r = await english(fe); await pe.screenshot({ path: work + '/first-screen-en.png' });
    if (r.left.length) console.log('note Korean left on the English first screen: ' + JSON.stringify(r.left.slice(0, 10)));
    const other = await foreignRuns(fe, r.left);
    if (other) check(r.latin > 60 && !other.length, `first screen is in English for an English browser apart from the stored names (${r.left.length} name lines kept)` + (other.length ? ': ' + JSON.stringify(other.slice(0, 8)) : ''));
    else if (GAMES[P].strictEnglish) check(r.latin > 60 && !r.left.length, 'first screen is in English for an English browser, no line with Hangul' + (r.left.length ? ': ' + JSON.stringify(r.left.slice(0, 6)) : ''));
    else check(r.latin > 60 && r.ko / (r.ko + r.latin) < 0.05, 'first screen is in English for an English browser (' + r.ko + ' Hangul of ' + (r.ko + r.latin) + ' letters)');
    if (GAMES[P].enFirst) check(GAMES[P].enFirst.test(await fe.locator('body').innerText()), 'the English first screen shows ' + GAMES[P].enFirst.source);
    await e.close(); }
  const a = await browser.newContext({ locale: 'ko-KR', viewport: { width: 1280, height: 800 }, acceptDownloads: true }), page = await a.newPage(); watch(page);
  let frame = await open(page, P);
  check(await bars(page) === 1, 'exactly one home bar above ' + P);
  check((await page.locator('#lgp-home').textContent()).includes('홈으로'), 'bar offers "home"');
  check((await frame.evaluate(() => document.documentElement.lang)).startsWith('ko'), 'game follows the browser language');
  { const t = await frame.locator('body').innerText(), m = t.match(/로그인|로그아웃|계정 변경|계정별|서버 저장|ChatGPT/); check(!m, 'no sign-in or account wording in ' + P + (m ? ': ' + t.slice(Math.max(0, m.index - 30), m.index + 30) : '')); }
  await start(frame); const made = await slots(frame); check(made.length === 1, 'career started in ' + P + ' (slots ' + JSON.stringify(made) + ')');
  await openTabs(frame, 'ko');
  if (GAMES[P].view) await GAMES[P].view(frame, 'new career', false);
  await page.selectOption('select[data-lgp-lang]', 'en'); await page.waitForTimeout(1500);
  await page.waitForFunction(() => document.getElementById('lgp-status').dataset.state === 'stSaved'); frame = gameFrame(page);
  await frame.waitForFunction(en => document.documentElement.lang === en, EN, { timeout: 30000 });
  check((await page.locator('#lgp-home').textContent()).includes('Home'), 'language switch reaches the bar and the game');
  { await page.waitForTimeout(4000); const { ko, latin, left } = await english(frame);
    if (left.length) console.log('note Korean left on the English career screen: ' + JSON.stringify(left.slice(0, 10)));
    const other = await foreignRuns(frame, left);
    if (other) {
      check(latin > 300 && !other.length, `career screen is in English apart from the campaign's stored names (${left.length} name lines kept)` + (other.length ? ': ' + JSON.stringify(other.slice(0, 8)) : ''));
    } else if (GAMES[P].strictEnglish) check(latin > 300 && !left.length, 'career screen is in English, no line with Hangul' + (left.length ? ': ' + JSON.stringify(left.slice(0, 6)) : ''));
    else check(latin > 300 && ko / (ko + latin) < 0.05, 'career screen is in English (' + ko + ' Hangul of ' + (ko + latin) + ' letters)'); }
  await openTabs(frame, 'en');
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
  if (process.env.LGP_PREVIOUS_SAVE) await previousEdition(process.env.LGP_PREVIOUS_SAVE, (process.env.LGP_PREVIOUS_EXPECT || '').split('|').filter(Boolean));
  if (process.env.LGP_PUBLIC_SAVE) await publicRename(process.env.LGP_PUBLIC_SAVE);
  check(failed.length === 0, 'no failed requests ' + JSON.stringify(failed.slice(0, 5)));
  check(errors.length === 0, 'no page errors ' + JSON.stringify(errors.slice(0, 5)));
} finally { await browser.close(); }
