import assert from 'node:assert/strict';
import {readFileSync,writeFileSync,mkdtempSync,rmSync,mkdirSync} from 'node:fs';
import {join,resolve} from 'node:path';
import {tmpdir} from 'node:os';
import {pathToFileURL} from 'node:url';
import ts from 'typescript';
const root=resolve(new URL('..',import.meta.url).pathname),tmp=mkdtempSync(join(tmpdir(),'chronica-city-'));
const code=ts.transpileModule(readFileSync(join(root,'lib/city-scene.ts'),'utf8'),{compilerOptions:{target:ts.ScriptTarget.ES2022,module:ts.ModuleKind.ES2022}}).outputText;
writeFileSync(join(tmp,'scene.mjs'),code);
const C=await import(pathToFileURL(join(tmp,'scene.mjs')));
let passed=0;
try{
 const calls=[];const ctx=new Proxy({},{get:(_,key)=>(...args)=>{for(const n of args)if(typeof n==='number')assert.ok(Number.isFinite(n));calls.push(key);},set:()=>true});
 for(const culture of Object.keys(C.citySprites))for(const [width,height] of [[1200,550],[360,620]])for(const time of [0,20,10000])C.paintCityTraffic(ctx,{},culture,time,'full',width,height);
 assert.equal(calls.filter(c=>c==='drawImage').length,8*2*3*18);console.log('PASS eight cultures render bounded sprites at desktop and mobile sizes');passed++;
 if(process.env.CHRONICA_CANVAS_MODULE){
  const native=await import(process.env.CHRONICA_CANVAS_MODULE),{createCanvas,loadImage}=native,atlas=await loadImage(join(root,'public/surface/residents.webp'));
  const out=process.env.CHRONICA_RENDER_DIR;
  if(out){mkdirSync(out,{recursive:true});const sheet=createCanvas(1200,1200),ctx=sheet.getContext('2d');let i=0;for(const culture of Object.keys(C.citySprites)){const city=await loadImage(join(root,'public/surface',culture+'.webp')),tile=createCanvas(600,300),context=tile.getContext('2d');context.drawImage(city,0,0,600,300);C.paintCityTraffic(context,atlas,culture,27,'full',600,300);ctx.drawImage(tile,i%2*600,Math.floor(i/2)*300);i++;}writeFileSync(join(out,'city-cultures.png'),sheet.toBuffer('image/png'));
   const city=await loadImage(join(root,'public/surface/umar.webp')),canvas=createCanvas(1200,550),context=canvas.getContext('2d');context.drawImage(city,0,0,1200,600);C.paintCityTraffic(context,atlas,'umar',27,'full',1200,550);writeFileSync(join(out,'umar-city.png'),canvas.toBuffer('image/png'));
   const begin=performance.now();for(let i=0;i<240;i++){context.clearRect(0,0,1200,550);C.paintCityTraffic(context,atlas,'umar',i/24,'full',1200,550);}console.log('Native Canvas traffic diagnostic (not a browser benchmark):',((performance.now()-begin)/240).toFixed(2),'ms/frame');
  }
  let cleanup,observer,resizeObserver,frameId=0;const frames=new Map(),listeners=new Map(),motionListeners=new Map(),motion={matches:false,addEventListener:(n,fn)=>motionListeners.set(n,fn),removeEventListener:n=>motionListeners.delete(n)},canvas=createCanvas(900,450);canvas.clientWidth=900;canvas.clientHeight=450;
  globalThis.__cityHooks={useRef:()=>({current:canvas}),useEffect:fn=>{cleanup=fn();}};
  globalThis.matchMedia=()=>motion;globalThis.devicePixelRatio=2;
  globalThis.document={hidden:false,addEventListener:(n,fn)=>listeners.set(n,fn),removeEventListener:n=>listeners.delete(n)};
  globalThis.requestAnimationFrame=fn=>{frames.set(++frameId,fn);return frameId;};globalThis.cancelAnimationFrame=id=>frames.delete(id);
  globalThis.IntersectionObserver=class{constructor(cb){this.cb=cb;observer=this;}observe(){this.cb([{isIntersecting:true}]);}disconnect(){this.disconnected=true;}};
  globalThis.ResizeObserver=class{constructor(cb){this.cb=cb;resizeObserver=this;}observe(){this.cb();}disconnect(){this.disconnected=true;}};
  let component=ts.transpileModule(readFileSync(join(root,'components/animated-city.tsx'),'utf8'),{compilerOptions:{target:ts.ScriptTarget.ES2022,module:ts.ModuleKind.ES2022,jsx:ts.JsxEmit.ReactJSX}}).outputText;
  component=component.replace(/import \{ useEffect, useRef \} from 'react';/, 'const {useEffect,useRef}=globalThis.__cityHooks;').replace("'@/lib/city-scene'","'./scene.mjs'").replace('"react/jsx-runtime"',JSON.stringify(import.meta.resolve('react/jsx-runtime')));
  writeFileSync(join(tmp,'component.mjs'),component);const UI=await import(pathToFileURL(join(tmp,'component.mjs')));
  // Use the actual native image directly; its src setter is replaced only for the loader test.
  Object.defineProperty(atlas,'src',{set(){queueMicrotask(()=>atlas.onload?.());},configurable:true});globalThis.Image=class{constructor(){return atlas;}};
  UI.AnimatedCity({race:12,paused:false,quality:'full'});await new Promise(r=>setImmediate(r));assert.equal(frames.size,1);assert.equal(canvas.width,1350);
  for(let time=100;time<=1200;time+=20){const callbacks=[...frames.values()];frames.clear();for(const cb of callbacks)cb(time);assert.equal(frames.size,1);}
  document.hidden=true;listeners.get('visibilitychange')();assert.equal(frames.size,0);document.hidden=false;listeners.get('visibilitychange')();assert.equal(frames.size,1);
  observer.cb([{isIntersecting:false}]);assert.equal(frames.size,0);observer.cb([{isIntersecting:true}]);assert.equal(frames.size,1);
  motion.matches=true;motionListeners.get('change')();assert.equal(frames.size,0);motion.matches=false;motionListeners.get('change')();assert.equal(frames.size,1);
  cleanup();assert.equal(frames.size,0);assert.equal(listeners.size,0);assert.equal(motionListeners.size,0);assert.ok(observer.disconnected&&resizeObserver.disconnected);
  for(const props of [{paused:true,quality:'full'},{paused:false,quality:'still'}]){UI.AnimatedCity({race:0,...props});await new Promise(r=>setImmediate(r));assert.equal(frames.size,0);cleanup();}
  console.log('PASS animation stops hidden, offscreen, paused and reduced-motion, resumes once, and releases every callback');passed++;
 }
 console.log(passed,'city animation checks passed.');
}finally{rmSync(tmp,{recursive:true,force:true});}
