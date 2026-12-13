// End-to-end check of browser play and the unified save file with Playwright Chromium.
//   node tests/play.mjs <origin> <work folder> [portable game id] [static game id, or - to skip the static game]
// The site must have been built with both games open. GAMES below says how each portable game starts a career.
import { createRequire } from 'node:module';
import fs from 'node:fs';
const { chromium } = createRequire(process.env.PLAYWRIGHT_REQUIRE || import.meta.url)('playwright');
const origin = process.argv[2] || 'http://127.0.0.1:8788', work = process.argv[3] || '.', P = process.argv[4] || 'pit-manager', S = (process.argv[5] || 'world-of-realms').replace(/^-$/, '');
import {PNG} from 'pngjs';const browser=await chromium.launch({executablePath:'/usr/bin/brave-browser',args:['--no-first-run','--enable-unsafe-swiftshader','--use-angle=swiftshader','--lang=ko-KR']});
const check = (ok, what) => { if (!ok) throw Error('FAILED: ' + what); console.log('ok   ' + what); };
const gameFrame = page => page.frames().find(f => f !== page.mainFrame() && /\/play\/[a-z-]+\/(frame|app)\//.test(f.url()));
const bars = async page => { let n = 0; for (const f of page.frames()) n += await f.locator('#lgp-bar, #portable-bar, #lucid-bar').count().catch(() => 0); return n; };
async function open(page, slug, query = '') {
  await page.goto(origin + '/play/' + slug + '/' + query);
  await page.waitForFunction(() => document.getElementById('lgp-status').dataset.state === 'stSaved', null, { timeout: 60000 });
  return gameFrame(page);
}
const GAMES={
 'e-champion-manager':{async start(f){await f.getByRole('button',{name:/^새 커리어$|^New career$/}).click();await f.getByRole('button',{name:/커리어 시작|Start career/}).click();}},
 'touchline-manager':{async start(f){await f.getByRole('button',{name:/SLOT 01/}).click();await f.getByRole('button',{name:/감독으로 부임하기|Take the job|Take charge as manager|Become manager/}).click()}}
};
for(const n of ['pit','gridiron','dugout'])GAMES[n+'-manager']={async start(f){await f.locator('input[type=text], input:not([type])').first().fill('E2E');await f.getByRole('button',{name:/커리어 시작|Start career/}).click();}};
const failed = [], errors = [], consoleErrors = [], watch = page => { page.on('response', r => { if (r.status() >= 400) failed.push(r.status() + ' ' + new URL(r.url()).pathname); }); page.on('pageerror', e => errors.push(String(e).slice(0, 200))); page.on('console', m => { if (m.type() === 'error') consoleErrors.push(m.text().slice(0, 200)); }); };

let page;try{
 const a=await browser.newContext({hasTouch:true,deviceScaleFactor:Number(process.env.DPR||1),locale:'ko-KR',viewport:{width:1536,height:965}});page=await a.newPage();watch(page);
 let f=await open(page,P);
 page.setDefaultTimeout(70000);await GAMES[P].start(f);await page.waitForTimeout(1400);
const frame=f;await f.locator('.club-week').first().waitFor({timeout:100000});
 const prev=f.locator('.club-time button').first(),dt=()=>f.locator('.club-week [aria-current=date]').first().getAttribute('title');
 const before=await dt();await prev.focus();await prev.press('Enter');await page.waitForTimeout(300);
 check(Date.parse(before)-Date.parse(await dt())===7*86400000,'calendar back with keyboard');
 await f.locator('.club-time button').nth(1).tap();await page.waitForTimeout(380);
 check(await dt()===before,'return to today by touch');
 page.setDefaultTimeout(60000);
 const sleep=async(ms=850)=>page.waitForTimeout(ms);
 const go=async name=>{await frame.getByText(name).filter({visible:true}).first().click();await sleep(1400)};
 await sleep(950);
 console.log('nav', (await frame.locator('body').innerText()).slice(0,520));
 check(await frame.locator('.club-week button').count()>=7,'calendar');
 await go(/메일함.*팬 SNS/);
 console.log('mail', (await frame.locator('.club-mail').first().innerText()).slice(0,540));
 check(await frame.locator(".club-inbox [data-notice]").count()>0,"dated dispatches");await frame.locator(".club-inbox > summary").first().click();await frame.locator(".club-inbox [data-notice] summary").first().click();await sleep(1100);check(!(await frame.locator(".club-inbox [data-notice] summary").first().innerText()).includes("●"),"read persists");
 await frame.locator('.club-mail details[data-brief="contract"] summary').first().click();
 await frame.locator('.pr-room').first().scrollIntoViewIfNeeded();
 await page.screenshot({path:work+'/mic.png'});
 let count=0;for(const n of [0,1,4,2,3]){
 await frame.locator('.pr-event[open] button[data-answer="'+n+'"]').first().click();count++;await frame.waitForFunction(i=>document.querySelectorAll('.pr-quote').length>=i,count,{timeout:50000});await sleep(650);
 console.log('answer',n,await frame.locator('.pr-quote').count(),(await frame.locator('.pr-question h4').allTextContents()).slice(0,2));}
 check(await frame.locator('.pr-quote').count()>=5,'question sequence');
 await frame.locator('.wm-tabs button').nth(1).click();await sleep();
 check(await frame.locator('.pr-thread').count()>=5,'fan threads');
 await frame.locator('.pr-thread').first().scrollIntoViewIfNeeded();await page.screenshot({path:work+'/sns.png'});
 if(!P.startsWith('touch')){
 await go(P.startsWith('dug')?/트레이드 · 계약/:P.startsWith('grid')?/트레이드·드래프트/:P.startsWith('pit')?/^드라이버$/:/^이적 시장$/);
 if(P.startsWith('dug'))await go(/FA · 재계약/);
 const desk=frame.locator('.fa-room').first();
 console.log('fa',(await desk.innerText()).slice(0,420));await desk.scrollIntoViewIfNeeded();await page.screenshot({path:work+'/fa.png'});
 await page.setViewportSize({width:420,height:900});for(const k of ['watch','mine','results','market']){await desk.locator('[data-market-tab="'+k+'"]').press('Enter');await sleep(180);check(await desk.getAttribute('data-agency')===k,k);}
 }
 check(!errors.length,'no page errors');console.log('PASSED',P);
} catch(e){console.error(String(e).slice(0,540));console.log('buttons',await page.frames().at(-1).locator('button').allTextContents());throw e}finally{await browser.close()}
