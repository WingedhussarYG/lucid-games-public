// node portable/local-careers.test.mjs  (needs esbuild: PORTABLE_ESBUILD=<path to esbuild> or an installed esbuild)
// Linked owner careers read from unified-save data: snapshots per game, created teams kept as made, file checks,
// refresh of device links, and the migration of links made by the earlier online bridge.
import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import {createHash} from 'node:crypto';
import {createRequire} from 'node:module';
import {fileURLToPath,pathToFileURL} from 'node:url';
const here=path.dirname(fileURLToPath(import.meta.url)),root=path.dirname(here),require=createRequire(import.meta.url);
const esbuild=process.env.PORTABLE_ESBUILD?require(process.env.PORTABLE_ESBUILD):require('esbuild');
const dir=fs.mkdtempSync(path.join(os.tmpdir(),'se-careers-')),out=path.join(dir,'bundle.mjs');
fs.writeFileSync(path.join(dir,'entry.ts'),`export * from ${JSON.stringify(path.join(root,'lib/local-careers.ts'))};export {ensureState,initialState,operate} from ${JSON.stringify(path.join(root,'lib/empire-game.ts'))};export {portfolioEntries} from ${JSON.stringify(path.join(root,'lib/portfolio.ts'))};export {linkedOwnership} from ${JSON.stringify(path.join(root,'lib/enterprise.ts'))};export {SANDBOX_CLUBS} from ${JSON.stringify(path.join(root,'lib/empire-sandbox.ts'))};`);
await esbuild.build({entryPoints:[path.join(dir,'entry.ts')],outfile:out,bundle:true,format:'esm',platform:'node',tsconfig:path.join(root,'tsconfig.json'),logLevel:'error'});
const L=await import(pathToFileURL(out).href);fs.rmSync(dir,{recursive:true,force:true});
const sum=p=>createHash('sha256').update(JSON.stringify(p)).digest('hex');
const envelope=payload=>({format:'lucid-public-slot',version:1,checksum:sum(payload),payload});
const club=(game,mode,slot,state,summary)=>envelope({game,mode,slot,title:'t',savedAt:'2026-12-01T00:00:00.000Z',exportedAt:'2026-12-02T00:00:00.000Z',state,...(summary?{summary}:{})});
const design={name:'Harbour Lights',short:'HLT',primary:'#112233',secondary:'#ffffff',accent:'#ffcc00',shape:'diamond',mark:'bar',kitPrimary:'#000000',logo:''};
const touchline=(slot,extra={})=>club('touchline-manager','player',slot,{format:'touchline-columns-1',game:{teamId:'fc-1',day:'2026-08-01',balance:12500000,teams:[{id:'fc-1',name:'Dataset Club',league:'L1',color:'#000'}],career:{mode:'owner',clubJob:'fc-1',sandbox:false,owner:{facilities:{training:3}}},...extra}},{teamName:'Dataset Club',leagueName:'First Division',day:'2026-08-01',mode:'owner',sandbox:false});
const unified=games=>({format:'lucid-public-save',version:1,edition:'public',games});

