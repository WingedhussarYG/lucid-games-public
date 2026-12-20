import assert from 'node:assert/strict'
import {mkdtempSync, rmSync, readFileSync, readdirSync} from 'node:fs'
import {tmpdir} from 'node:os'
import {join} from 'node:path'
import {AsyncLocalStorage} from 'node:async_hooks'
import {openStorage} from './portable/storage.mjs'
import {inspectSave,importSave} from './portable/save-import.mjs'
import {slotSummary,validatePortableState,dispatch,decodeCourt,courtEnvelope,fingerprint,branchRelation} from './portable/routes.mjs'
import {tr,langs} from './i18n.mjs'
import * as W from './world.mjs'
import {step} from './match.mjs'
const config=JSON.parse(readFileSync('portable/config.json')), {edition}=config
const root=mkdtempSync(join(tmpdir(),'court-test-'))
const stores={}, database=mode=>stores[mode]??=openStorage(join(root,mode),'portable/migrations')
const context=globalThis.__portableContext=new AsyncLocalStorage()
const feed={format:'lucid-support-coupons',version:1,edition,issuer:{runId:'host',week:10},coupons:[]}
globalThis.fetch=async(url,init)=>{
 const mode=init.headers['x-portable-mode']
 const {d1:DB,bucket:BUCKET}=database(mode)
 return context.run({mode,env:{DB,BUCKET,PARENT_SUPPORT:()=>feed}},()=>dispatch(new Request('http://localhost'+url,init)))
}
const open=async(n,mode='player')=>{
 globalThis.window={__PORTABLE__:{mode}}
 const app=await import('./store.mjs?screen='+n)
 await app.refresh()
 return app
}
const parse=x=>inspectSave(Buffer.from(JSON.stringify(x)),config,validatePortableState)
const serialize=state=>JSON.parse(JSON.stringify(state))
try{
 const a=await open(1)
 const s=W.create('KR',0,'owner',false,112)
 await a.save(s,1)
 const initial=await a.checkpoint(s)
 const prior=serialize(s)
 const b=await open(2)
 const remote=await b.load(1)
 assert.equal(branchRelation(remote,s),'same')
 W.advance(s)
 await a.save(s,1)
 assert.equal(branchRelation(s,remote),'newer')
 assert.equal(branchRelation(remote,s),'older')
 W.advance(remote);W.advance(remote)
 await assert.rejects(b.save(remote,1),e=>e.notice==='conflictSaved')
 const conflict=b.points.find(x=>x.kind==='conflict')
 const fork=await b.readPoint(conflict.id)
 assert.equal(fork.day,2)
 assert.equal(branchRelation(fork,s),'fork')
 assert.equal((await b.load(1)).day,1)
 const chosen=await b.restore(conflict.id,1)
 assert.equal(chosen.day,2)
 assert.equal((await b.readPoint(b.points.find(r=>r.kind==='safety').id)).day,1)
 assert(chosen.revision>s.revision)
 assert.equal(branchRelation(chosen,s),'newer')
 const coupon={id:'sc-'+(edition==='public'?'pub':'prv')+'-owner-4',edition,mode:'player',game:'court-manager',slot:1,clubId:chosen.teamId,purpose:'capital',currency:'USD',amount:800000,issuedWeek:8,expiresWeek:17,status:'pending'}
 feed.coupons=[coupon]
 const sent=await b.request('/api/court-support')
 const rev=chosen.revision
 assert(W.paySupport(chosen,W.currentSupport(chosen,sent,coupon,'host'),10,true))
 assert.equal(chosen.parentSupport.receipts.at(-1).sourceRevision,rev)
 W.ledger(chosen,12,'gate')
 chosen.phase='off'
 assert(W.dividend(chosen))
 assert.equal(chosen.parentSupport.dividends.at(-1).sourceRevision,rev)
 await b.save(chosen,1,true)
 const rewound=await b.restore(initial.id,1)
 assert.equal(rewound.day,0)
 assert(!W.paySupport(rewound,coupon,10,true))
 assert.equal(rewound.parentSupport.dividends.length,1)
 assert(!W.paySupport(W.create('U',0,'coach'),coupon,10,true))
 const before=await parse(prior)
 // An older standalone save may have no lineage. The active slot still keeps its paid IDs.
 delete before.state.lineage
 await importSave(before,database('player'))
 const c=await open(3)
 const imported=await c.load(1)
 assert(!W.paySupport(imported,coupon,10,true))
 assert.equal(imported.parentSupport.dividends.length,1)
 assert(imported.revision>rewound.revision)
 assert.equal(readdirSync(join(root,'player','backups')).length,1)
 const modified=await courtEnvelope(serialize(imported))
 modified.payload.state.day++
 await assert.rejects(parse(modified))
 const en=await courtEnvelope(serialize(imported))
 assert.equal((await parse(en)).state.careerId,imported.careerId)
 const other={...en,format:'wrong-edition-slot'}
 await assert.rejects(decodeCourt(other))
 const wrongSlot=structuredClone(en)
 wrongSlot.payload.slot=3
 wrongSlot.checksum=await fingerprint(wrongSlot.payload)
 await assert.rejects(decodeCourt(wrongSlot))
 const sb=await open(4,'sandbox')
 assert.equal(sb.points.length,0)
 await assert.rejects(sb.inspectImport(en,1))
 assert.throws(()=>sb.save(imported,1))
 const game=W.create('US',0,'gm',true,102)
 await sb.save(game,1)
 assert.notEqual(game.careerId,imported.careerId)
 assert.equal((await c.load(1)).careerId,imported.careerId)
 // A save in the middle of a game can be resumed both from a file and after a cold reopen.
 const m=W.begin(game)
 for(let i=0;i<18;i++)step(m)
 await sb.save(game,1)
 const wire=await courtEnvelope(serialize(game))
 const roundtrip=await sb.inspectImport(wire,1)
 assert.equal(roundtrip.relation,'same')
 const expected=serialize(step(m))
 database('sandbox').close();delete stores.sandbox
 const restart=await open(5,'sandbox')
 const live=W.upgrade(await restart.load(1))
 assert.deepEqual(serialize(step(live.live)),expected)
 assert.deepEqual(serialize(step(W.upgrade(roundtrip.state).live)),expected)
 assert.equal(slotSummary(live).slot,1)
 const invalid=structuredClone(wire.payload.state);invalid.edition=edition==='public'?'private':'public'
 assert.throws(()=>validatePortableState(invalid))
 for(const code of ['launcherFile','conflictSaved','conflictReload','conflictCopy','divergent','olderFile','otherCareer','legacyFile']){
  assert.equal(langs.length,7)
  for(const lang of langs)assert.notEqual(tr(code,lang),code)
 }
 console.log(edition,'two-client conflict recovery, lineage, file transfer, owner IDs, isolated modes, restart and live-game replay passed')
}finally{
 for(const db of Object.values(stores))db.close()
 rmSync(root,{recursive:true,force:true})
}

// The immutable pregame box must not share counters with season totals.
{
 const league = await import('./world.mjs'), match = await import('./match.mjs')
 const clean = obj => JSON.parse(JSON.stringify(obj))
 for(const id of ['US','U','KR']){
  const init = league.create(id,1,'gm',false,37)
  const expected = clean(league.advance(clean(init)))
  for(const pace of [1,7,20]){
   let state = clean(init),live = league.begin(state)
   for(let i=0;i<7;i++){
    for(let j=0;j<pace;j++)match.step(live)
    match.report(live,0);league.worldTable(state,'KR')
    if(i===2){state=league.upgrade(clean(state));live=state.live}
   }
   assert.deepEqual(clean(league.advance(state)),expected)
  }
 }
}
