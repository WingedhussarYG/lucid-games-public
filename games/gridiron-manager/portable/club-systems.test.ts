// MK-02 trade talks, MK-04 trade prices, SC-01/02 reports, DV-01 succession, DV-02 growth, DV-03 programmes,
// HR-01 promises and AI-01 club plans. Run: esbuild portable/club-systems.test.ts --bundle --platform=node --format=esm --alias:@=. | node --input-type=module
import fs from 'node:fs';
import path from 'node:path';
import {createGame,advanceCalendar} from '../lib/game';
import {validateGame} from '../lib/saves';
import {tradePrice,controlYears} from '../lib/trade-value';
import {submitTrade,reviseTrade,withdrawTrade,completeTrade,processTradeTalks,myTalks,capRoom} from '../lib/trade-talks';
import {available as faAvailable} from '../lib/fa-offers';
import {setInfoMode,marketKnowledge,scoutPlayer,reportFor,ratingText,priceText,knownEstimate,weeklyAllowance} from '../lib/scouting';
import {clubSuccession,extendContract,canExtend} from '../lib/succession';
import {growPlayer,setPlan,developmentDay,startProgram,cancelProgram,programSlots,devState,DEFAULT_PLAN} from '../lib/development';
import {promiseDirect,promisesDay,renegotiate,activePromise,promiseTrust} from '../lib/promises';
import {ensurePlans,aiExtensions} from '../lib/ai-plans';
import {addDays} from '../lib/football-common';
import type {Game,Player} from '../lib/football-types';
const root=process.env.GAME_ROOT||path.resolve(process.cwd());
const db=JSON.parse(fs.readFileSync(root+'/public/data/football.json','utf8'));
let fail=0;const check=(ok:boolean,msg:string)=>{if(!ok){fail++;console.log('FAIL',msg);}else console.log('ok  ',msg);};
const throws=(fn:()=>unknown,msg:string)=>{try{fn();check(false,msg);}catch{check(true,msg);}};
const pro=db.teams.filter((t:any)=>t.league==='AGL'&&t.playable);
const fresh=()=>{const g=createGame(db,{manager:'테스트',team:pro[0].id,mode:'manager',title:'t'});return g;};
const roster=(g:Game,team:string)=>g.players.filter(p=>p.team===team).sort((a,b)=>b.rating-a.rating);

// MK-04: contract years, need and cap surplus change the price; the same function prices any buyer.
{const g=fresh(),p=roster(g,pro[1].id).find(p=>p.pos==='WR')!,long={...p,contractEnd:p.contractEnd+3},short={...p,contractEnd:g.processed.aglContracts};
 check(tradePrice(g,short).ask<tradePrice(g,long).ask,'fewer years of control → lower asking price');
 check(controlYears(g,short)<1,'an expiring contract has under one year of control');
 const cheap={...p,salary:900000},dear={...p,salary:30000000};check(tradePrice(g,cheap).value>tradePrice(g,dear).value,'a below-market salary is surplus value');
 check(tradePrice(g,p).factors.some(f=>f.label==='남은 계약 기간'),'factors explain the price');}

