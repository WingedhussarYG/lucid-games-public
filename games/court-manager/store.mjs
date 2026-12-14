import {validatePortableState} from './portable/routes.mjs'
import {me} from './world.mjs'
export const boot=window.__PORTABLE__,edition='public'
let queue=Promise.resolve()
export let slots=[],active=1,mode=boot?.mode||'player'
export async function request(path,body){
 const r=await fetch(path,{method:body?'POST':'GET',headers:{'content-type':'application/json','x-portable-mode':mode},body:body?JSON.stringify(body):undefined})
 if(!r.ok)throw Error('Save error '+r.status)
 return r.json()
}
function local(slot,write){
 return new Promise((resolve,reject)=>{
 let r=indexedDB.open('CM1-'+edition+'-'+mode,1)
 r.onupgradeneeded=()=>r.result.createObjectStore('slots')
 r.onerror=()=>reject(r.error)
 r.onsuccess=()=>{
 let db=r.result,tx=db.transaction('slots',write?'readwrite':'readonly'),store=tx.objectStore('slots')
 let q=slot?store.get(slot):store.getAll(),out
 q.onsuccess=()=>{out=q.result;if(write){if((out?.rev||'')!==write.rev){tx.abort();return}out={...write,rev:crypto.randomUUID(),slot};store.put(out,slot)}}
 tx.onabort=()=>{db.close();reject(Error('Conflict'))};tx.oncomplete=()=>{db.close();resolve(out)}
 }
 })
}
export async function refresh(m=mode){mode=m;slots=boot?await request('/api/court'):(await local()).map(r=>({...r.summary,slot:r.slot,rev:r.rev}));return slots}
export async function load(slot){await queue;let r=boot?await request('/api/court?slot='+slot):await local(slot);validatePortableState(r.state);if(r.state.sandbox!==(mode==='sandbox'))throw Error('Mode');active=slot;return r.state}
export function save(s,slot=active){
 active=slot;s.slot=slot;s.edition=edition;s.revision++
 let t=me(s),summary={slot,sandbox:s.sandbox,teamName:s.role==='national'?s.nat:t.name,title:s.role==='national'?s.nat:t.name,leagueName:s.l,day:s.year+' / '+s.day,careerId:s.careerId}
 let state=JSON.parse(JSON.stringify(s));validatePortableState(state)
 let job=queue.then(async()=>{
 let payload={state,summary,rev:slots.find(x=>x.slot===slot)?.rev||''}
 let result=boot?await request('/api/court?slot='+slot,payload):await local(slot,payload)
 slots=slots.filter(x=>x.slot!==slot);slots.push({...summary,rev:result.rev})
 })
 queue=job.catch(()=>{});return job
}
export function verify(s){validatePortableState(s);if(s.sandbox!==(mode==='sandbox'))throw Error('Mode')}
export function exportSave(s){
 let a=document.createElement('a'),url=URL.createObjectURL(new Blob([JSON.stringify(s)],{type:'application/json'}))
 a.href=url;a.download='Court-'+edition+'-'+s.year+'-'+s.day+'.json';a.click();setTimeout(()=>URL.revokeObjectURL(url),2000)
}

export const drain=()=>queue
