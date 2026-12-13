// Tests pending trade cash as a separate forecast row; amounts are signed outflows.
import fs from 'node:fs';
import assert from 'node:assert/strict';
import {createGame} from '../lib/game';
import {cashOutlook} from '../lib/cash-outlook';
import {proposeTrade,clubTalks,withdrawTalk} from '../lib/trade-talks';
import {reserved} from '../lib/fa-offers';
const db=JSON.parse(fs.readFileSync('public/data/baseball.json','utf8'));
let g=createGame(db,{manager:'QA',title:'QA',teamId:db.teams[0].id,mode:'manager',
 sandbox:false,job:'club',nation:'KOR',wealth:2,ownerStyle:'대기업 오너'} as any,909);
const club=()=>g.teams.find(t=>t.id===g.career.clubJob)!;
const other=g.teams.find(t=>t.id!==club().id && t.league===club().league)!;
const active=(team:string)=>g.players.filter(p=>p.team===team && p.level==='active' && p.injuryUntil<=g.day);
const give=active(club().id)[3], take=active(other.id)[0];
assert(give && take,'Need active players on both sides');
const start=club().budget, hold=reserved(g);
const shown=()=>cashOutlook(g)!.lines.filter(l=>String(l.kind)==='reserved')
 .reduce((v,l)=>v-l.months[0],0);
const old=shown();
g=proposeTrade(g,other.id,[give.id],[take.id],10000);
const talk=clubTalks(g).find(t=>t.target===take.id && t.status==='pending');
assert(talk,'Fixture needs a pending trade');
assert.equal(club().budget,start);
assert(reserved(g)>hold,'Fixture needs a cash reservation');
console.log({reservedDelta:reserved(g)-hold,forecastDelta:shown()-old});
assert.equal(shown()-old,reserved(g)-hold,'Missing or duplicated reserved cash in first month');
const proj=cashOutlook(g)!;
assert.equal(proj.available,start-reserved(g));
const agreed=structuredClone(g);
agreed.offerBook!.offers.find(o=>o.id===talk.id)!.status='agreed';
assert.equal(cashOutlook(agreed)!.lines.some(l=>l.kind==='reserved'),false);
assert.equal(cashOutlook(agreed)!.lines.find(l=>l.id==='agreed-once')!.months[0],-10000);
assert.deepEqual(cashOutlook(agreed)!.confirmedEnd,proj.confirmedEnd);
g=withdrawTalk(g,talk.id);
assert.equal(shown(),old);
assert.equal(reserved(g),hold);
assert.equal(club().budget,start);
console.log('PASS: reservation and withdrawal');

import {createMatch,finishMatch,commitResult} from '../lib/match';
import {matchAudit} from '../lib/box-audit';
const fixture=g.fixtures.find(f=>!f.done&&f.league===club().league&&![f.home,f.away].includes(club().id))!;
const match=finishMatch(g,createMatch(g,fixture,0));
const inspect=()=>JSON.stringify([fixture,g.seed,g.world?.records,g.players.map(p=>[p.stats,p.careerStats,p.pitchUsage,p.fatigue,p.splits]),match.box]);
const previous=inspect(); matchAudit.hook=()=>{throw Error('fault41');};
assert.throws(()=>commitResult(g,match,true),/fault41/);matchAudit.hook=undefined;
assert(inspect()===previous,'partial result after failed settlement');
commitResult(g,match,true);const settled=inspect();commitResult(g,match,true);assert.equal(inspect()===settled,true);
console.log('PASS: rollback on settlement failure, replay once');
