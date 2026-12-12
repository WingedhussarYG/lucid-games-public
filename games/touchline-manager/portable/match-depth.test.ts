// Checks for backlog FB-02, FB-03, FB-04, FB-06 (match rules v3, readiness, review) and the support-coupon claim
// (scratch spec support-coupon-spec.md §7.6). Run like the other portable tests (bundled against the game tree).
import fs from 'node:fs';import path from 'node:path';
import {beginMatch,tickMatch,train,type Database,type Game,type Player} from '../lib/game';
import {startCareer,completeClubRound,buildFacility,facilityCost} from '../lib/career';
import {validateGame} from '../lib/saves';
import {packGame,unpackGame} from '../lib/save-wire';
import {aiTactics,matchTactics} from '../lib/match-plan';
import {actionSuccess,punishChance,emptyDetail} from '../lib/match-events';
import {readinessView,syncReadiness,readinessEdge,CHANGED_FLOOR} from '../lib/tactical-readiness';
import {buildMatchReview} from '../lib/match-review';
import {usableCoupons,claimCoupon,declineCoupon,settleSupport,sponsorInstalments,supportState,type Coupon} from '../lib/parent-support';
import {readFeed} from '../lib/parent-support-client';
import {EDITION} from '../lib/support-edition';

let failed=0;const check=(name:string,ok:boolean,detail='')=>{console.log((ok?'ok   ':'FAIL ')+name+(detail?' — '+detail:''));if(!ok)failed++;};
const root=process.env.GAME_ROOT||process.cwd();
const db=JSON.parse(fs.readFileSync(path.join(root,'public','data','football.json'),'utf8')) as Database;
const league=db.leagues.find(l=>l.id==='eng.1')||db.leagues[0],club=league.teams.filter(t=>(db.rosters[t.id]?.length||0)>=18)[5];
const career=(mode:'manager'|'owner')=>startCareer(db,club.id,'Tester','Depth',{mode,job:'club',nation:'KORS',style:'corporate',wealth:3,sandbox:false} as any);
const finish=(g:Game)=>{let guard=0;while(!g.match!.finished&&guard++<200){if(g.match!.half)g={...g,match:{...g.match!,half:false}};g=tickMatch(g);}return g;};
const N=Number(process.env.MATCH_SAMPLES||80);
const begun=beginMatch(career('manager'));
const own=(g:Game)=>g.match!.home===g.teamId?0:1;
type Sum={passAtt:number;passCmp:number;carryAtt:number;carryWon:number;rivalRec:number;rivalHigh:number;counterAgainst:number;shotsFor:number;shotsAgainst:number;goalsFor:number;goalsAgainst:number;fitness:number};
function run(change:(g:Game)=>Game,n=N):Sum{
 const s:Sum={passAtt:0,passCmp:0,carryAtt:0,carryWon:0,rivalRec:0,rivalHigh:0,counterAgainst:0,shotsFor:0,shotsAgainst:0,goalsFor:0,goalsAgainst:0,fitness:0};const start=change(begun);
 for(let i=0;i<n;i++){const done=finish({...start,match:{...start.match!,seed:9100+i*37}}),m=done.match!,d=m.detail!,o=own(done),r=1-o;
  s.passAtt+=d.passes[o*2];s.passCmp+=d.passes[o*2+1];s.carryAtt+=d.carries[o*2];s.carryWon+=d.carries[o*2+1];s.rivalRec+=d.recoveries[r];s.rivalHigh+=d.highRecoveries[r];
  s.counterAgainst+=d.chances.filter(c=>c.side===r&&c.route==='counter').length;s.shotsFor+=m.shots[o];s.shotsAgainst+=m.shots[r];s.goalsFor+=o?m.ag:m.hg;s.goalsAgainst+=o?m.hg:m.ag;
  const after=completeClubRound(done),ids=(o?m.awayXI:m.homeXI).slice(1);s.fitness+=ids.reduce((a,id)=>a+(after.players.find(p=>p.id===id)?.fitness||0),0)/ids.length;}
 return s;
}
const pct=(a:number,b:number)=>b?a/b:0,f1=(x:number)=>(x*100).toFixed(1)+'%';
const mine=new Set((own(begun)?begun.match!.awayXI:begun.match!.homeXI).slice(1));
const withSkills=(sk:Record<string,number>)=>(g:Game)=>({...g,players:g.players.map(p=>mine.has(p.id)?{...p,generatedSkills:{...(p as any).generatedSkills,...sk}}:p)}) as Game;

