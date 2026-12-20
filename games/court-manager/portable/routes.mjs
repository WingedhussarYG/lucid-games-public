const edition='public'
export function validatePortableState(s){
 if(!s||s.gameId!=='court-manager'||s.schemaVersion!==1||s.edition!==edition||typeof s.careerId!=='string'||!Number.isSafeInteger(s.revision)||!Array.isArray(s.teams)||!s.teams.find(t=>t.id===s.teamId)||!Array.isArray(s.queue)||!Array.isArray(s.roster)||!Array.isArray(s.pool)||!Array.isArray(s.mail)||!s.career||!s.plan||typeof s.sandbox!=='boolean'||s.sandbox!==s.career.sandbox||!Number.isInteger(s.year)||!Number.isInteger(s.day)||!Number.isSafeInteger(s.seed))throw Error('Invalid save')
 if(!Array.isArray(s.reserve)||!Array.isArray(s.ledger)||!Array.isArray(s.staff)||!Array.isArray(s.cups)||!s.teams.some(t=>t.id===s.teamId&&Number.isFinite(t.budget)&&t.facilities))throw Error('Invalid club')
 if(s.lineage!=null){
  const {head,parents}=s.lineage,valid=x=>typeof x==='string'&&/^[a-z0-9-]{8,80}$/i.test(x)
  if(!valid(head)||!Array.isArray(parents)||parents.length>48||new Set(parents).size!==parents.length||parents.includes(head)||!parents.every(valid))throw Error('Invalid lineage')
 }
 const persons=[...s.roster,...s.reserve,...s.pool]
 if(new Set(persons.map(p=>p.id)).size!==persons.length||persons.some(p=>!Number.isSafeInteger(p.id)||!Number.isFinite(p.salary)||p.salary<0))throw Error('Invalid contract')
 if(s.parentSupport){
  const {funds,sponsors,books,receipts}=s.parentSupport
  const amount=n=>Number.isSafeInteger(n)&&n>=0
  if(funds!==undefined&&(!funds||typeof funds!=='object'||Array.isArray(funds)||Object.entries(funds).some(([k,n])=>!['gym','clinic','arena'].includes(k)||!amount(n))))throw Error('Invalid facility fund')
  if(books&&(!Number.isSafeInteger(books.net)||!amount(books.costs)||!Number.isInteger(books.year)||books.year>s.year))throw Error('Invalid season result')
  if(sponsors!==undefined){
   if(!Array.isArray(sponsors)||new Set(sponsors.map(d=>d.id)).size!==sponsors.length)throw Error('Invalid sponsorship')
   for(const d of sponsors){
    if(![2,3,4,5].includes(d.years)||!amount(d.total)||!Number.isInteger(d.lastYear)||d.lastYear>s.year||!amount(d.paidYears)||!d.paidYears||d.paidYears>d.years||
       d.paid!==(d.paidYears===d.years?d.total:Math.floor(d.total/d.years)*d.paidYears)||!receipts.some(r=>r.id===d.id&&r.status==='claimed'&&r.purpose==='sponsor'&&r.amount===d.total))throw Error('Invalid installment')
   }
  }
  for(const rows of [s.parentSupport.receipts,s.parentSupport.dividends])if(!Array.isArray(rows)||new Set(rows.map(o=>o.id)).size!==rows.length||rows.some(o=>typeof o.id!=='string'||!Number.isSafeInteger(o.amount)||o.amount<=0))throw Error('Invalid settlement')
 }
 if(s.live&&(!s.live.players||!s.live.events||!s.live.five.every(f=>f.length===5&&new Set(f).size===5)))throw Error('Invalid game')
 let str=JSON.stringify(s)
 if(str.length>8000000||/[<>]|"(__proto__|prototype|constructor)"\s*:/.test(str))throw Error('Invalid data')
 return true
}
export async function dispatch(req){
 const {env:{DB,BUCKET,PARENT_SUPPORT},mode}=globalThis.__portableContext.getStore()
 const user='portable-'+mode,u=new URL(req.url),slot=Number(u.searchParams.get('slot'))
 const json=(o,code=200)=>new Response(JSON.stringify(o),{status:code,headers:{'Content-Type':'application/json'}})
 if(u.pathname==='/api/court-history')return historyRoute(req,mode,DB,BUCKET,json)
 if(u.pathname==='/api/court-support')return json(await PARENT_SUPPORT?.()||null)
 if(u.pathname!=='/api/court')return json({},404)
 if(!slot&&req.method==='GET')return json((await DB.prepare('SELECT * FROM career_saves WHERE owner_id=? ORDER BY slot').bind(user).all()).results.map(row=>({...JSON.parse(row.summary),slot:row.slot,rev:row.revision})))
 if(!Number.isInteger(slot)||slot<1||slot>5)return json({},400)
 let old=await DB.prepare('SELECT * FROM career_saves WHERE owner_id=? AND slot=?').bind(user,slot).first()
 if(req.method==='GET'){
 if(!old)return json(null)
 let object=await BUCKET.get(old.object_key);if(!object)return json({},500)
 return json({state:JSON.parse(new TextDecoder().decode(await object.arrayBuffer())),rev:old.revision})
 }
 if(req.method!=='POST'||!req.headers.get('content-type')?.includes('application/json'))return json({},400)
 let {state:s,summary,rev}=await req.json()
 try{validatePortableState(s)}catch{return json({},400)}
 if(s.slot!==slot)return json({},400)
 summary=slotSummary(s)
 if(s.sandbox!==(mode==='sandbox')||(old?.revision||'')!==(rev||''))return json({},409)
 let id=crypto.randomUUID(),key='careers/'+id+'.json',now=new Date().toISOString()
 await BUCKET.put(key,JSON.stringify(s))
 let r
 try{r=await DB.prepare('INSERT INTO career_saves(owner_id,slot,revision,object_key,summary,created_at,updated_at) VALUES(?,?,?,?,?,?,?) ON CONFLICT(owner_id,slot) DO UPDATE SET revision=excluded.revision,object_key=excluded.object_key,summary=excluded.summary,updated_at=excluded.updated_at WHERE career_saves.revision=?').bind(user,slot,id,key,JSON.stringify(summary),now,now,rev||'').run()}catch(err){await BUCKET.delete(key);throw err}
 if(r.meta?.changes===0){await BUCKET.delete(key);return json({},409)}
 // Only the object superseded by this successful revision belongs to this write.
 if(old?.object_key&&old.object_key!==key){
  try{await BUCKET.delete(old.object_key)}catch{}
 }
 return json({rev:id})
}

