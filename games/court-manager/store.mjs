import {validatePortableState,slotSummary,nextRevision,courtEnvelope,decodeCourt,branchRelation} from './portable/routes.mjs'
import {me} from './world.mjs'
export const boot=window.__PORTABLE__,edition='public'
let queue=Promise.resolve()
export let slots=[],active=1,mode=boot?.mode||'player'
export async function request(path,body){
 const r=await fetch(path,{method:body?'POST':'GET',headers:{'content-type':'application/json','x-portable-mode':mode},body:body?JSON.stringify(body):undefined})
 if(!r.ok)throw Object.assign(Error('Save error '+r.status),{status:r.status})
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
export async function refresh(m=mode){
 await queue
 if(!['player','sandbox'].includes(m)||boot&&m!==boot.mode)throw Error('Mode')
 mode=m;slots=[];points=[]
 slots=boot?await request('/api/court'):(await local()).map(r=>({...r.summary,slot:r.slot,rev:r.rev}))
 try{await listPoints()}catch{historyError=true}
 return slots
}
const current=slot=>boot?request('/api/court?slot='+slot):local(slot)
function track(slot,state,rev){
 slots=slots.filter(x=>x.slot!==slot);slots.push({...slotSummary(state),slot,rev})
 active=slot
}
export async function load(slot){
 await queue
 const r=await current(slot)
 verify(r.state)
 if(r.state.slot!==slot)throw Error('Slot')
 track(slot,r.state,r.rev)
 return r.state
}
const conflict=()=>Object.assign(Error('Conflict'),{status:409})
export function save(s,slot=active,safe=false){
 if(!Number.isInteger(slot)||slot<1||slot>5||s.edition&&s.edition!==edition)throw Error('Slot')
 const state=JSON.parse(JSON.stringify({...s,slot,edition}))
 verify(state)
 const job=queue.then(async()=>{
  const old=slots.find(x=>x.slot===slot),rev=old?.rev||''
  try{
   const replacing=old&&(safe||old.careerId!==state.careerId||!old.head||s.slot!==slot)
   let prior
   if(replacing){
    prior=await previous(slot,rev)
    await checkpoint(prior,'safety')
   }else if(old){
    // A prior save queued by this game may have finished after this snapshot was taken.
    if(s.lineage?.head!==old.head)throw conflict()
    state.revision=s.revision
    state.lineage=s.lineage
   }
   nextRevision(state,prior)
   verify(state)
   const payload={state,summary:slotSummary(state),rev}
   const r=boot?await request('/api/court?slot='+slot,payload):await local(slot,payload)
   if(!r?.rev)throw Error('Missing revision')
   Object.assign(s,{slot,edition,revision:state.revision,lineage:state.lineage})
   if(prior?.careerId===s.careerId&&state.parentSupport)for(const key of ['receipts','dividends']){
    const rows=(s.parentSupport??={})[key]??=[]
    for(const record of state.parentSupport[key])if(!rows.some(r=>r.id===record.id))rows.push(record)
   }
   track(slot,state,r.rev)
   try{await automatic(state)}catch{historyError=true}
  }catch(error){
   if(error.status===409||error.message==='Conflict'){
    // Keep the slot revision stale until the player explicitly chooses a copy.
    // A retry must not replace another device's career by silently loading its rev.
    try{await checkpoint(state,'conflict');error.notice='conflictSaved'}
    catch{historyError=true;error.notice='historyError'}
   }
   throw error
  }
 })
 queue=job.catch(()=>{})
 return job
}
export function verify(s){validatePortableState(s);if(s.sandbox!==(mode==='sandbox'))throw Error('Mode')}
export async function inspectImport(file,slot){
 await queue
 const {payload:{state}}=await decodeCourt(file)
 verify(state)
 const old=slots.find(x=>x.slot===slot)
 const relation=old?branchRelation(state,await previous(slot,old.rev)):null
 return {state,relation}
}
export async function exportSave(s,launcher=false){
 const data=launcher?await courtEnvelope(JSON.parse(JSON.stringify(s))):s
 const a=document.createElement('a'),url=URL.createObjectURL(new Blob([JSON.stringify(data)],{type:'application/json'}))
 a.href=url;a.download='Court-'+edition+'-'+s.year+'-'+s.day+(launcher?'.lpsave.json':'.json');a.click();setTimeout(()=>URL.revokeObjectURL(url),2000)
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
 if(!r||r.rev!==rev)throw conflict()
 return r.state
}
export async function restore(id,slot){
 await queue
 const state=await readPoint(id)
 // This explicit selection allows replacing a stale slot. The previous copy is
 // preserved by save() and another concurrent write will still fail revision checks.
 const latest=await current(slot)
 if(latest){
  verify(latest.state)
  const old=slots.find(x=>x.slot===slot)
  if(old?.rev!==latest.rev)throw conflict()
 }else if(slots.some(x=>x.slot===slot))throw conflict()
 await save(state,slot,true)
 return state
}
