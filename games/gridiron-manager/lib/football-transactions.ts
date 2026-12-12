import {checkWages} from './board-room';
import {coachProfile,coachFit} from './coaching-profiles';
import type {Game,Player,Team} from './football-types';
import type {TradeOffer} from './management-types';
import {addDays,autoDepth,hash,news,POSITIONS,teamOf} from './football-common';
import {applyDeparture,capBreakdown,capLimit,departureCharge} from './football-cap';
import {ensureManagement} from './football-management';
import {seasonDate} from './football-season';
import {packageValue,tradePrice} from './trade-value';
import {ensurePlans,targetFit} from './ai-plans';

export const valuePlayer=(p:Player)=>Math.max(1,Math.pow(Math.max(0,p.rating-40),2)+(p.potential-p.rating)*35+(28-p.age)*45);
export const valuePick=(round:number)=>[0,2600,1450,900,600,400,250,160][round]??100;
export function tradingOpen(g:Game){const year=Number(g.day.slice(0,4));return g.day>=`${year}-03-11`&&g.day<=(year===2026?'2026-11-10':addDays(seasonDate.aglOpen(year),61));}
function rosterLimit(g:Game){const y=Number(g.day.slice(0,4)),cut=y===2026?'2026-08-30':addDays(seasonDate.aglOpen(y),-9);return g.day>=`${y}-03-11`&&g.day<cut?90:53;}
function rosterLegal(g:Game,t:Team,out:Player|undefined,incoming:Player|undefined){if(!incoming)return true;const camp=rosterLimit(g)===90;const group=(p:Player)=>camp?p.status!=='IR':p.status===incoming.status;const count=g.players.filter(p=>p.team===t.id&&group(p)).length-(out&&group(out)?1:0)+1;return count<=(camp?90:incoming.status==='practice'?16:incoming.status==='IR'?100:53);}
export function tradeFeasible(g:Game,buyer:string,p:Player,give?:Player,ignoreUserCap=false){
 const a=teamOf(g,buyer),b=teamOf(g,p.team);if(a.league!=='AGL'||b.league!=='AGL'||a.id===b.id)return false;
 if(give&&(give.team!==a.id||give.id===p.id))return false;
 if(!rosterLegal(g,a,give,p)||!rosterLegal(g,b,p,give))return false;
 // Sending a player leaves signing-bonus charges with the former club.
 const incoming={...p,bonus:0,bonusAnnual:0},out=give?{...give,bonus:0,bonusAnnual:0}:undefined;
 const buyerCap=capBreakdown(g,a.id,give?[give.id]:[],[incoming],give?departureCharge(g,give).current:0).total;
 const sellerCap=capBreakdown(g,b.id,[p.id],out?[out]:[],departureCharge(g,p).current).total;
 return (buyerCap<=capLimit(g,a.id)||ignoreUserCap)&&sellerCap<=capLimit(g,b.id);
}
export function competingOffers(g:Game,id:string){return (g.management?.offers??[]).filter(o=>o.player===id&&o.expires>=g.day&&validOffer(g,o)).sort((a,b)=>b.value-a.value);}
function validOffer(g:Game,o:TradeOffer){const p=g.players.find(p=>p.id===o.player&&p.team===o.seller),give=o.givePlayer?g.players.find(p=>p.id===o.givePlayer&&p.team===o.buyer):undefined,pick=o.givePick?g.picks.find(p=>p.id===o.givePick&&p.owner===o.buyer&&!p.player):undefined;return !!p&&(!o.givePlayer||!!give)&&(!o.givePick||!!pick)&&tradeFeasible(g,o.buyer,p,give);}
/** `agreed`: the price was already agreed in a staged negotiation (MK-02, trade-talks.ts); cap, roster and window are still checked. */
export function executeTrade(g:Game,buyer:string,target:string,giveId:string|null,pickId:string|null,ai=false,agreed=false){
 if(!tradingOpen(g))throw Error('현재는 AGL 트레이드 기간이 아닙니다.');
 const p=g.players.find(p=>p.id===target),give=giveId?g.players.find(p=>p.id===giveId):undefined,pick=pickId?g.picks.find(p=>p.id===pickId):undefined;
 if(!p||p.team===buyer||!g.teams.some(t=>t.id===p.team&&t.league==='AGL'))throw Error('현재 다른 AGL 구단 소속 선수를 선택하세요.');
 if(giveId&&(!give||give.team!==buyer)||pickId&&(!pick||pick.owner!==buyer||pick.player||pick.year<Number(g.day.slice(0,4))))throw Error('보유 선수와 사용 가능한 지명권만 제안하세요.');
 if(!give&&!pick)throw Error('선수나 지명권을 제안하세요.');
 // MK-04: the seller weighs the package by its own need and asks the contract- and need-based price; AI and user alike.
 const m=ensureManagement(g),amount=packageValue(g,p.team,give,pick?.round,valuePick),rival=ai?0:competingOffers(g,p.id).filter(o=>o.buyer!==buyer)[0]?.value??0;
 if(!agreed&&!g.career.sandbox&&amount<Math.max(tradePrice(g,p).ask,rival*1.025))throw Error(rival?`경쟁 구단 제안(${Math.round(rival)}점)보다 높은 조건이 필요합니다.`:'상대 구단이 제안을 거절했습니다. 보상 가치를 높이세요.');
 if(!tradeFeasible(g,buyer,p,give,!ai&&g.career.sandbox))throw Error('양 팀의 샐러리캡과 활성·연습 선수단 정원을 확인하세요.');
 if(g.office?.board&&(buyer===g.teamId||p.team===g.teamId))checkWages(g.office.board,g.players.filter(x=>x.team===g.teamId).reduce((n,x)=>n+x.salary,0),buyer===g.teamId?p.salary-(give?.salary||0):(give?.salary||0)-p.salary,g.career.sandbox);
 const seller=p.team,pname=p.name;applyDeparture(g,p);p.team=buyer;
 if(give){applyDeparture(g,give);give.team=seller;}
 if(pick)pick.owner=seller;
 const exchange=[give?.name,pick?`${pick.year} ${pick.round}R (${teamOf(g,pick.original).short})`:''].filter(Boolean).join(' + ');
 m.trades.unshift({date:g.day,buyer,seller,player:p.id,playerName:pname,exchange,value:amount,ai});m.trades=m.trades.slice(0,500);
 m.offers=m.offers.filter(o=>![p.id,give?.id].includes(o.player)&&o.givePlayer!==give?.id&&(!pick||o.givePick!==pick.id));autoDepth(g,buyer);autoDepth(g,seller);
 news(g,`${ai?'AI 거래':'트레이드'}: ${teamOf(g,buyer).short} ← ${pname} / ${teamOf(g,seller).short} ← ${exchange}`);
}
export function processAITrades(g:Game,force=false){
 const m=ensureManagement(g);if(g.match||!tradingOpen(g)||g.draft.active&&!g.draft.complete)return;
 if(!force&&m.lastAI&&Date.parse(g.day)-Date.parse(m.lastAI)<7*86400000)return;
 const protectedTeam=g.career.mode==='manager'?g.career.job:null;
 // Existing bids have a calendar deadline, allowing the player to compete before completion.
 for(const o of [...m.offers].filter(o=>o.expires<g.day).sort((a,b)=>b.value-a.value)){
  if(o.buyer===protectedTeam||o.seller===protectedTeam||!validOffer(g,o))continue;
  try{executeTrade(g,o.buyer,o.player,o.givePlayer,o.givePick,true);}catch{/* Changed roster/cap or the seller declined. */}
 }
 m.offers=m.offers.filter(o=>o.expires>=g.day&&validOffer(g,o));m.lastAI=g.day;
 const teams=g.teams.filter(t=>t.league==='AGL'&&t.id!==protectedTeam);
 // AI-01: each club shops for its multi-year plan (needs, age band, cap room) and offers its plan's sell list first.
 const plans=ensurePlans(g);
 const rosters=new Map(teams.map(t=>[t.id,g.players.filter(p=>p.team===t.id&&p.status==='active'&&(!p.injuryUntil||p.injuryUntil<=g.day))]));
 const sellers=teams.flatMap(t=>{const r=rosters.get(t.id)!,sell=new Set(plans[t.id]?.sell||[]);return r.filter(p=>r.filter(x=>x.pos===p.pos).length>=2&&p.rating>=55&&p.rating<=87).sort((a,b)=>Number(sell.has(b.id))-Number(sell.has(a.id))||hash(a.id+g.day)-hash(b.id+g.day)).slice(0,8);});
 let added=0;
 for(const buyer of teams.sort((a,b)=>hash(a.id+g.day)-hash(b.id+g.day))){
  if(added>=16)break;const own=rosters.get(buyer.id)!,profile=coachProfile(buyer.manager,buyer.id===g.teamId?g.office?.staff.find(s=>s.role==='manager')?.style:undefined),plan=plans[buyer.id],sell=new Set(plan?.sell||[]);
  const best=(pos:string)=>Math.max(35,...own.filter(p=>p.pos===pos).map(p=>p.rating));
  const planned=plan?[...new Set(plan.needs.map(n=>n.role))].filter(pos=>!['K','P'].includes(pos)):[];
  const needs=(planned.length?planned:POSITIONS.filter(pos=>!['K','P'].includes(pos)).sort((a,b)=>best(a)-best(b))).slice(0,5);
  const fit=(p:Player)=>plan?targetFit(plan,p):0;
  const targets=sellers.filter(p=>p.team!==buyer.id&&needs.includes(p.pos)&&p.rating>best(p.pos)+1&&fit(p)>-Infinity).sort((a,b)=>(fit(b)+b.rating+coachFit(profile,b))-(fit(a)+a.rating+coachFit(profile,a))).slice(0,10);
  for(const p of targets){
   const give=own.filter(x=>x.pos===p.pos&&x.rating<p.rating).sort((a,b)=>Number(sell.has(b.id))-Number(sell.has(a.id))||b.rating-a.rating)[0];if(!give)continue;
   const ask=tradePrice(g,p,buyer.id).ask,picks=g.picks.filter(x=>x.owner===buyer.id&&!x.player&&x.year>=Number(g.day.slice(0,4))&&x.year<=g.year+2).sort((a,b)=>valuePick(a.round)-valuePick(b.round));
   const pick=picks.find(k=>packageValue(g,p.team,give,k.round,valuePick)>=ask);if(!pick||!tradeFeasible(g,buyer.id,p,give)||m.offers.some(o=>o.buyer===buyer.id&&o.player===p.id))continue;
   m.offers.push({id:`bid-${++m.generatorSerial}`,player:p.id,seller:p.team,buyer:buyer.id,givePlayer:give.id,givePick:pick.id,value:packageValue(g,p.team,give,pick.round,valuePick),created:g.day,expires:addDays(g.day,6)});added++;break;
  }
 }
 m.offers=m.offers.slice(-100);
 if(added)news(g,`트레이드 시장: AI 구단 ${added}건 협상 진행 · 제안 유효 기간 7일`);
}
