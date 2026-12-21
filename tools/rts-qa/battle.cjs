'use strict';
const {chromium}=require(process.env.PW_CORE||'playwright-core');
const {readFileSync:read,writeFileSync:write,mkdirSync,existsSync}=require('node:fs'),http=require('node:http'),path=require('node:path'),assert=require('node:assert/strict'),crypto=require('node:crypto');
const [folder,fixture,key,tag]=process.argv.slice(2);
const root=path.resolve(folder),dest=path.resolve('results',tag);mkdirSync(dest,{recursive:true});
const log=(a,b)=>console.log('RTS_'+a+' '+tag+' '+JSON.stringify(b));
const sw=!!process.env.SW_BROWSER;
const width=1250,height=760;
const server=http.createServer((req,res)=>{
 const name=decodeURIComponent(new URL(req.url,'http://localhost').pathname.slice(1))||'index.html';
 const file=path.resolve(root,name);
 if(!file.startsWith(root+path.sep)||!existsSync(file)||name.startsWith('.')){res.writeHead(404);res.end();return;}
 const b=read(file);res.writeHead(200,{'Content-Type':{'.mjs':'text/javascript','.js':'text/javascript','.json':'application/json','.ttf':'font/ttf','.html':'text/html; charset=utf-8','.wasm':'application/wasm'}[path.extname(file)]||'application/octet-stream','Content-Length':b.length});res.end(b);
});
let browser;
(async()=>{
 await new Promise(r=>server.listen(0,'127.0.0.1',r));
 const url='http://127.0.0.1:'+server.address().port+'/?lang=ko';
 browser=await chromium.launch(sw?{executablePath:process.env.SW_BROWSER,headless:true,args:['--no-sandbox','--use-gl=angle','--use-angle=swiftshader','--enable-unsafe-swiftshader','--disable-dev-shm-usage']}:{channel:'chrome',headless:false});
 const cdp=await browser.newBrowserCDPSession(),g=(await cdp.send('SystemInfo.getInfo')).gpu;
 const renderer=g.devices[0].deviceString;log('GPU',{renderer,webgl:g.featureStatus.webgl,compositing:g.featureStatus.gpu_compositing});
 if(!sw){assert.equal(g.featureStatus.webgl,'enabled');assert(!/swiftshader|llvmpipe|softpipe|software rasterizer/i.test(renderer));}
 const page=await browser.newPage({viewport:{width,height},locale:'ko-KR',deviceScaleFactor:1});page.setDefaultTimeout(100000);
 const errors=[],downloads=[],wasm=[];page.on('pageerror',e=>errors.push(e.message.slice(0,260)));page.on('download',()=>downloads.push('download'));page.on('crash',()=>log('CRASH','page'));
 page.on('response',r=>{if(/\.wasm\.gz/.test(r.url()))wasm.push([new URL(r.url()).pathname,r.status()]);});
 page.on('console',msg=>{if(/panic:|fatal error:|context lost|unreachable/i.test(msg.text())){errors.push(msg.text().slice(0,140));log('WARN',errors.at(-1))}});
 await page.addInitScript(()=>{
  if(top===self)return;
  const state=window.qaRTS={raf:[],draw:[],long:[],inputs:[],lost:0};
  let did=false;
  for(const proto of [WebGL2RenderingContext.prototype,WebGLRenderingContext.prototype]){
   for(const name of ['drawElements','drawArrays','drawElementsInstanced','drawArraysInstanced']){
    const fn=proto[name]; if(!fn)continue;
    proto[name]=function(...args){did=true;return Reflect.apply(fn,this,args)};
   }
  }
  function tick(){let t=performance.now();state.raf.push(t);if(did){state.draw.push(t);did=false}requestAnimationFrame(tick)}requestAnimationFrame(tick);
  new PerformanceObserver(l=>{for(let e of l.getEntries())state.long.push([e.startTime,e.duration])}).observe({type:'longtask',buffered:true});
  addEventListener('webglcontextlost',()=>state.lost++,true);
  for(const kind of ['keydown','keyup','wheel'])addEventListener(kind,e=>{if(!e.repeat)state.inputs.push([performance.now(),kind,e.code||e.deltaY])},true);
 });
 await page.goto(url,{waitUntil:'domcontentloaded'});await page.waitForFunction(()=>['ready','error'].includes(document.documentElement.dataset.engine),null,{timeout:160000});
 assert.equal(await page.evaluate(()=>document.documentElement.dataset.engine),'ready');
 const f=page.frames().find(x=>x.url().includes('/game/index.html'));
 const ss=async label=>{const b=await page.screenshot({path:dest+'/'+label+'.png'});log('SCREEN',{label,size:b.length});};
 const wait=t=>page.waitForTimeout(t);
 const ct=()=>f.evaluate(()=>performance.now());
 const click=async(x,y)=>{await page.mouse.move(x,y);await wait(sw?500:160);await page.mouse.down();await wait(sw?1350:300);await page.mouse.up();await page.mouse.move(624,325)};
 const raw=read(fixture);
 const saved=await page.evaluate(([k,v])=>{const bridge=window[k];const r=bridge.write('battle.rsav',Uint8Array.from(atob(v),c=>c.charCodeAt(0)));return [r,bridge.list(),bridge.read('battle.rsav').byteLength]},[key,raw.toString('base64')]);
 assert.deepEqual(saved,['',['battle.rsav'],raw.length]);log('LOAD',{bytes:raw.length,sha256:crypto.createHash('sha256').update(raw).digest('hex'),wasm});
 await wait(sw?3150:1800);await click(625,416);await wait(sw?1750:550);await ss('select');
 await click(1007,673);await wait(sw?5400:1850);await ss('start');
 const marks=[];
 async function measure(name,fn){const t=await ct(); await fn();const end=await ct();marks.push({name,t,end});log('STEP',{name,ms:Math.round(end-t)})}
 await measure('battle',async()=>wait(6200));
 await ss('battle');
 await measure('pan',async()=>{for(const k of ['ArrowRight','ArrowLeft','ArrowUp','ArrowDown']){await page.keyboard.down(k);await wait(sw?1300:590);await page.keyboard.up(k);await wait(290)}});await ss('pan');
 await measure('zoom',async()=>{for(const del of [-150,-150,-150,150,150,150,150,150,-150,-150]){await page.mouse.wheel(0,del);await wait(sw?650:445)}await wait(850)});
 await ss('zoom');
 const metrics=await f.evaluate(marks=>{
  let q=window.qaRTS; const ws=document.querySelector('canvas');const gl=ws.getContext('webgl2')||ws.getContext('webgl');const dbg=gl?.getExtension('WEBGL_debug_renderer_info');
  return {renderer:dbg&&gl.getParameter(dbg.UNMASKED_RENDERER_WEBGL),size:[ws.width,ws.height],lost:q.lost,stages:marks.map(({name,t,end})=>{
   const active=x=>x>=t&&x<=end;
   const draw=q.draw.filter(active),gaps=draw.slice(1).map((v,i)=>v-draw[i]).sort((a,b)=>a-b);
   const quant=n=>Math.round(gaps[Math.max(0,Math.ceil(gaps.length*n)-1)]||0);
   const long=q.long.filter(a=>active(a[0])).map(a=>a[1]);return {name,ms:Math.round(end-t),events:q.inputs.filter(a=>active(a[0])).length,raf:q.raf.filter(active).length,frames:draw.length,hz:+(draw.length*1000/(end-t)).toFixed(2),median:quant(.5),p95:quant(.95),max:quant(1),over250:gaps.filter(x=>x>250).length,longMax:Math.max(0,...long)} })};
 },marks);
 log('RESULT',metrics);write(dest+'/metrics.json',JSON.stringify({metrics,wasm,errors,downloads},null,2));
 await page.keyboard.down('F5');await wait(sw?1100:300);await page.keyboard.up('F5');await wait(sw?2650:1400);
 const encoded=await page.evaluate(k=>{const b=window[k],n=b.list().find(n=>n!=='battle.rsav');if(!n)return '';let s='';const a=b.read(n); for(let i=0;i<a.length;i+=4096)s+=String.fromCharCode(...a.subarray(i,i+4096));return btoa(s)},key);
 log('CHECK',{lost:metrics.lost,errors,downloads,save:encoded.length});if(encoded)write(dest+'/after.rsav',Buffer.from(encoded,'base64'));
 assert(encoded,'No new save after F5');assert.deepEqual(errors,[]);assert.deepEqual(downloads,[]);assert.equal(metrics.lost,0);assert.deepEqual(metrics.size,[width,height]);for(const s of metrics.stages)assert(s.frames>=2,'No rendered frames: '+s.name);
 assert(metrics.stages[1].events>=8);assert(metrics.stages[2].events>=10);
})().catch(err=>{console.error(err);process.exitCode=1}).finally(async()=>{if(browser)await browser.close();server.close()});
