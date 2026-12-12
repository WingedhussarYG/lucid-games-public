// Checks for MK-01/02/04 (offers, reservations, staged answers, asking price), SC-01/02 (reports, hidden values),
// DV-01 (succession), CM-06 (plan vs today's exceptions) and the save schema round trip. Synthetic career, no account data.
import fs from 'node:fs';import path from 'node:path';
import {type Database,type Game} from '../lib/game';
import {startCareer} from '../lib/career';
import {validateGame} from '../lib/saves';
import {packGame,unpackGame} from '../lib/save-wire';
import {advanceCareerDays} from '../lib/career-calendar';
import {makeOffer,improveOffer,cancelOffer,signOffer,availableFunds,settleOffers,myOffers} from '../lib/transfer-offers';
import {defaultDeal,quoteDeal} from '../lib/transfers';
import {askingPrice} from '../lib/market-value';
import {setInfoMode,scoutPlayer,ratingText,priceText,sortValue,reportFor,marketKnowledge} from '../lib/scouting';
import {clubSuccession} from '../lib/succession';
import {keepPlanCoverToday,restorePlan} from '../lib/lineup-plan';
import {workItems} from '../lib/work-items';
import {agreeCounts} from '../lib/plural-agreement';
import {cashOutlook} from '../lib/cash-outlook';
let failed=0;const check=(name:string,ok:boolean,detail='')=>{console.log((ok?'ok   ':'FAIL ')+name+(detail?' — '+detail:''));if(!ok)failed++;};
const root=process.env.GAME_ROOT||process.cwd();
const db=JSON.parse(fs.readFileSync(path.join(root,'public','data','football.json'),'utf8')) as Database;
const league=db.leagues.find(l=>l.id==='eng.1')||db.leagues[0],club=league.teams.filter(t=>(db.rosters[t.id]?.length||0)>=18)[5];
let g=startCareer(db,club.id,'Tester','Market',{mode:'manager',job:'club',nation:'KORS',style:'corporate',wealth:3,sandbox:false} as any) as Game;
// move into an open window
for(let i=0;i<60&&!g.offers;i++){try{const t=g.players.find(p=>p.teamId!==g.teamId&&p.teamId!=='FREE'&&!p.teamId.startsWith('NT:')&&p.teamId!=='INT-POOL'&&p.rating>=60&&p.rating<=70&&g.players.filter(x=>x.teamId===p.teamId).length>20)!;g={...g,budget:Math.max(g.budget,4e8),balance:Math.max(g.balance,4e8)};const d={...defaultDeal(t),fee:askingPrice(g,t,g.teamId).ask};g=makeOffer(g,t.id,d);}catch(e){g=advanceCareerDays(g,3);}}
const o=myOffers(g)[0];check('offer submitted (pending, reserved)',!!o&&o.status==='pending'&&o.reserve.budget>0,o&&o.status);
{const line=cashOutlook(g).lines.find(l=>l.id==='reserved');check('cash outlook shows the reserved cash of open offers',!!line&&line.total===-o.reserve.cash,JSON.stringify({line:line?.total,cash:o.reserve.cash}));}
const target=g.players.find(p=>p.id===o.target)!,quote=quoteDeal(target,{...defaultDeal(target),fee:askingPrice(g,target,g.teamId).ask});
check('reservation = previewed guaranteed amount',o.reserve.budget===quote.guaranteed&&o.reserve.cash===quote.cash);
const f0=availableFunds(g);check('available budget = budget − reserved',f0.budget===g.budget-o.reserve.budget);
let dup=false;try{makeOffer(g,o.target,defaultDeal(target));}catch{dup=true;}check('duplicate offer refused',dup);
// answers arrive on later days
let h=g;for(let i=0;i<10;i++){h=settleOffers({...advanceCareerDays(h,1)});const x=myOffers(h).find(y=>y.id===o.id)!;if(x.status==='countered')h=improveOffer(h,x.id);if(['agreed','rejected','expired'].includes(x.status))break;}
const after=myOffers(h).find(y=>y.id===o.id)!;check('offer reaches agreed or a reasoned rejection',after.status==='agreed'||(after.status==='rejected'&&!!after.reason),after.status+' '+(after.reason||''));
if(after.status==='agreed'){const before={budget:h.budget,balance:h.balance},signed=signOffer(h,after.id),done=myOffers(signed).find(y=>y.id===after.id)!;
 check('signing: player moves, reservation released',signed.players.find(p=>p.id===after.target)!.teamId===signed.teamId&&done.status==='completed'&&availableFunds(signed).reserved.budget===0);
 check('signing charges the reserved amounts exactly',before.budget-signed.budget===after.reserve.budget&&before.balance-signed.balance===after.reserve.cash,`${before.budget-signed.budget} vs ${after.reserve.budget}`);}
