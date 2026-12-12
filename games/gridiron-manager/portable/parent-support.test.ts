// Support coupons in this game: owner equity, no double claim, other saves' coupons hidden, sponsor instalments,
// facility funds and save compatibility. Run like the other portable tests (esbuild bundle, node).
import fs from 'node:fs';
import path from 'node:path';
import {createGame} from '../lib/game';
import {improveFacility} from '../lib/football-career';
import {validateGame} from '../lib/saves';
import {couponList,decideCoupon,settleSponsorSeason,keepReceipts,contextOf} from '../lib/parent-support';
import {readFeed,type SupportFeed} from '../lib/parent-support-client';
const root=process.env.GAME_ROOT||path.resolve(process.cwd());
const db=JSON.parse(fs.readFileSync(root+'/public/data/football.json','utf8'));
let fail=0;const check=(ok:boolean,msg:string)=>{console.log((ok?'ok   ':'FAIL ')+msg);if(!ok)fail++;};
const throws=(fn:()=>unknown)=>{try{fn();return false;}catch{return true;}};
const team=db.teams.find((t:any)=>t.league!=='CFB'&&t.playable).id;
const owner=()=>{const g=createGame(db,{manager:'테스트',team,mode:'owner',title:'t'});g.career.mode='owner';return g;};
const c=(over:Record<string,unknown>={})=>({id:'sc-pub-run12345-2-1-a1',seasonKey:'S2',edition:'public',mode:'player',game:'gridiron-manager',slot:1,clubId:team,clubName:'x',amount:2_000_000,currency:'USD',purpose:'capital',issuedWeek:100,expiresWeek:152,status:'pending',...over});
const feed=(coupons:unknown[],over:Record<string,unknown>={})=>readFeed({format:'lucid-support-coupons',version:1,edition:'public',issuer:{runId:'run12345',company:'루시드 그룹',week:110},coupons,...over}) as SupportFeed;
const budget=(g:any)=>g.teams.find((t:any)=>t.id===g.teamId).budget;

{const g=owner(),f=feed([c()]);const before=budget(g);
 check(couponList(f,g,1).length===1,'a pending coupon for this save is listed');
 decideCoupon(g,f,1,c().id,'claim');check(budget(g)===before+2_000_000,'capital: the club budget grows by the amount (owner equity)');
 check(g.parentSupport!.receipts.length===1&&g.parentSupport!.receipts[0].status==='claimed','a claimed receipt is written');
 check(throws(()=>decideCoupon(g,f,1,c().id,'claim'))&&budget(g)===before+2_000_000,'claiming the same coupon again is refused and pays nothing');
 check(couponList(f,g,1).length===0,'a claimed coupon is no longer listed');
 const book=(g as any).office.capitalBasis;check(typeof book==='number','the equity basis is tracked for dividends');}
{const g=owner();
 const others=[c({id:'sc-prv-run12345-2-1-b1',edition:'private'}),c({id:'sc-pub-run12345-2-1-b2',slot:2}),c({id:'sc-pub-run12345-2-1-b3',clubId:'other'}),c({id:'sc-pub-run12345-2-1-b4',mode:'sandbox'}),c({id:'sc-pub-run12345-2-1-b5',game:'touchline-manager'}),c({id:'sc-pub-run12345-2-1-b6',expiresWeek:110})];
 check(couponList(feed(others),g,1).length===0,'other edition, slot, club, mode, game and expired coupons are hidden');
 check(couponList(feed([c()],{edition:'private'}),g,1).length===0,'a feed from the other edition is ignored');
 const m=owner();m.career.mode='manager';check(couponList(feed([c()]),m,1).length===0,'a manager career (not the owner) sees nothing');
 check(couponList(null,g,1).length===0,'no channel: nothing to show');}
{const g=owner(),id='sc-pub-run12345-2-1-s1',f=feed([c({id,purpose:'sponsor',years:3,amount:1_000_001})]);const before=budget(g);
 decideCoupon(g,f,1,id,'claim');check(budget(g)===before+333_333,'sponsor: the first season is paid on acceptance');
 for(let y=0;y<4;y++){g.year++;settleSponsorSeason(g);}
 check(budget(g)===before+1_000_001,'sponsor: the yearly instalments add up to the amount');
 settleSponsorSeason(g);check(budget(g)===before+1_000_001,'sponsor: a season is never paid twice');}
{const g=owner(),f=feed([c({id:'sc-pub-run12345-2-1-f1',purpose:'facility',facilityKey:'youth'}),c({id:'sc-pub-run12345-2-1-f2',purpose:'facility',facilityKey:'training',amount:5_000_000})]);
 const list=couponList(f,g,1);check(list.find(x=>x.facilityKey==='youth')?.blocked==='unknown-facility','a facility this club does not have can only be declined');
 check(throws(()=>decideCoupon(g,f,1,'sc-pub-run12345-2-1-f1','claim')),'claiming it is refused');decideCoupon(g,f,1,'sc-pub-run12345-2-1-f1','decline');check(g.parentSupport!.receipts.at(-1)!.status==='declined','declined receipt written');
 const before=budget(g);decideCoupon(g,f,1,'sc-pub-run12345-2-1-f2','claim');check(budget(g)===before&&g.parentSupport!.funds!.training===5_000_000,'facility: the money goes to the building fund, not to cash');
 const t=g.teams.find(t=>t.id===g.teamId)!,level=t.facilities.training;const cost=level*3_000_000;const cash=budget(g);improveFacility(g,'training');
 check(t.facilities.training===level+1&&budget(g)===cash-Math.max(0,cost-5_000_000)&&(g.parentSupport!.funds!.training||0)===Math.max(0,5_000_000-cost),'the fund pays for the upgrade before club cash');}
{const g=owner();const plain=JSON.parse(JSON.stringify(g));delete plain.parentSupport;check(!validateGame(plain).parentSupport,'an old save without receipts still loads');
 decideCoupon(g,feed([c()]),1,c().id,'claim');const back=validateGame(JSON.parse(JSON.stringify(g)));check(back.parentSupport?.receipts.length===1,'receipts survive a save round trip');
 const stale=JSON.parse(JSON.stringify(plain));keepReceipts(g,stale);check(stale.parentSupport.receipts.length===1,'a stale write cannot drop receipts');
 check(contextOf(g,3).slot===3&&contextOf(g,3).owned===true,'context uses the open slot and owner flag');}
console.log(fail?`parent-support: ${fail} FAILED`:'parent-support: ALL OK');if(fail)process.exitCode=1;