test('owner careers become snapshots; manager careers and empty clubs are skipped',()=>{
 const games={'touchline-manager':{saves:[touchline(1),club('touchline-manager','player',2,{teamId:'fc-1',teams:[{id:'fc-1',name:'x'}],career:{mode:'manager',clubJob:'fc-1'}},{})]},
  'dugout-manager':{saves:[club('dugout-manager','player',3,{teamId:'b-1',day:40,teams:[{id:'b-1',name:'Bay Herons',budget:9000000,facilities:{training:2,medical:1}}],career:{mode:'owner',clubJob:'b-1'}},{leagueName:'East League'}),club('dugout-manager','player',4,{teamId:'b-1',teams:[{id:'b-1',name:'x'}],career:{mode:'owner',clubJob:null}},{})]},
  'e-champion-manager':{saves:[club('e-champion-manager','player',1,{mode:'owner',slot:1,club:'esports:a',year:2026,day:10,cash:3000000,facilities:{training:1},sandbox:false},null)]}};
 const list=L.careerCandidates(games,false,(g,id)=>g==='e-champion-manager'&&id==='esports:a'?'Arc Five':g==='e-champion-manager:league'?'LXK':undefined);
 assert.deepEqual(list.map(c=>c.id),['touchline-manager:local-player:1','dugout-manager:local-player:3','e-champion-manager:local-player:1']);
 const [t,d,e]=list.map(c=>c.snapshot);
 assert.equal(t.name,'Dataset Club');assert.equal(t.league,'First Division');assert.equal(t.budget,12500000);assert.equal(t.currency,'EUR');assert.deepEqual(t.facilities,{training:3});assert.equal(t.mode,'owner');assert.equal(t.sourceOwner,'local-player');
 assert.equal(d.name,'Bay Herons');assert.equal(d.budget,9000000);assert.equal(d.currency,'USD');assert.equal(d.league,'East League');
 assert.equal(e.name,'Arc Five');assert.equal(e.league,'LXK');assert.equal(e.day,'2026-01-11');assert.equal(e.budget,3000000);
});
test('a team the player created keeps its own name and design even in a dataset club\'s place',()=>{
 const e=touchline(1);e.payload.state.game.teams[0]={id:'fc-1',name:'Harbour Lights',league:'L1',color:'#112233',foundation:{design,year:2026,slotName:'s',real:0,generated:0}};
 const [c]=L.careerCandidates({'touchline-manager':{saves:[e]}},false);
 assert.equal(c.snapshot.name,'Harbour Lights');assert.equal(c.snapshot.founded,true);
 assert.deepEqual(c.snapshot.design,{name:'Harbour Lights',short:'HLT',primary:'#112233',secondary:'#ffffff',accent:'#ffcc00',shape:'diamond',mark:'bar'});
 const logo='data:image/png;base64,iVBORw0KGgo=';e.payload.state.game.teams[0].foundation.design.logo=logo;
 assert.equal(L.careerCandidates({'touchline-manager':{saves:[e]}},false)[0].snapshot.design.logo,logo);
});
test('normal play lists normal careers only; the sandbox lists both',()=>{
 const sb=touchline(2);sb.payload.mode='sandbox';
 const games={'touchline-manager':{saves:[touchline(1),sb]}};
 assert.deepEqual(L.careerCandidates(games,false).map(c=>c.id),['touchline-manager:local-player:1']);
 assert.deepEqual(L.careerCandidates(games,true).map(c=>c.id),['touchline-manager:local-player:1','touchline-manager:local-sandbox:2']);
 assert.equal(L.careerCandidates(games,true)[1].snapshot.sandbox,true);
});
test('unified files: same checks as the home page import, and intact envelopes only',async()=>{
 assert.throws(()=>L.unifiedGames({format:'lucid-public-save',version:1,edition:'private',games:{}}));
 assert.throws(()=>L.unifiedGames({format:'other',version:1,edition:'public',games:{}}));
 assert.throws(()=>L.unifiedGames({format:'lucid-public-save',version:2,edition:'public',games:{}}));
 assert.throws(()=>L.unifiedGames({format:'lucid-public-save',version:1,edition:'public',games:[]}));
 const good=touchline(1),bad=touchline(2);bad.payload.state.game.balance=1;
 const games=await L.verifiedGames(L.unifiedGames(unified({'touchline-manager':{saves:[good,bad]},'azure-voyage':{saves:[good]}})));
 assert.deepEqual(Object.keys(games),['touchline-manager']);assert.equal(games['touchline-manager'].saves.length,1);
});
test('snapshots sent by the page are rebuilt field by field',()=>{
 const c=L.cleanCandidate({game:'touchline-manager',mode:'player',snapshot:{slot:1,teamId:'fc-1',name:'A',budget:'x',currency:'GBP',facilities:{a:1,b:'2'},founded:true,design:{...design,primary:'red'},extra:1}},false);
 assert.equal(c.id,'touchline-manager:local-player:1');assert.equal(c.snapshot.budget,0);assert.equal(c.snapshot.currency,'USD');assert.deepEqual(c.snapshot.facilities,{a:1});assert.equal(c.snapshot.design.primary,'#2463eb');assert.equal('extra' in c.snapshot,false);
 assert.equal(L.cleanCandidate({game:'touchline-manager',mode:'sandbox',snapshot:{slot:1,teamId:'x',name:'A'}},false),null);
 assert.equal(L.cleanCandidate({game:'azure-voyage',mode:'player',snapshot:{slot:1,teamId:'x',name:'A'}},false),null);
});
test('device links follow the saves; a gone or changed slot is flagged, never unlinked',()=>{
 const s=L.initialState(false),now='2026-12-05T00:00:00.000Z';
 const [c1]=L.careerCandidates({'touchline-manager':{saves:[touchline(1)]}},false);
 assert.equal(L.addLinks(s,[c1],'device',now),1);assert.equal(s.links[0].origin,'device');
 assert.equal(L.syncLinks(s,[c1],now),false);
 const newer=touchline(1,{balance:20000000});newer.payload.savedAt='2026-12-03T00:00:00.000Z';newer.checksum=sum(newer.payload);
 const [c2]=L.careerCandidates({'touchline-manager':{saves:[newer]}},false);
 assert.equal(L.syncLinks(s,[c2],'later'),true);assert.equal(s.links[0].snapshot.budget,20000000);assert.equal(s.links[0].syncedAt,'later');
 const other=structuredClone(c2);other.snapshot.teamId='fc-9';
 assert.equal(L.syncLinks(s,[other],now),true);assert.equal(s.links[0].status,'changed');assert.equal(s.links[0].snapshot.teamId,'fc-1');
 assert.equal(L.syncLinks(s,[],now),true);assert.equal(s.links[0].status,'missing');assert.equal(s.links.length,1);
 assert.equal(L.syncLinks(s,[c2],now),true);assert.equal(s.links[0].status,undefined);
 // file links are not touched by the device
 const f=structuredClone(c1);f.id='dugout-manager:local-player:1';f.game='dugout-manager';L.addLinks(s,[f],'file',now);
 assert.equal(L.syncLinks(s,[],now),true);assert.equal(s.links.find(l=>l.origin==='file').status,undefined);
 for(let i=2;i<=19;i++){const x=structuredClone(c1);x.id='x'+i;L.addLinks(s,[x],'device',now);}
 assert.throws(()=>L.addLinks(s,[{...c1,id:'x99'}],'device',now),/20/);
});
test('links of the earlier online bridge are kept as "online"; their waiting requests are refunded once',()=>{
 const s=L.initialState(false);s.cash=1000;s.links=[{id:'touchline-manager:u1:1',game:'touchline-manager',snapshot:{slot:1,name:'Old',teamId:'fc-1'},syncedAt:'x'}];
 s.pending=[{kind:'invest',id:'op',game:'touchline-manager',linkId:'touchline-manager:u1:1',amount:1000000,cost:1100000}];
 const a=L.ensureState(structuredClone(s));assert.equal(a.links[0].origin,'online');assert.equal(a.pending.length,0);assert.equal(a.cash,1101000);
 const b=L.ensureState(structuredClone(a));assert.equal(b.cash,1101000);
 const c=L.operate(s,{type:'unlink',id:'touchline-manager:u1:1'});assert.equal(c.links.length,0);assert.equal(c.cash,1101000);
});

