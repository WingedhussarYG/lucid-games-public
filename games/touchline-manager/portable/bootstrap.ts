declare global {interface Window {__PORTABLE__:{mode:'player'|'sandbox';slug:string;title:string;saveDirectory:string;prefs:Record<string,string>};}}
const cfg=window.__PORTABLE__,nativeFetch=window.fetch.bind(window);
const pendingWrites=new Set<Promise<Response>>();
const track=(promise:Promise<Response>)=>{pendingWrites.add(promise);promise.then(()=>pendingWrites.delete(promise),()=>pendingWrites.delete(promise));return promise;};
let preferences={...cfg.prefs},pending:number|undefined;
const persist=()=>{clearTimeout(pending);pending=window.setTimeout(()=>track(nativeFetch('/__portable/preferences?mode='+cfg.mode,{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(preferences)})).catch(console.error),250);};
const local={getItem:(key:string)=>preferences[String(key)]??null,setItem:(key:string,value:unknown)=>{preferences[String(key)]=String(value);persist();},removeItem:(key:string)=>{delete preferences[String(key)];persist();},clear:()=>{preferences={};persist();},key:(index:number)=>Object.keys(preferences)[index]??null};
const storage=new Proxy(local,{get:(t,k)=>k==='length'?Object.keys(preferences).length:k in t?t[k as keyof typeof t]:preferences[String(k)],set:(_,k,v)=>{local.setItem(String(k),v);return true;},deleteProperty:(_,k)=>{local.removeItem(String(k));return true;}});
Object.defineProperty(window,'localStorage',{value:storage});
window.addEventListener('pagehide',()=>navigator.sendBeacon('/__portable/preferences?mode='+cfg.mode,new Blob([JSON.stringify(preferences)],{type:'application/json'})));
window.fetch=async(input:RequestInfo|URL,init?:RequestInit)=>{
 const request=new Request(input instanceof Request?input:new URL(String(input),location.origin),init);const u=new URL(request.url);
 if(u.origin===location.origin&&(u.pathname.startsWith('/api/')||u.pathname.startsWith('/data/'))){
  const headers=new Headers(request.headers);headers.set('X-Portable-Mode',cfg.mode);
  const response=nativeFetch(new Request(request,{headers}));return ['GET','HEAD'].includes(request.method)?response:track(response);
 }
 return nativeFetch(request);
};
document.addEventListener('click',event=>{
 const a=(event.target as HTMLElement)?.closest('a');if(!a)return;
 const u=new URL(a.href,location.href);
 if(u.origin===location.origin&&u.pathname.startsWith('/data/')){u.searchParams.set('mode',cfg.mode);a.href=u.href;}
 if(u.origin===location.origin&&['/signin','/signout','/callback'].includes(u.pathname)){event.preventDefault();location.href='/';}
 else if(u.origin===location.origin&&(u.pathname==='/pvp'||u.pathname==='/empire-link')){event.preventDefault();alert('온라인 연동은 지원하지 않습니다.');}
});
export const mode=cfg.mode;
export function PortableToolbar(){return null;}

(window as unknown as {lucidDesktop?:{onBeforeClose:(callback:()=>Promise<void>)=>void}}).lucidDesktop?.onBeforeClose(async()=>{clearTimeout(pending);while(pendingWrites.size)await Promise.all([...pendingWrites]);const r=await nativeFetch('/__portable/preferences?mode='+cfg.mode,{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(preferences)});if(!r.ok)throw Error('설정 저장을 완료하지 못했습니다.');});