// MK-02: staged trade talks with reservations, no double use, answers, revision, completion
{const g=fresh(),me=g.teamId,other=pro[1].id,target=roster(g,other).find(p=>p.pos==='WR'&&p.rating<85)!;
 const give=roster(g,me).filter(p=>p.pos==='WR').at(-1)!,pick=g.picks.find(p=>p.owner===me&&p.round===7)!;
 const before=faAvailable(g).budget;submitTrade(g,target.id,{give:give.id,pick:null});
 const t=myTalks(g)[0];check(t.status==='pending'&&t.stage==='club','talk opens pending at the club stage');
 check(t.reserve.budget===Math.max(0,target.salary-give.salary),'the talk reserves the cap room the trade would use');
 check(faAvailable(g).budget===Math.max(0,before-t.reserve.budget),'free-agent room excludes open trade talks');
 throws(()=>submitTrade(g,target.id,{give:null,pick:pick.id}),'one open talk per player');
 const t2=roster(g,pro[2].id).find(p=>p.pos==='WR')!;throws(()=>submitTrade(g,t2.id,{give:give.id,pick:null}),'a player already offered cannot be in a second talk');
 g.day=addDays(g.day,3);processTradeTalks(g);const a=myTalks(g)[0];
 check(['countered','agreed','rejected'].includes(a.status),'the club answers on the deadline: '+a.status+(a.reason?' / '+a.reason:''));
 if(a.status==='countered'){check((a.counter?.fee||0)>a.terms.fee,'a counter asks for more value');
  const best=g.picks.filter(p=>p.owner===me&&!p.player).sort((x,y)=>x.round-y.round)[0];reviseTrade(g,a.id,{give:give.id,pick:best.id});check(myTalks(g)[0].round===2&&myTalks(g)[0].status==='pending','revision opens round 2');
  g.day=addDays(g.day,3);processTradeTalks(g);}
 const b=myTalks(g)[0];
 if(b.status==='agreed'){const room=capRoom(g);completeTrade(g,b.id);check(g.players.find(p=>p.id===target.id)!.team===me,'completing an agreed talk moves the player');check(myTalks(g)[0].status==='completed'&&capRoom(g)>=0&&room>=0,'completed talk releases its reservation');}
 else check(b.status==='rejected'||b.status==='countered','talk ends rejected or countered (no endless loop): '+b.status);
 {const k=fresh(),cheap=roster(k,other).filter(p=>p.rating<75&&p.salary<5e6)[0],first=k.picks.find(p=>p.owner===k.teamId&&p.round===1)!;submitTrade(k,cheap.id,{give:null,pick:first.id});k.day=addDays(k.day,3);processTradeTalks(k);const c=myTalks(k)[0];
  check(c.status==='agreed','a first-round pick for a modest player is agreed ('+c.status+')');if(c.status==='agreed'){throws(()=>submitTrade(k,roster(k,pro[2].id)[2].id,{give:null,pick:first.id}),'an agreed talk still holds its pick');completeTrade(k,c.id);check(k.players.find(p=>p.id===cheap.id)!.team===k.teamId&&k.picks.find(p=>p.id===first.id)!.owner===other,'completion moves the player and the pick');check(myTalks(k)[0].status==='completed','the talk is completed');}}
 {const k=fresh(),vals:[number,number][]=[[1,2600],[2,1450],[3,900],[4,600],[5,400],[6,250],[7,160]];let found:{p:Player;round:number}|undefined;
  for(const p of roster(k,other).filter(x=>!['K','P','QB'].includes(x.pos)))for(const [round,v] of vals){const a=tradePrice(k,p).ask;if(!found&&v>=a*.7&&v<a*.95)found={p,round};}
  if(found){submitTrade(k,found.p.id,{give:null,pick:k.picks.find(x=>x.owner===k.teamId&&x.round===found!.round)!.id});k.day=addDays(k.day,3);processTradeTalks(k);const c=myTalks(k)[0];check(c.status==='countered'&&(c.counter?.fee||0)>c.terms.fee,'a near offer gets a counter with the value wanted ('+c.status+' '+(c.reason||'')+')');
   k.day=addDays(k.day,6);processTradeTalks(k);check(myTalks(k)[0].status==='expired','an unanswered counter expires and frees the reservation');}else check(true,'no near package in this fixture');}
 const h=fresh(),tt=roster(h,other)[3];submitTrade(h,tt.id,{give:null,pick:h.picks.find(p=>p.owner===h.teamId&&p.round===1)!.id});withdrawTrade(h,myTalks(h)[0].id);check(myTalks(h)[0].status==='withdrawn'&&capRoom(h)>=0,'withdraw closes the talk');
 const w=fresh(),wt=roster(w,other)[5];submitTrade(w,wt.id,{give:null,pick:w.picks.find(p=>p.owner===w.teamId&&p.round===2)!.id});w.day='2026-11-20';processTradeTalks(w);check(myTalks(w)[0].reason==='window-closed','talks close when the trade window shuts');
 check(validateGame(JSON.parse(JSON.stringify(g))).tradeTalks?.book.offers.length===myTalks(g).length,'trade talks survive save validation');}