// Isolated from launcher slots. The same route runs against local SQLite and the web bridge.
export async function fingerprint(s){
 const hash=await crypto.subtle.digest('SHA-256',new TextEncoder().encode(JSON.stringify(s)))
 return Array.from(new Uint8Array(hash),b=>b.toString(16).padStart(2,'0')).join('')
}
async function historyRoute(req,mode,DB,BUCKET,json){
 const scope=edition+'-'+mode
 await DB.prepare('CREATE TABLE IF NOT EXISTS court_history (scope TEXT, id TEXT, meta TEXT, PRIMARY KEY(scope,id))').run()
 const u=new URL(req.url),id=u.searchParams.get('id')
 if(req.method==='GET'&&!id){
  const rows=await DB.prepare('SELECT meta FROM court_history WHERE scope=?').bind(scope).all()
  return json(rows.results.map(r=>JSON.parse(r.meta)))
 }
 if(id){
  const row=await DB.prepare('SELECT meta FROM court_history WHERE scope=? AND id=?').bind(scope,id).first()
  if(!row)return json({},404)
  const key='court-history/'+scope+'/'+id+'.json'
  if(req.method==='POST'&&(await req.json()).remove===true){
   await DB.prepare('DELETE FROM court_history WHERE scope=? AND id=?').bind(scope,id).run()
   await BUCKET.delete(key);return json({ok:true})
  }
  if(req.method!=='GET')return json({},400)
  const file=await BUCKET.get(key)
  if(!file)return json({},404)
  return json(JSON.parse(new TextDecoder().decode(await file.arrayBuffer())))
 }
 if(req.method!=='POST')return json({},400)
 const {state,meta}=await req.json()
 try{validatePortableState(state)}catch{return json({},400)}
 if(!meta||!isSlot(state.slot)||state.careerId!==meta.careerId||state.year!==meta.year||state.day!==meta.day||state.phase!==meta.phase||state.sandbox!==(mode==='sandbox')||state.slot!==meta.slot||meta.digest!==await fingerprint(state))return json({},409)
 meta.id=crypto.randomUUID()
 const key='court-history/'+scope+'/'+meta.id+'.json'
 await BUCKET.put(key,JSON.stringify(state))
 try{await DB.prepare('INSERT INTO court_history(scope,id,meta) VALUES(?,?,?)').bind(scope,meta.id,JSON.stringify(meta)).run()}
 catch(err){await BUCKET.delete(key);throw err}
 return json(meta)
}

