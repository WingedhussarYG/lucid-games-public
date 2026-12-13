// End-to-end check of browser play and the unified save file with Playwright Chromium.
//   node tests/play.mjs <origin> <work folder> [portable game id] [static game id, or - to skip the static game]
// The site must have been built with both games open. GAMES below says how each portable game starts a career.
import { createRequire } from 'node:module';
import fs from 'node:fs';
const { chromium } = createRequire(process.env.PLAYWRIGHT_REQUIRE || import.meta.url)('playwright');
const origin = process.argv[2] || 'http://127.0.0.1:8788', work = process.argv[3] || '.', P = process.argv[4] || 'pit-manager', S = (process.argv[5] || 'world-of-realms').replace(/^-$/, '');
import {PNG} from 'pngjs';const browser=await chromium.launch({channel:'chromium',args:['--no-first-run','--enable-unsafe-swiftshader','--use-angle=swiftshader','--lang=ko-KR']});
const check = (ok, what) => { if (!ok) throw Error('FAILED: ' + what); console.log('ok   ' + what); };
const gameFrame = page => page.frames().find(f => f !== page.mainFrame() && /\/play\/[a-z-]+\/(frame|app)\//.test(f.url()));
const bars = async page => { let n = 0; for (const f of page.frames()) n += await f.locator('#lgp-bar, #portable-bar, #lucid-bar').count().catch(() => 0); return n; };
async function open(page, slug, query = '') {
  await page.goto(origin + '/play/' + slug + '/' + query);
  await page.waitForFunction(() => document.getElementById('lgp-status').dataset.state === 'stSaved', null, { timeout: 60000 });
  return gameFrame(page);
}
const GAMES={
 'touchline-manager':{async start(f){await f.getByRole('button',{name:/SLOT 01/}).click();await f.getByRole('button',{name:/감독으로 부임하기|Take the job|Take charge as manager|Become manager/}).click()}}
};
for(const n of ['pit','gridiron','dugout'])GAMES[n+'-manager']={async start(f){await f.locator('input[type=text], input:not([type])').first().fill('E2E');await f.getByRole('button',{name:/커리어 시작|Start career/}).click();}};
const failed = [], errors = [], consoleErrors = [], watch = page => { page.on('response', r => { if (r.status() >= 400) failed.push(r.status() + ' ' + new URL(r.url()).pathname); }); page.on('pageerror', e => errors.push(String(e).slice(0, 200))); page.on('console', m => { if (m.type() === 'error') consoleErrors.push(m.text().slice(0, 200)); }); };

let page;try{
 const a=await browser.newContext({deviceScaleFactor:Number(process.env.DPR||1),locale:'ko-KR',viewport:{width:1440,height:900}});page=await a.newPage();watch(page);console.log("Browser",browser.version());
 page.on('console',m=>{if(m.text().startsWith('Response '))console.log(m.text())});

 let f=await open(page,P);
 page.setDefaultTimeout(110000);await GAMES[P].start(f);await page.waitForTimeout(1400);
 const click=async re=>{await f.locator('button,[role=tab],a').filter({hasText:re}).first().click({timeout:97000});};
 console.log((await f.locator('body').innerText()).slice(0,540));
 if(P==='gridiron-manager')await click(/^경기$/);
 if(P==='dugout-manager'&&!(await f.locator('.arena-wide').count()))await click(/^홈$|^구단 홈$|^경기$/);
 if(P==='pit-manager'){
  await f.locator('.club-week').first().waitFor();await click(/^레이스$/);
  for(const name of ['주말 입장','연습 주행','예선 진행','레이스 시작']){
   await f.getByRole('button',{name,exact:true}).first().click({timeout:97000});await page.waitForTimeout(850);
  }
 }else{
  await f.getByRole("button",{name:"경기 시작",exact:true}).first().click({timeout:97000});
 }
 await f.locator('.match3d-bar').first().waitFor({timeout:80000});

 await f.evaluate(()=>{
 window.tr={ids:0,remove:0,events:[],lost:0,restore:0,states:[],blanks:0,fail:0};let tr=window.tr;
 new MutationObserver(rr=>{for(const r of rr)for(const [ns,prop] of [[r.addedNodes,'ids'],[r.removedNodes,'remove']])for(const node of ns)if(node.nodeType===1&&(node.matches('canvas')||node.querySelector('canvas'))){tr[prop]++;tr.events.push(prop+':'+node.nodeName)}}).observe(document.body,{childList:true,subtree:true});
 document.addEventListener('webglcontextlost',()=>tr.lost++,true);document.addEventListener('webglcontextrestored',()=>tr.restore++,true)
 setInterval(()=>{let st=(window.__lucidMatch3D||window.__lucidRace3D)?.stats(),box=document.querySelector('.match3d-box'),v=box?.querySelector('canvas');let msg=[st?.stamp,st?.frames,st?.fps?.toFixed(1),st?.tier,st?.running,v?.width,box?.dataset.match3d||box?.dataset.race3d,document.querySelector('.match3d-note')?.textContent].join('|');if(tr.states.at(-1)!==msg)tr.states.push(msg);if(!v&&tr.ids)tr.blanks++},400)
 })
 if(process.env.LOW)await f.evaluate(()=>{for(let k of ['dugout','gridiron','match','race'])localStorage.setItem('lucid.'+k+'3d.tier','2')});
 const button=f.locator('.match3d-bar button').filter({hasText:/^3D$/}).first();
 await button.evaluate(el=>{el.scrollIntoView({block:'center',behavior:'instant'}); document.addEventListener('click',()=>{window.tr.clicked=performance.now()},{capture:true,once:true})})
 await page.waitForTimeout(1500)
 await f.evaluate(()=>{const start=performance.now();for(let ev of ['pointerdown','pointerup','click'])document.addEventListener(ev,()=>console.log("Response "+ev+" "+Math.round(performance.now()-start)),{capture:true,once:true});
 let printed=false;const t=window.setInterval(()=>{if(printed)return;const count=window.__lucidMatch3D?.stats()?.frames;if(count){console.log("Response first frames "+count+" "+Math.round(performance.now()-start));printed=true;window.clearInterval(t)}},200)});
 const t0=Date.now()
 console.log('Button hit',await button.evaluate(el=>{const r=el.getBoundingClientRect();return [el.contains(document.elementFromPoint(r.x+r.width/2,r.y+r.height/2)),r.top]}))
 const pos=await button.boundingBox();
 const clickPending=page.mouse.click(pos.x+pos.width*.5,pos.y+pos.height*.5).then(()=>console.log('Pointer events acknowledged', Date.now()-t0)).catch(err=>console.log('Result',String(err).slice(0,100)));
 await f.waitForFunction(()=>window.tr.clicked&&document.querySelector('.match3d-bar button[aria-pressed="true"]')?.textContent==='3D',null,{timeout:150000});
 console.log('3D chosen with a mouse after ms',Date.now()-t0)
 
 console.log('Click returned',Date.now()-t0);
 const box=f.locator('.match3d-box');await box.waitFor({timeout:97000});
 await f.waitForSelector('[data-match3d="ready"],[data-race3d="ready"]',{timeout:97000});await box.scrollIntoViewIfNeeded();console.log("to ready",await f.evaluate(()=>performance.now()-tr.clicked));
 for(let i=0;i<+(process.env.ITER||9);i++){if(i===1||i===2)await page.setViewportSize({width:i===1?1100:1536,height:i===1?722:965});
 if(i===6){await box.evaluate(el=>{el.style.display='none'});await page.waitForTimeout(200);await box.evaluate(el=>{el.style.removeProperty('display')});await box.scrollIntoViewIfNeeded();}
 if(i===3||i===4){const ex=box.locator('.tv-expand-key');await ex.focus();await ex.press('Enter',{timeout:50000});await box.evaluate((el,want)=>{if(!!document.fullscreenElement!==want)console.log('Expand',el.getBoundingClientRect().width)},i===3);await page.waitForTimeout(1200);}
 await page.waitForTimeout(2250);const png=PNG.sync.read(await page.screenshot({clip:await box.boundingBox(),timeout:97000}));let lit=0,count=0;for(let y=Math.floor(.27*png.height);y<png.height*.8;y+=8)for(let x=Math.floor(.25*png.width);x<png.width*.75;x+=8){const j=(y*png.width+x)*4;count++;if(Math.max(...png.data.slice(j,j+3))>43)lit++;}
 check(lit>count*.25,'picture '+i+' '+(lit/count).toFixed(2));console.log('state',await f.evaluate(()=>[tr.ids,tr.remove,tr.states.at(-1),tr.blanks,tr.lost]));}
 console.log("diagnostics",JSON.stringify(await f.evaluate(()=>window.tr)));
 check(await f.evaluate(()=>tr.ids===1&&tr.remove===0&&tr.blanks===0&&tr.lost===0),'no unexpected broadcast resets');
 check(!errors.length,'no uncaught error');
 await page.screenshot({path:work+'/'+P+'.jpg'});
 if(process.env.RESTORE){const before=await f.evaluate(()=>{const gl=document.querySelector('.match3d-box canvas').getContext('webgl2');const e=gl.getExtension('WEBGL_lose_context');e.loseContext();setTimeout(()=>e.restoreContext(),1350);return (window.__lucidMatch3D||window.__lucidRace3D).stats().frames;});await f.waitForFunction(n=>(window.__lucidMatch3D||window.__lucidRace3D)?.stats().frames>n+2&&tr.restore===1,before,{timeout:97000});console.log('RESTORED',before,await f.evaluate(()=>[tr.lost,tr.restore,tr.ids,tr.remove,tr.states.at(-1)]));check(await f.evaluate(n=>tr.lost===1&&tr.restore===1&&tr.remove===0&&(window.__lucidMatch3D||window.__lucidRace3D)?.stats().frames>n,before),'no renderer reset on WebGL recovery');}
}catch(e){console.log('UI failure',await page.frames().at(-1).locator('button').allTextContents().catch(()=>[]));throw e;}finally{console.log('errors',errors,consoleErrors.slice(-3),failed);await browser.close()}