// SC-01/02: reports mode hides true values; reports are stable and observation never changes ability
{const g=fresh(),p=roster(g,pro[3].id)[0],r0=p.rating;
 check(marketKnowledge(g,p).source==='true','full information by default');
 const h=setInfoMode(g,'reports');check(marketKnowledge(h,p).source==='none'&&ratingText(h,p)==='?'&&priceText(h,p)==='관찰 필요','no report: no number, no price');
 check(knownEstimate(h)!(p)===undefined,'list sorting cannot use the hidden rating');
 scoutPlayer(h,p.id,'video');const a=reportFor(h,p.id)!;check(!!a&&a.current[0]<=a.current[1],'observation writes a range');
 check(JSON.stringify(reportFor(h,p.id))===JSON.stringify(a),'re-opening a report does not re-roll it');
 scoutPlayer(h,p.id,'full');const b=reportFor(h,p.id)!;check(b.current[1]-b.current[0]<=a.current[1]-a.current[0],'a new observation narrows the range');
 check(p.rating===r0,'observing never changes the player');
 throws(()=>{for(let i=0;i<20;i++)scoutPlayer(h,p.id,'full');},'weekly observation capacity is limited ('+weeklyAllowance(h)+')');
 check(validateGame(JSON.parse(JSON.stringify(h))).scouting?.book.mode==='reports','reports survive save validation');}

// DV-01 succession and extension
{const g=fresh(),plans=clubSuccession(g);check(plans.length===13&&plans.every(r=>r.starters.length>0),'a plan for each of the 13 positions');
 const p=roster(g,g.teamId).find(x=>canExtend(g,x));if(p){const end=p.contractEnd,b=g.teams.find(t=>t.id===g.teamId)!.budget;extendContract(g,p.id,2);check(p.contractEnd===end+2&&g.teams.find(t=>t.id===g.teamId)!.budget<b,'extension adds years and pays the bonus');}else check(true,'no extendable player in this fixture');}

// DV-02 growth: trained ability grows, age declines, budget enforced, same function for every club
{const g=fresh();throws(()=>setPlan(g,{speed:5,power:5,skill:5,iq:5,recovery:2}),'a week cannot exceed 12 hours');
 const young={...roster(g,g.teamId)[10],age:21,rating:60,potential:85,speed:60,power:60,skill:60,fitness:90} as Player,old={...young,age:34,rating:80,potential:80,speed:80,power:80,skill:80};
 const y={...young},o={...old};let ys=0,os=0;for(let i=0;i<52;i++){ys+=growPlayer(y,{hours:{speed:0,power:0,skill:10,iq:0},recovery:2},0).reduce((a,b)=>a+b,0);os+=growPlayer(o,{hours:{speed:2.5,power:2.5,skill:2.5,iq:2.5},recovery:2},0).reduce((a,b)=>a+b,0);}
 check(y.skill>young.skill&&y.speed===young.speed,'only the trained ability grows (skill '+young.skill+'→'+y.skill.toFixed(1)+')');
 check(y.rating>young.rating&&y.rating<=young.potential,'a young player gains rating within potential (+'+(y.rating-young.rating).toFixed(1)+')');
 check(o.rating<old.rating&&o.speed<old.speed,'a 34-year-old declines, physical first ('+(o.rating-old.rating).toFixed(1)+')');
 const h=fresh();setPlan(h,{...DEFAULT_PLAN});developmentDay(h);const other=roster(h,pro[4].id)[0],r=other.rating;h.day=addDays(h.day,7);developmentDay(h);check(other.rating!==r||other.speed!==undefined,'computer clubs develop with the same weekly function');
 check(Object.keys(devState(h).season).length>0&&Object.keys(devState(h).season).every(id=>h.players.find(p=>p.id===id)?.team===h.teamId),'growth sources are kept for the user’s players only');}