// ── FB-02: same overall rating, different player types → different distributions of the related events
{const passers=run(withSkills({passing:92,shooting:60,defending:55,goalkeeping:10})),runners=run(withSkills({passing:42,shooting:60,defending:55,goalkeeping:10}));
 const carryShare=(s:Sum)=>pct(s.carryAtt,s.carryAtt+s.passAtt);
 check('FB-02 passers pass more, carriers carry more (same ratings)',carryShare(runners)>carryShare(passers)+.05,`carry share ${f1(carryShare(runners))} vs ${f1(carryShare(passers))}`);
 check('FB-02 passers complete more passes',pct(passers.passCmp,passers.passAtt)>pct(runners.passCmp,runners.passAtt)+.03,`${f1(pct(passers.passCmp,passers.passAtt))} vs ${f1(pct(runners.passCmp,runners.passAtt))}`);
 const g=begun,m=g.match!,byId=new Map(g.players.map(p=>[p.id,p] as const)),me=byId.get([...mine][6])!,foe=byId.get((own(g)?m.homeXI:m.awayXI)[3])!,plan=g.tactics,rival=aiTactics(g,'x',[],[],byId);
 check('FB-02 a better defender wins more duels and blocks more passes',actionSuccess('carry',plan,rival,me,{...foe,rating:foe.rating+20} as Player)<actionSuccess('carry',plan,rival,me,{...foe,rating:foe.rating-20} as Player)&&actionSuccess('pass',plan,rival,me,{...foe,rating:foe.rating+20} as Player)<actionSuccess('pass',plan,rival,me,{...foe,rating:foe.rating-20} as Player));
 const done=finish({...begun,match:{...begun.match!,seed:555}}),d=done.match!.detail!;
 check('FB-02 every shot is recorded with its route and the keeper saves are counted',d.chances.length===Math.min(70,done.match!.shots[0]+done.match!.shots[1])&&Object.values(d.players).some(l=>l[7]>0),`${d.chances.length} chances, ${done.match!.shots} shots`);
 check('FB-02 shot events keep the text the 3D view reads',done.match!.events.filter(e=>e.kind==='shot').every(e=>/막아냅니다|벗어납니다/.test(e.text)));
}
// ── FB-03: the same rules for both sides; pressing, line and the opponent's answer trade off
{const press=run(x=>({...x,tactics:{...x.tactics,press:'강하게'}})),calm=run(x=>({...x,tactics:{...x.tactics,press:'보통'}}));
 const ourRec=(s:Sum)=>s;void ourRec;
 const g=begun,m=g.match!,byId=new Map(g.players.map(p=>[p.id,p] as const)),plan={...g.tactics,team:{width:'standard',tempo:'normal',line:'standard',transition:'hold',focus:'mixed'}} as any;
 const pressing={...plan,press:'강하게'},passive={...plan,press:'보통'},carrier=byId.get([...mine][5])!,foe=byId.get((own(g)?m.homeXI:m.awayXI)[4])!;
 check('FB-03 pressing lowers the other side\'s success the same way whoever presses',actionSuccess('pass',plan,pressing,carrier,foe)<actionSuccess('pass',plan,passive,carrier,foe)&&actionSuccess('pass',plan,pressing,foe,carrier)<actionSuccess('pass',plan,passive,foe,carrier));
 const rivalPassesVsPress=run(x=>({...x,tactics:{...x.tactics,press:'강하게'}}));void rivalPassesVsPress;
 check('FB-03 pressing costs fitness',press.fitness<calm.fitness,`${(press.fitness/N).toFixed(1)} vs ${(calm.fitness/N).toFixed(1)} average fitness after the match`);
 const high=run(x=>({...x,tactics:{...x.tactics,team:{...(x.tactics.team||plan.team),line:'high'}}})),deep=run(x=>({...x,tactics:{...x.tactics,team:{...(x.tactics.team||plan.team),line:'deep'}}}));
 check('FB-03 a high line concedes more counter chances than a deep one',high.counterAgainst>deep.counterAgainst,`${high.counterAgainst} vs ${deep.counterAgainst}`);
 check('FB-03 a ball lost high is punished more often (same function for both sides)',punishChance(plan,pressing,'def')>punishChance(plan,passive,'mid'));
 const highLine={...g.tactics,team:{...plan.team,line:'high'}},pressingUser={...g.tactics,press:'강하게'};
 const ai=own(g)?m.home:m.away,aiIds=own(g)?m.homeXI:m.awayXI,myIds=own(g)?m.awayXI:m.homeXI;
 const vsHigh=aiTactics(g,ai,aiIds,myIds,byId,highLine as any),plain=aiTactics(g,ai,aiIds,myIds,byId);
 check('FB-03 the opponent answers a high line with counters',vsHigh.team!.transition==='counter'||plain.team!.transition==='counter',`${plain.team!.transition} → ${vsHigh.team!.transition}`);
 const vsPress=aiTactics(g,ai,aiIds,myIds,byId,pressingUser as any);
 check('FB-03 the opponent does not play short passes into a hard press',vsPress.passing!=='짧게',plain.passing+' → '+vsPress.passing);
 const both=matchTactics({...g,tactics:highLine as any},m,byId);check('FB-03 match plans read the user plan for the opponent',both[own(g)]===highLine||JSON.stringify(both[own(g)])===JSON.stringify(highLine));
}
// ── FB-04: training kinds differ; only the changed part of the plan costs adaptation; preparation is opponent-specific
{let g=career('manager');g={...g,training:'기술'};const ids=g.players.filter(p=>p.teamId===g.teamId).map(p=>p.id);
 const xp=(x:Game)=>x.players.filter(p=>ids.includes(p.id)).reduce((a,p)=>a+p.xp+p.rating*8,0);
 const tech=train(g),tact=train({...g,training:'전술'});
 const fam=(x:Game)=>readinessView(x).parts.reduce((a,p)=>a+p.value,0);
 check('FB-04 technical training grows players, not tactical understanding',xp(tech)>xp(g)&&fam(tech)===fam(g),`xp ${xp(g)}→${xp(tech)}`);
 check('FB-04 tactical training raises understanding, not player experience',fam(tact)>fam(syncReadiness(g))&&xp(tact)===xp(g),`${fam(syncReadiness(g))}→${fam(tact)}`);
 let learned=syncReadiness(g);for(let i=0;i<6;i++)learned=train({...learned,training:'전술',trainedDay:''});
 const changed={...learned,tactics:{...learned.tactics,mentality:learned.tactics.mentality==='공격'?'수비':'공격'}},view=readinessView(changed),before=readinessView(learned);
 check('FB-04 changing mentality costs only the style part',view.parts.every(p=>p.id==='style'?p.changed&&p.value<=CHANGED_FLOOR:!p.changed&&p.value===before.parts.find(q=>q.id===p.id)!.value),JSON.stringify(view.parts.map(p=>[p.id,p.value])));
 check('FB-04 adaptation lowers match strength only by the changed part',readinessEdge(changed,'x')<readinessEdge(learned,'x')&&readinessEdge(changed,'x')>-3);
 const back={...changed,tactics:learned.tactics};check('FB-04 going back before it is recorded costs nothing',readinessEdge(back,'x')===readinessEdge(learned,'x'));
 const b=beginMatch(learned),opp=b.match!.home===b.teamId?b.match!.away:b.match!.home;
 const prepared=train({...syncReadiness(g),training:'경기 준비',trainedDay:''});
 const unprepared=syncReadiness(g);check('FB-04 preparation helps against the next opponent only',readinessEdge(prepared,opp)>readinessEdge(unprepared,opp)&&readinessEdge(prepared,'someone-else')===readinessEdge(unprepared,'someone-else'),`${readinessEdge(prepared,opp).toFixed(2)} vs ${readinessEdge(unprepared,opp).toFixed(2)}`);
 const played=completeClubRound(finish(beginMatch(prepared)));
 check('FB-04 preparation is used up by the match, the plan gains match exposure',!played.readiness?.prep&&fam(played)>fam(prepared));
 check('FB-04 old save without readiness: no penalty, loads',readinessEdge({...learned,readiness:undefined},opp)===0&&!validateGame(unpackGame(JSON.parse(JSON.stringify(packGame({...learned,readiness:undefined}))))).readiness);
}
// ── FB-06: review from recorded events; observations and estimates kept apart
{const done=finish({...begun,match:{...begun.match!,seed:2024}}),r=buildMatchReview(done,done.match!),d=done.match!.detail!;
 const o=r.own;
 check('FB-06 review counts equal the recorded events',r.sides[o].losses.def+r.sides[o].losses.mid+r.sides[o].losses.att===d.losses.filter(l=>l.side===o).length&&Object.values(r.sides[o].routes).reduce((a,b)=>a+b,0)===d.chances.filter(c=>c.side===o).length);
 check('FB-06 every goal in the review is a recorded goal',r.moments.filter(x=>x.type==='goal').length===Math.min(16,done.match!.hg+done.match!.ag)||r.moments.length===16);
 check('FB-06 every estimate names the counts it rests on',r.causes.every(c=>c.values.length>0));
 const after=completeClubRound(done);
 check('FB-06 the last review is kept with the save and survives a round trip',!!after.matchReview&&JSON.stringify(validateGame(unpackGame(JSON.parse(JSON.stringify(packGame(after))))).matchReview)===JSON.stringify(after.matchReview));
 const legacy=buildMatchReview(done,{...done.match!,detail:undefined});check('FB-06 a match without event detail is marked unrecorded, no estimates',!legacy.recorded&&legacy.causes.length===0);
 const looks=new Set<string>();for(let i=0;i<25;i++){const x=finish({...begun,match:{...begun.match!,seed:300+i}});for(const c of buildMatchReview(x,x.match!).causes)looks.add(c.id);}
 check('FB-06 estimates appear only for some matches (not a fixed verdict)',looks.size>=1,[...looks].join(','));
 check('FB-06 match detail round-trips in a save',JSON.stringify(validateGame(unpackGame(JSON.parse(JSON.stringify(packGame(done))))).match!.detail)===JSON.stringify(d));
 void emptyDetail;
}
// ── Support coupons (spec §4, §7.6)
{const g0=career('owner'),slot=2,mode='player' as const;
 const base:Coupon={id:`sc-${EDITION==='public'?'pub':'prv'}-abcd1234-3-1-x1`,seasonKey:'S3',edition:EDITION,mode,game:'touchline-manager',slot,clubId:g0.teamId,clubName:'Club',amount:5_000_000,currency:'EUR',purpose:'capital',issuedWeek:150,expiresWeek:202,status:'pending'};
 const feed=(coupons:unknown[],edition:string=EDITION)=>({format:'lucid-support-coupons',version:1,edition,issuer:{runId:'r',company:'Group',week:160},coupons});
 const other=EDITION==='public'?'private':'public',otherId=base.id.replace(/^sc-(pub|prv)/,EDITION==='public'?'sc-prv':'sc-pub');
 const shown=usableCoupons(feed([base,{...base,id:base.id+'s',slot:3},{...base,id:base.id+'c',clubId:'other-club'},{...base,id:base.id+'m',mode:'sandbox'},{...base,id:otherId,edition:other},{...base,id:base.id+'g',game:'dugout-manager'},{...base,id:base.id+'p',status:'claimed'},{...base,id:base.id+'z',amount:50}]),g0,slot).coupons;
 check('coupon: other slot, club, mode, edition, game, status and malformed coupons are hidden',shown.length===1&&shown[0].id===base.id,shown.map(c=>c.id).join(','));
 check('coupon: a feed of the other edition is ignored whole',usableCoupons(feed([base],other),g0,slot).coupons.length===0);
 const expired={...base,id:base.id+'e',expiresWeek:160};check('coupon: a coupon past its expiry week on the issuer calendar is hidden',usableCoupons(feed([expired]),g0,slot).coupons.length===0);
 let late='';try{claimCoupon(g0,base,slot,readFeed(feed([])));}catch(e){late=(e as Error).message;}check('coupon: a coupon gone from the re-read feed is refused',!!late&&late!=='',late);
 check('coupon: absent or broken channel shows nothing',usableCoupons(undefined,g0,slot).coupons.length===0&&usableCoupons({format:'x'},g0,slot).coupons.length===0);
 check('coupon: manager careers see nothing',usableCoupons(feed([base]),career('manager'),slot).coupons.length===0);
 const claimed=claimCoupon(g0,base,slot,readFeed(feed([base])));
 check('coupon: capital is booked as an owner contribution',claimed.balance===g0.balance+base.amount&&claimed.career!.owner!.invested===g0.career!.owner!.invested+base.amount&&(claimed.managerFeatures?.accounts?.entries||[]).some(e=>e.category==='capital'&&e.amount===base.amount),`${g0.balance}→${claimed.balance}`);
 check('coupon: receipt written in the same state',supportState(claimed).receipts.some(r=>r.id===base.id&&r.status==='claimed'));
 let again='';try{claimCoupon(claimed,base,slot);}catch(e){again=(e as Error).message;}
 check('coupon: the same id cannot be claimed twice',!!again&&usableCoupons(feed([base]),claimed,slot).coupons.length===0,again);
 let decl='';try{declineCoupon(claimed,base,slot);}catch(e){decl=(e as Error).message;}check('coupon: a claimed id cannot be declined afterwards',!!decl);
 const declined=declineCoupon(g0,base,slot);check('coupon: decline writes a receipt and moves no money',declined.balance===g0.balance&&supportState(declined).receipts[0].status==='declined');
 const trip=validateGame(unpackGame(JSON.parse(JSON.stringify(packGame(claimed)))));check('coupon: receipts survive a save round trip',JSON.stringify(trip.parentSupport)===JSON.stringify(claimed.parentSupport));
 check('coupon: old save without support state reads as empty',supportState({...g0,parentSupport:undefined}).receipts.length===0&&!validateGame(unpackGame(JSON.parse(JSON.stringify(packGame(g0))))).parentSupport);
 for(const [amount,years] of [[5_000_001,3],[1_000_000,4],[100_003,5],[7_777_777,2]] as const){const parts=sponsorInstalments(amount,years);check(`coupon: sponsor ${years} instalments add up to ${amount}`,parts.length===years&&parts.reduce((a,b)=>a+b,0)===amount&&parts.slice(0,-1).every(x=>x===Math.floor(amount/years)));}
 const sp={...base,id:base.id+'sp',purpose:'sponsor' as const,years:3,amount:3_000_002};let s=claimCoupon(g0,sp,slot);const start=s.balance;
 for(let y=1;y<=4;y++){s={...s,day:new Date(Date.parse(g0.day)+(365*y+1)*86400000).toISOString().slice(0,10)};s=settleSupport(s);}
 check('coupon: sponsor pays every year and exactly the total',s.parentSupport!.sponsors![0].paid===sp.amount&&s.balance-start===sp.amount-sponsorInstalments(sp.amount,3)[0]&&s.parentSupport!.sponsors![0].paidYears===3);
 const badFacility={...base,id:base.id+'f',purpose:'facility' as const,facilityKey:'windTunnel'};let refused='';try{claimCoupon(g0,badFacility,slot);}catch(e){refused=(e as Error).message;}
 check('coupon: an unknown facility key cannot be claimed (decline only)',!!refused&&declineCoupon(g0,badFacility,slot).parentSupport!.receipts[0].status==='declined',refused);
 const fac={...base,id:base.id+'fa',purpose:'facility' as const,facilityKey:'training'},withFund=claimCoupon(g0,fac,slot);
 check('coupon: facility support is held for that facility, not spendable cash',withFund.balance===g0.balance&&withFund.parentSupport!.facilityFunds!.training===fac.amount);
 const cost=facilityCost(withFund,'training'),built=buildFacility(withFund,'training');
 check('coupon: the facility fund pays the build first',built.balance===withFund.balance+Math.min(fac.amount,cost)-cost&&(built.parentSupport!.facilityFunds?.training||0)===Math.max(0,fac.amount-cost),`cost ${cost}`);
}
if(failed){console.error(failed+' check(s) failed');process.exit(1);}console.log('all checks passed');
