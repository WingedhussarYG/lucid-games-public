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
export async function refresh(m=mode){mode=m;slots=boot?await request('/api/court'):(await local()).map(r=>({...r.summary,slot:r.slot,rev:r.rev}));points=[];try{await listPoints()}catch{historyError=true}return slots}
export async function load(slot){await queue;let r=boot?await request('/api/court?slot='+slot):await local(slot);validatePortableState(r.state);if(r.state.sandbox!==(mode==='sandbox'))throw Error('Mode');active=slot;return r.state}
export function save(s,slot=active,safe=false){
 s.slot=slot;s.edition=edition;s.revision++
 let t=me(s),summary={slot,sandbox:s.sandbox,teamName:s.role==='national'?s.nat:t.name,title:s.role==='national'?s.nat:t.name,leagueName:s.l,day:s.year+' / '+s.day,careerId:s.careerId}
 let state=JSON.parse(JSON.stringify(s));validatePortableState(state)
 let job=queue.then(async()=>{
 let payload={state,summary,rev:slots.find(x=>x.slot===slot)?.rev||''}
 const entry=slots.find(x=>x.slot===slot)
 if(entry&&(safe||entry.careerId!==state.careerId))await checkpoint(await previous(slot,payload.rev),'safety')
 let result=boot?await request('/api/court?slot='+slot,payload):await local(slot,payload)
 active=slot;slots=slots.filter(x=>x.slot!==slot);slots.push({...summary,rev:result.rev})
 try{await automatic(state)}catch{historyError=true}
 })
 queue=job.catch(()=>{});return job
}
export function verify(s){validatePortableState(s);if(s.sandbox!==(mode==='sandbox'))throw Error('Mode')}
export function exportSave(s){
 let a=document.createElement('a'),url=URL.createObjectURL(new Blob([JSON.stringify(s)],{type:'application/json'}))
 a.href=url;a.download='Court-'+edition+'-'+s.year+'-'+s.day+'.json';a.click();setTimeout(()=>URL.revokeObjectURL(url),2000)
}

export const drain=()=>queue

import {fingerprint} from './portable/routes.mjs'
export let points=[],historyError=false
const endpoint='/api/court-history'
function historyDB(id,body){
 if(boot)return request(endpoint+(id?'?id='+encodeURIComponent(id):''),body)
 return new Promise((resolve,reject)=>{
  const req=indexedDB.open('Court-History-'+edition+'-'+mode,1)
  req.onupgradeneeded=()=>{for(const n of ['meta','states'])req.result.createObjectStore(n)}
  req.onerror=()=>reject(req.error)
  req.onsuccess=()=>{
   const db=req.result,tx=db.transaction(['meta','states'],body?'readwrite':'readonly')
   const meta=tx.objectStore('meta'),states=tx.objectStore('states')
   let result
   if(body?.remove){meta.delete(id);states.delete(id)}
   else if(body){meta.add(body.meta,body.meta.id);states.add(body.state,body.meta.id)}
   else result=id?states.get(id):meta.getAll()
   tx.onabort=()=>{db.close();reject(tx.error)}
   tx.oncomplete=()=>{db.close();resolve(result?.result||body?.meta)}
  }
 })
}
export async function listPoints(){
 points=(await historyDB()).sort((a,b)=>b.time-a.time)
 historyError=false
}
export async function removePoint(id){
 if(!points.some(r=>r.id===id))throw Error('Checkpoint')
 await historyDB(id,{remove:true})
 points=points.filter(r=>r.id!==id)
}
export async function checkpoint(s,kind='manual'){
 const state=JSON.parse(JSON.stringify(s))
 verify(state)
 const {careerId,slot,year,day,phase}=state
 const meta={careerId,slot,year,day,phase,kind,id:crypto.randomUUID(),time:Date.now(),name:state.role==='national'?state.nat:me(state).name,digest:await fingerprint(state)}
 const saved=await historyDB(null,{meta,state})
 points.unshift(saved)
 historyError=false
 const keep={auto:16,season:40,safety:10}[kind]
 if(keep)for(const old of points.filter(r=>r.slot===slot&&r.kind===kind).slice(keep))await removePoint(old.id)
 return saved
}
export async function readPoint(id){
 const r=points.find(x=>x.id===id)
 if(!r)throw Error('Checkpoint')
 const state=await historyDB(id)
 verify(state)
 if(state.careerId!==r.careerId||state.slot!==r.slot||await fingerprint(state)!==r.digest)throw Error('Checksum')
 return state
}
async function automatic(state){
 const old=points.find(r=>r.slot===state.slot&&r.careerId===state.careerId&&['season','auto'].includes(r.kind))
 if(!old||old.year!==state.year||state.phase==='off'&&old.phase!=='off')await checkpoint(state,'season')
 else if(state.day-old.day>=7||state.day<old.day)await checkpoint(state,'auto')
}
async function previous(slot,rev){
 const r=boot?await request('/api/court?slot='+slot):await local(slot)
 if(!r||r.rev!==rev)throw Error('Conflict')
 return r.state
}
export async function restore(id,slot){
 await queue
 const state=await readPoint(id)
 const old=slots.find(x=>x.slot===slot)
 if(old){
  const prior=await previous(slot,old.rev)
  if(prior.careerId===state.careerId){
   // Keep transaction IDs already handed to the parent game even when rewinding.
   for(const key of ['receipts','dividends']){
    const list=state.parentSupport[key]??=[]
    for(const r of prior.parentSupport?.[key]||[])if(!list.some(x=>x.id===r.id))list.push(r)
   }
  }
  state.revision=Math.max(state.revision,prior.revision)
 }
 await save(state,slot,true)
 return state
}