// Created teams (team.foundation) are their own clubs, as in the private edition: the snapshot is marked founded, keeps
// the team's own name and crest, and the portfolio keys it by game, team, owner and slot so it never merges with, falls
// back to or is renamed as a Sports Empire dataset club, even one in whose slot it was founded or whose name it shares.
const founded=(game,slot,teamId,name,crest,extra={})=>{
 const team={id:teamId,name,league:'L1',budget:7000000,facilities:{training:4},foundation:{design:crest,year:2026,slotName:'old',real:2,generated:2},...extra};
 const career={mode:'owner',sandbox:false,...(game==='pit-manager'?{}:game==='gridiron-manager'?{job:{team:teamId}}:{clubJob:teamId}),...(game==='touchline-manager'?{owner:{facilities:{training:4}}}:{})};
 const state={teamId,day:game==='touchline-manager'?'2026-08-01':55,balance:4400000,teams:[team],career};
 return club(game,'player',slot,game==='touchline-manager'?{format:'touchline-columns-1',game:state}:state,{teamName:name,leagueName:'Created League',day:'2026-08-01',mode:'owner',sandbox:false});
};
test('a created team not in Sports Empire\'s data becomes its own portfolio club in all four founding games',()=>{
 const crest={...design,name:'Harbour Lights',short:'HLT',logo:''};
 for(const game of ['touchline-manager','dugout-manager','gridiron-manager','pit-manager']){
  const teamId='founded-1a2b3c4d';assert.equal(L.SANDBOX_CLUBS.some(c=>c.source===game&&c.sourceId===teamId),false);
  const [c]=L.careerCandidates({[game]:{saves:[founded(game,2,teamId,'Harbour Lights',crest)]}},false);
  assert.equal(c.snapshot.founded,true,game);assert.equal(c.snapshot.name,'Harbour Lights');assert.equal(c.snapshot.teamId,teamId);assert.equal(c.snapshot.league,'Created League');
  assert.deepEqual(c.snapshot.design,{name:'Harbour Lights',short:'HLT',primary:'#112233',secondary:'#ffffff',accent:'#ffcc00',shape:'diamond',mark:'bar'});
  const s=L.initialState(false);L.addLinks(s,[c],'device','now');
  const rows=L.portfolioEntries(L.ensureState(s));assert.equal(rows.length,1);
  assert.equal(rows[0].id,game+':'+teamId+':local-player:2');assert.equal(rows[0].name,'Harbour Lights');assert.equal(rows[0].native,undefined);assert.deepEqual(rows[0].link.snapshot.design,c.snapshot.design);
  // the same data through a unified file: the page sends the snapshot, the route rebuilds it field by field
  assert.deepEqual(L.cleanCandidate({game,mode:'player',snapshot:c.snapshot},false).snapshot,c.snapshot);
 }
});
test('a created team with a dataset club\'s name, in that club\'s slot, is still the created team',()=>{
 const ref=L.SANDBOX_CLUBS.find(c=>c.source==='touchline-manager'&&c.sourceId==='359');assert.ok(ref);
 const crest={...design,name:ref.name,short:'OWN',primary:'#7a1f5c'};
 const [c]=L.careerCandidates({'touchline-manager':{saves:[founded('touchline-manager',1,'359',ref.name,crest)]}},false);
 assert.equal(c.snapshot.founded,true);assert.equal(c.snapshot.name,ref.name);assert.equal(c.snapshot.design.primary,'#7a1f5c');assert.equal(c.snapshot.design.short,'OWN');
 // the dataset club is also run directly by the group: two separate clubs, the native one untouched
 const s=L.initialState(false);s.clubs.push(structuredClone(ref));L.addLinks(s,[c],'device','now');
 const t=L.ensureState(s),rows=L.portfolioEntries(t);
 const nativeRow=rows.find(r=>r.id==='touchline-manager:359'),createdRow=rows.find(r=>r.id==='touchline-manager:359:local-player:1');
 assert.equal(rows.length,2);assert.ok(nativeRow.native);assert.equal(nativeRow.link,undefined);assert.equal(createdRow.native,undefined);assert.equal(createdRow.link.snapshot.design.primary,'#7a1f5c');
 assert.equal(L.linkedOwnership(t,t.clubs[0]),null);
 // control: the dataset club run as an owner career (not created) is the same club as the native one
 const plain=touchline(3);plain.payload.state.game.teamId='359';plain.payload.state.game.career.clubJob='359';plain.payload.state.game.teams=[{id:'359',name:ref.name,league:'L1'}];plain.checksum=sum(plain.payload);
 const [p]=L.careerCandidates({'touchline-manager':{saves:[plain]}},false);assert.equal(p.snapshot.founded,false);assert.equal(p.snapshot.design,undefined);
 L.addLinks(t,[p],'device','now');assert.equal(L.portfolioEntries(t).find(r=>r.id==='touchline-manager:359').link.id,p.id);assert.equal(L.linkedOwnership(t,t.clubs[0]).kind,'full');
});
test('pit-manager: a created team in a dropped club\'s founded-<hash> slot keeps its wordmark crest',()=>{
 const crest={name:'Velvet Comet',short:'VLC',primary:'#101820',secondary:'#f2aa4c',accent:'#ffffff',shape:'text',mark:'none',logoText:'VELVET',wordmarkFont:'mono',carPrimary:'#101820',carSecondary:'#f2aa4c',logo:''};
 const e=founded('pit-manager',4,'founded-9f8e7d6c','Velvet Comet',crest,{country:'GBR',car:{name:'VLC-26'}});
 const [c]=L.careerCandidates({'pit-manager':{saves:[e]}},false);
 assert.equal(c.id,'pit-manager:local-player:4');assert.equal(c.snapshot.teamId,'founded-9f8e7d6c');assert.equal(c.snapshot.founded,true);assert.equal(c.snapshot.name,'Velvet Comet');assert.equal(c.snapshot.currency,'USD');assert.equal(c.snapshot.budget,7000000);
 assert.deepEqual(c.snapshot.design,{name:'Velvet Comet',short:'VLC',primary:'#101820',secondary:'#f2aa4c',accent:'#ffffff',shape:'text',mark:'none',logoText:'VELVET',font:'mono'});
 assert.deepEqual(L.cleanCandidate({game:'pit-manager',mode:'player',snapshot:c.snapshot},false).snapshot.design,c.snapshot.design);
 assert.equal(L.portfolioEntries((()=>{const s=L.initialState(false);L.addLinks(s,[c],'file','now');return s;})())[0].id,'pit-manager:founded-9f8e7d6c:local-player:4');
 // a founded-<hash> team whose design was lost is still its own club (name from the save), with no borrowed crest
 const bare=founded('pit-manager',5,'founded-0d0d0d0d','Velvet Comet',crest);delete bare.payload.state.teams[0].foundation;bare.checksum=sum(bare.payload);
 const [b]=L.careerCandidates({'pit-manager':{saves:[bare]}},false);assert.equal(b.snapshot.founded,true);assert.equal(b.snapshot.design,undefined);assert.equal(b.snapshot.name,'Velvet Comet');
 // a design sent with a club that is not a created team is dropped
 assert.equal(L.cleanCandidate({game:'pit-manager',mode:'player',snapshot:{...c.snapshot,founded:false}},false).snapshot.design,undefined);
});
test('owner checks per game, as the private edition: clubJob (touchline, dugout), job (gridiron), none (pit)',()=>{
 const crest={...design,logo:''};
 for(const game of ['touchline-manager','dugout-manager','gridiron-manager','pit-manager']){
  const e=founded(game,1,'t-1','Own Club',crest);assert.equal(L.careerCandidates({[game]:{saves:[e]}},false).length,1,game+' owner listed');
  const unemployed=structuredClone(e),c=(game==='touchline-manager'?unemployed.payload.state.game:unemployed.payload.state).career;delete c.clubJob;delete c.job;unemployed.checksum=sum(unemployed.payload);
  assert.equal(L.careerCandidates({[game]:{saves:[unemployed]}},false).length,game==='pit-manager'?1:0,game+' without a club job');
  const manager=structuredClone(e),m=(game==='touchline-manager'?manager.payload.state.game:manager.payload.state).career;m.mode='manager';manager.checksum=sum(manager.payload);
  assert.equal(L.careerCandidates({[game]:{saves:[manager]}},false).length,0,game+' manager career');
 }
});