const w=cancelOffer(g,o.id);check('withdraw releases reservation',availableFunds(w).reserved.budget===0&&myOffers(w)[0].status==='withdrawn');
check('work home lists the waiting offer',workItems(g).some(x=>x.kind==='offer'));
// MK-04
const someone=g.players.find(p=>p.teamId!==g.teamId&&p.teamId!=='FREE'&&p.value>1e6)!;
const withLong={...g,finance:{...g.finance!,contracts:[...(g.finance?.contracts||[]),{id:'c1',player:someone.id,club:someone.teamId,from:someone.teamId,start:g.day,end:'2031-06-30',wage:1,fee:0,sellOn:0,extension:false,appearances:0,goals:0,appearance:0,appearanceTarget:30,goal:0,goalTarget:20,appearancePaid:false,goalPaid:false}]}} as Game;
const withShort={...withLong,finance:{...withLong.finance!,contracts:withLong.finance!.contracts.map(c=>c.id==='c1'?{...c,end:new Date(Date.parse(g.day)+120*86400000).toISOString().slice(0,10)}:c)}} as Game;
check('asking price falls as the contract runs down',askingPrice(withLong,someone).ask>askingPrice(withShort,someone).ask);
// SC
let s=setInfoMode(g,'reports');const stranger=s.players.find(p=>p.teamId!==s.teamId&&p.teamId!=='FREE'&&!p.teamId.startsWith('NT:')&&!reportFor(s,p.id))!;
check('reports mode hides the true rating/value',ratingText(s,stranger)==='?'&&priceText(s,stranger)==='관찰 필요'&&sortValue(s,stranger,'rating')===-Infinity);
const s1=scoutPlayer(s,stranger.id,'video'),r1=JSON.stringify(reportFor(s1,stranger.id));
check('report stored and stable when read again',!!reportFor(s1,stranger.id)&&JSON.stringify(reportFor(s1,stranger.id))===r1&&s1.players.find(p=>p.id===stranger.id)!.rating===stranger.rating);
const k=marketKnowledge(s1,stranger);check('known value comes from the report range',k.source==='report'&&!!k.range&&ratingText(s1,stranger).includes('–'));
check('full mode shows truth',ratingText(setInfoMode(s1,'full'),stranger)===String(stranger.rating));
// DV-01
const plans=clubSuccession(g);check('succession covers the formation roles',plans.length>=4&&plans.every(p=>p.starters.length>0),plans.map(p=>p.role+':'+p.starters.length).join(' '));
// CM-06
const planned=[...g.tactics.lineup],hurtId=planned[3];
let c=keepPlanCoverToday({...g,players:g.players.map(p=>p.id===hurtId?{...p,injury:5}:p)});
check('only the injured starter is replaced, reason kept',c.tactics.lineup.filter((id,i)=>id!==planned[i]).length===1&&c.lineupPlan?.exceptions[0]?.reason==='injury'&&c.lineupPlan.xi[3]===hurtId);
c=restorePlan({...c,players:c.players.map(p=>p.id===hurtId?{...p,injury:0,fitness:90}:p)});
check('planned starter returns after recovery',c.tactics.lineup[3]===hurtId&&!c.lineupPlan);
// save round trip with the new fields
const saved:any=unpackGame(JSON.parse(JSON.stringify(packGame({...s1,offers:g.offers,lineupPlan:keepPlanCoverToday({...g,players:g.players.map(p=>p.id===hurtId?{...p,injury:5}:p)}).lineupPlan}))));
let valid=true;try{validateGame(saved);}catch(e){valid=false;console.log(String(e).slice(0,300));}
check('save with offers/reports/plan validates',valid&&!!saved.offers&&!!saved.scouting&&!!saved.lineupPlan);
// plural
check('plural agreement',agreeCounts('1 people · 3 injury · U21 players','en-GB')==='1 person · 3 injuries · U21 players'&&agreeCounts('1 joueurs','fr-FR')==='1 joueur');
console.log(failed?`${failed} FAILED`:'all passed');process.exitCode=failed?1:0;