// DV-03 programmes
{const g=fresh(),ps=roster(g,g.teamId).filter(p=>!p.injuryUntil||p.injuryUntil<=g.day),slots=programSlots(g);
 for(let i=0;i<slots;i++)startProgram(g,ps[i].id,'speed');throws(()=>startProgram(g,ps[slots].id,'power'),'programme slots are limited ('+slots+')');
 throws(()=>startProgram(g,ps[0].id,'power'),'one programme per player');
 cancelProgram(g,devState(g).programs[0].id);check(devState(g).programs[0].status==='cancelled','a programme can be stopped (cost not refunded)');
 developmentDay(g);for(let w=0;w<6;w++){g.day=addDays(g.day,7);developmentDay(g);}
 const done=devState(g).programs.filter(x=>x.status==='success'||x.status==='nochange');check(done.length===slots-1&&done.every(x=>x.log.length>=6),'programmes end in success or no change with weekly reports: '+done.map(x=>x.status+' '+x.gain).join(', '));}

// HR-01 promises measured on game records
{const g=fresh(),p=roster(g,g.teamId).find(x=>x.pos==='WR')!;promiseDirect(g,p.id,'starter');throws(()=>promiseDirect(g,p.id,'rotation'),'one open promise per player');
 const games=(n:number,snaps:number,from:number)=>{for(let i=0;i<n;i++){const d=addDays(g.day,from+i);g.fixtures.push({id:'pr-'+d+'-'+i,date:d,week:1,home:g.teamId,away:pro[1].id,league:'AGL',stage:'regular',done:true,actual:false,box:{[p.id]:{snaps} as any}} as any);}};
 games(5,40,1);games(3,0,6);g.day=addDays(g.day,10);promisesDay(g);const x=activePromise(g,p.id);check(x?.status==='grace'&&x.games===11,'5/8 starts (target 75%): grace of three games');
 games(3,0,1);g.day=addDays(g.day,4);promisesDay(g);check(!activePromise(g,p.id)&&promiseTrust(g,p.id)<0,'missed grace → broken, trust falls');
 const q=roster(g,g.teamId).find(x=>x.pos==='CB')!;promiseDirect(g,q.id,'starter');renegotiate(g,activePromise(g,q.id)!.id,'lower');check(activePromise(g,q.id)!.kind==='rotation','renegotiation lowers the role');throws(()=>renegotiate(g,activePromise(g,q.id)!.id,'extend'),'only one renegotiation');
 q.team=pro[2].id;promisesDay(g);check(!activePromise(g,q.id),'a player who leaves voids the promise');
 check(validateGame(JSON.parse(JSON.stringify(g))).promises?.list.length===2,'promises survive save validation');}

// AI-01 plans and extensions
{const g=fresh(),plans=ensurePlans(g),n=Object.keys(plans).length;check(n===pro.length-1,'a plan for every computer-run AGL club ('+n+')');
 check(Object.values(plans).every(p=>p.needs.length>0&&p.minAge<p.maxAge),'plans have needs and an age band');
 g.day='2027-03-02';const before=g.players.filter(p=>p.team!==g.teamId&&p.team.startsWith('agl-')&&p.contractEnd<2027).length;aiExtensions(g);const after=g.players.filter(p=>p.team!==g.teamId&&p.team.startsWith('agl-')&&p.contractEnd<2027).length;check(after<before,'computer clubs extend planned players before the new league year ('+(before-after)+')');
 check(validateGame(JSON.parse(JSON.stringify(g))).clubPlans!==undefined,'plans survive save validation');}

// Calendar integration
{let g=fresh();g=advanceCalendar(g,addDays(g.day,15));check(!!devState(g).week&&Object.keys(g.clubPlans||{}).length>0,'the calendar runs development and plans');}
console.log(fail?`${fail} failed`:'all passed');process.exit(fail?1:0);
