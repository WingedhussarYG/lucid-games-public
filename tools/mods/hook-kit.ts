// Shared helpers for the games' mod hook tests (games/<game>/portable/mod-hooks.test.ts, run by tools/mods/test-hooks.mjs).
// Fakes just enough of a browser page for lib/lucid-mods.ts. All sample data is fictional.
export const notices:string[]=[];
function element(tag:string):any{const el:any={tag,style:{},dataset:{},children:[],textContent:'',setAttribute(k:string,v:string){el[k]=v;},append(...c:any[]){el.children.push(...c);},remove(){}};return el;}
export function fakePage(slug:string,mods?:unknown){
 const body=element('body');body.append=(...c:any[])=>{for(const x of c){body.children.push(x);if(x.id==='lucid-mods-notice')notices.push(x.children.map((k:any)=>k.textContent).join(' '));}};
 const doc={documentElement:{lang:'en-GB'},body,getElementById:(id:string)=>body.children.find((c:any)=>c.id===id)??null,createElement:element};
 (globalThis as any).document=doc;(globalThis as any).window={__PORTABLE__:{slug,mode:'player',...(mods?{mods}:{})}};
}
export function noPage(){delete (globalThis as any).window;delete (globalThis as any).document;}
export function manifest(game:string,content:Record<string,unknown>,{id='sample-mod-fc',version='1.0.0'}={}){
 return {schema:1,game,gameVersion:'test',mods:[{id,version,name:'Sample Mod Pack',author:'Sample Author',permissions:['names','images','text'],content,assets:['/__lucid_mods/'+id+'/assets/crests/sample-mod-fc.png']}]};
}
export const CREST='/__lucid_mods/sample-mod-fc/assets/crests/sample-mod-fc.png';
let failures=0,passes=0;
export function check(ok:unknown,label:string){if(ok){passes++;console.log('  ok  '+label);}else{failures++;console.log('  FAIL '+label);}}
export function done(game:string){console.log(game+': '+passes+' passed, '+failures+' failed');if(failures)process.exitCode=1;}
export const clone=<T>(v:T):T=>JSON.parse(JSON.stringify(v));