// Both editions retain their historical wire format. Only the active edition can open a slot.
const wireFormat='lucid-public-slot'
const isSlot=n=>Number.isInteger(n)&&n>=1&&n<=5
export function slotSummary(s){
 const teamName=s.role==='national'?s.nat:s.teams.find(t=>t.id===s.teamId).name
 return {slot:s.slot,sandbox:s.sandbox,teamName,title:teamName,leagueName:s.l,day:s.year+' / '+s.day,careerId:s.careerId,revision:s.revision,head:s.lineage?.head}
}
export async function courtEnvelope(s){
 validatePortableState(s)
 if(!isSlot(s.slot))throw Error('Slot')
 const summary=slotSummary(s),now=new Date().toISOString()
 const payload={game:s.gameId,exportedAt:now,mode:s.sandbox?'sandbox':'player',slot:s.slot,title:summary.title,savedAt:now,summary,state:s}
 return {format:wireFormat,version:1,checksum:await fingerprint(payload),payload}
}
export async function decodeCourt(file){
 // Early standalone saves consist of the state only.
 if(file?.gameId==='court-manager'&&!file.format)return courtEnvelope(file)
 const p=file?.payload
 if(file?.format!==wireFormat||file.version!==1||p?.game!=='court-manager'||!isSlot(p.slot)||
    p.state?.slot!==p.slot||p.summary?.sandbox!==p.state?.sandbox||p.mode!==(p.state?.sandbox?'sandbox':'player')||
    (p.summary.careerId!=null&&p.summary.careerId!==p.state.careerId)||
    (p.summary.slot!=null&&p.summary.slot!==p.slot)||!Number.isFinite(Date.parse(p.savedAt))||
    !Number.isFinite(Date.parse(p.exportedAt))||file.checksum!==await fingerprint(p))throw Error('Invalid transfer')
 validatePortableState(p.state)
 return file
}
export function branchRelation(incoming,prior){
 if(incoming.careerId!==prior.careerId)return 'other'
 const a=incoming.lineage,b=prior.lineage
 if(!a||!b)return 'legacy'
 if(a.head===b.head)return 'same'
 if(a.parents.includes(b.head))return 'newer'
 if(b.parents.includes(a.head))return 'older'
 return 'fork'
}
export function nextRevision(state,prior){
 const same=state.careerId===prior?.careerId
 const sources=[state.lineage,same&&prior.lineage].filter(Boolean)
 state.lineage={head:crypto.randomUUID(),parents:[...new Set([...sources.map(r=>r.head),...sources.flatMap(r=>r.parents)])].slice(0,48)}
 state.revision=Math.max(state.revision,same?prior.revision:0)+1
 if(!same||!prior.parentSupport)return
 // A chosen save replaces the full career. Keep only irrevocable settlement records
 // across branches. Never merge players, contracts, cash or duplicated annual payouts.
 const ps=state.parentSupport??={receipts:[],dividends:[]}
 for(const key of ['receipts','dividends']){
  const list=ps[key]??=[]
  for(const record of prior.parentSupport[key]||[]){
   const found=list.find(x=>x.id===record.id)
   if(found&&(found.status!==record.status||found.amount!==record.amount))throw Error('Conflicting settlement')
   if(!found)list.push(record)
  }
 }
}
