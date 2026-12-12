import {recordCash} from './accounting';
import {coachProfile,coachFit} from './coaching-profiles';
import {configureSignedContract,makeFreeAgent,canParticipate} from './contracts';
import priorOrder from './draft-order-2025.json';
import type {Game,LeagueId,Team,Player,Position} from './baseball-types';
import type {Draft,DraftCandidate} from './world-types';
import {generatePlayer,positions} from './generation';
import {random,overall,addDays,clamp,money} from './rules';
import {standings} from './schedule';
import {world,worldId,finance} from './world';
import {compactHistory} from './save-compaction';
import {retirePlayers,removePlayers,protectedPlayers,compactRetirements,reviewFreeAgents} from './retirements';
export const DRAFT_RULES={
 GLB:{rounds:20,date:'07-12',name:'GLB Rule 4 드래프트',source:'',description:'고졸·전문대 1년·4년제 대학 3년 또는 21세 이상. 미국·캐나다·미국령 거주 후보. 상위 6순위 추첨, 총 20라운드.'},
 KDL:{rounds:11,date:'09-17',name:'KDL 신인 드래프트',source:'',description:'고졸·대졸·대학교 2학년 조기 참가. 전년도 순위 역순, 11라운드 전면 드래프트. 다음 시즌 등록.'},
 JDL:{rounds:10,date:'10-23',name:'JDL 신인선수 선택회의',source:'',description:'고교·대학·사회인. 1순위 동시 입찰과 중복 추첨, 2순위 역순·3순위 정순 반복. 본 지명 총 120명 한도, 선택 종료 가능.'},
 TDL:{rounds:30,date:'06-29',name:'TDL 신인선수 선발',source:'',description:'고졸 이상 국내 자격 후보. 전년도 성적 역순, 지명 종료 선언까지 진행. 외국인은 별도 계약.'}
};
const odds=[16.5,16.5,16.5,13.25,10,7.5,5.5,3.9,2.7,1.8,1.4,1.1,.9,.76,.62,.48,.36,.23];
function orderTeams(g:Game,league:LeagueId){const old=g.history.filter(r=>r.year===g.year-1&&g.teams.find(t=>t.id===r.team)?.league===league);const seed=priorOrder[league as keyof typeof priorOrder];const rows=old.length?old:g.year===2026&&seed?seed:standings(g,league);const ids=rows.sort((a,b)=>Number('postseason' in a&&a.postseason)-Number('postseason' in b&&b.postseason)||(a.w/(a.w+a.l||1))-(b.w/(b.w+b.l||1))||a.team.localeCompare(b.team)).map(r=>r.team);return ids.length?ids:g.teams.filter(t=>t.league===league).map(t=>t.id);}
function prospect(g:Game,t:Team,n:number):DraftCandidate{const x=random(g),path:DraftCandidate['path']=x<.48?'고졸':t.league==='GLB'&&x<.64?'전문대':t.league==='KDL'&&x<.64?'대학 조기 참가':t.league==='JDL'&&x>.87?'사회인':'대졸';const age=path==='고졸'?18:path==='전문대'?19:path==='대학 조기 참가'?20:path==='사회인'?23+Math.floor(random(g)*3):21+Math.floor(random(g)*2);const pot=1+Math.floor(random(g)*100),ca=1+Math.floor(random(g)*pot);const nation=t.league==='GLB'?(random(g)<.08?'CAN':random(g)<.06?'PUR':'USA'):t.nation;const p=generatePlayer(g,{...t,nation},n,g.year,true,{id:worldId(g,'rookie'),age,nation,pos:positions[n%positions.length]});for(const key of ['contact','power','eye','speed','fielding','stuff','control','stamina'] as const)p[key]=Math.round(clamp(ca-8+random(g)*16,1,pot));p.potential=pot;p.service=0;p.team='FA';p.level=t.league==='GLB'?'Rookie':'reserve';p.majorContract=false;p.contractAav=0;const school=`${nation==='KOR'?'국내':nation==='JPN'?'일본':nation==='TPE'?'대만':'북미'} ${path} 후보`;p.age=age;return {player:p,school,path,bonus:Math.round((t.league==='GLB'?15000:t.league==='JDL'?10000:5000)+(p.potential/100)**5*(t.league==='GLB'?8e6:t.league==='JDL'?700000:500000)),selectedBy:null};}
export function repairDraftAges(g:Game){
 const minimum=(path:string)=>path.includes('사회인')?23:path.includes('대학 조기 참가')?20:path.includes('대졸')?21:path.includes('전문대')?19:18;
 for(const d of g.world?.drafts||[])for(const c of d.candidates)if(c.player.generated){const floor=minimum(c.path);if(c.player.age<floor)c.player.age=floor;if(c.school.includes('생성 유소년 육성 계약'))c.school=c.path+' 후보';}
 for(const p of g.players)if(p.generated&&p.draft){const floor=minimum(p.draft.school)+Math.max(0,g.year-p.draft.year);if(p.age<floor)p.age=floor;}
}
export function ensureDrafts(g:Game){
 const w=world(g);repairDraftAges(g);
 for(const league of ['GLB','KDL','JDL','TDL'] as LeagueId[]){
  const ts=g.teams.filter(t=>t.league===league),rule=DRAFT_RULES[league];
  // Supply every mandatory round plus undrafted candidates. The previous small
  // youth pool exhausted before the listed 20 GLB / 11 KDL rounds were complete.
  const count=league==='GLB'?660:league==='KDL'?140:league==='JDL'?150:100;
  const old=w.drafts.find(d=>d.year===g.year&&d.league===league);
  if(old){if(!old.complete&&!g.match)for(let i=old.candidates.length;i<count;i++)old.candidates.push(prospect(g,ts[i%ts.length],i));continue;}
  const order=orderTeams(g,league);
  const d:Draft={id:`draft_${league}_${g.year}`,year:g.year,league,date:`${g.year}-${rule.date}`,deadline:addDays(`${g.year}-${rule.date}`,league==='GLB'?20:60),order,queue:[],cursor:0,candidates:[],picks:[],complete:false,started:false,passed:[],bonusSpent:{},bonusPools:{},lottery:[]};
  for(let i=0;i<count;i++)d.candidates.push(prospect(g,ts[i%ts.length],i));w.drafts.push(d);
 }
 return w.drafts.filter(d=>d.year===g.year);
}
function start(g:Game,d:Draft){if(d.started)return;d.started=true;let order=d.order;if(d.league==='GLB'){const participants=order.slice(0,18).map((id,i)=>({id,weight:odds[i],eligible:finance(g,g.teams.find(t=>t.id===id)!).lotteryYears<(finance(g,g.teams.find(t=>t.id===id)!).revenueSharing?2:1)}));const pool=participants.filter(t=>t.eligible);while(d.lottery.length<6&&pool.length){let x=random(g)*pool.reduce((s,t)=>s+t.weight,0),i=0;for(;i<pool.length-1;i++){x-=pool[i].weight;if(x<0)break;}d.lottery.push(pool.splice(i,1)[0].id);}const rest=order.filter(id=>!d.lottery.includes(id));const ineligible=participants.filter(p=>!p.eligible).map(p=>p.id);const eligible=rest.filter(id=>!ineligible.includes(id));order=[...d.lottery,...eligible.slice(0,9-d.lottery.length),...ineligible,...eligible.slice(9-d.lottery.length)];for(const id of d.order){const f=finance(g,g.teams.find(t=>t.id===id)!);f.lotteryYears=d.lottery.includes(id)?f.lotteryYears+1:0;}}
 if(d.league==='JDL'){// Interleave the two leagues by finishing rank; alternate round direction.
 const cl=order.filter(id=>g.teams.find(t=>t.id===id)?.division==='CL'),pl=order.filter(id=>g.teams.find(t=>t.id===id)?.division==='PL');order=cl.flatMap((id,i)=>[id,pl[i]]).filter(Boolean);
 }
 d.order=order;for(let round=1;round<=DRAFT_RULES[d.league].rounds;round++){const ids=d.league==='JDL'&&round>1&&round%2===1?[...order].reverse():order;for(const team of ids)d.queue.push({team,round});}
 if(d.league==='GLB')for(const id of order){const f=finance(g,g.teams.find(t=>t.id===id)!);let first=d.queue.findIndex(p=>p.team===id);if(f.draftPenalty){if(first<6)first=d.queue.findIndex(p=>p.team===id&&p.round===2);const [pick]=d.queue.splice(first,1);d.queue.splice(Math.min(first+10,d.queue.length),0,pick);f.draftPenalty=0;}if(f.draftForfeit){let remaining=f.draftForfeit;d.queue=d.queue.filter(p=>!(p.team===id&&p.round<=remaining));f.draftForfeit=0;}d.bonusPools[id]=Math.round(9e6+(30-order.indexOf(id))*260000);}
}
import {recordPick} from './scouting';
function best(g:Game,d:Draft,team:string){const t=g.teams.find(t=>t.id===team)!,f=finance(g,t),ps=g.players.filter(p=>p.team===team),counts=new Map<string,number>();for(const p of ps)counts.set(p.pos,(counts.get(p.pos)||0)+1);const profile=coachProfile(t.manager,team===g.teamId?g.office?.staff.find(s=>s.role==='manager')?.style:undefined);const score=(c:DraftCandidate)=>coachFit(profile,c.player)+overall(c.player)*(f.approach==='contend'?.7:.4)+c.player.potential*(f.approach==='rebuild'?.8:.6)+((counts.get(c.player.pos)||0)<2?8:0);const round=d.queue[d.cursor]?.round||1,spent=d.bonusSpent[team]||0,total=d.picks.filter(p=>p.team===team&&p.status==='signed').reduce((s,p)=>s+p.bonus,0);const available=d.candidates.filter(c=>!c.selectedBy);const affordable=available.filter(c=>c.bonus<=t.budget&&total+c.bonus<=f.draftBudget&&(d.league!=='GLB'||spent+(round>10?Math.max(0,c.bonus-150000):c.bonus)<=(d.bonusPools[team]||Infinity)*1.05));return (affordable.length?affordable:available).sort((a,b)=>score(b)-score(a)||a.player.id.localeCompare(b.player.id))[0];}
function commitPick(g:Game,d:Draft,team:string,round:number,c:DraftCandidate|null,lottery?:string[]){const t=g.teams.find(t=>t.id===team)!,f=finance(g,t);const pick={team,round,overall:d.picks.length+1,player:c?.player.id||null,name:c?.player.name||'지명 종료',bonus:c?.bonus||0,status:(c?'signed':'passed') as 'signed'|'passed'|'unsigned',...(lottery?{lottery}: {})};if(!c){d.passed.push(team);d.picks.push(pick);return;}c.selectedBy=team;const totalSpent=d.picks.filter(p=>p.team===team&&p.status==='signed').reduce((s,p)=>s+p.bonus,0),spent=d.bonusSpent[team]||0,charge=d.league==='GLB'&&round>10?Math.max(0,c.bonus-150000):c.bonus;const pool=d.bonusPools[team]||Infinity;
 if((t.budget<c.bonus||totalSpent+c.bonus>f.draftBudget||d.league==='GLB'&&spent+charge>pool*1.05)&&!(team===g.career.clubJob&&g.career.sandbox)){pick.status='unsigned';pick.bonus=0;d.picks.push(pick);return;}
 if(team===g.career.clubJob)recordPick(g,c.player);
 const p=structuredClone(c.player);p.team=team;p.contractEnd=g.year+(d.league==='GLB'?6:7);p.salary=d.league==='GLB'?40000:45000;p.level=d.league==='GLB'?'Rookie':'reserve';p.forty=false;p.draft={year:d.year,league:d.league,round,pick:pick.overall,school:c.school+' · '+c.path,bonus:c.bonus};if(['KDL','JDL'].includes(d.league))p.returnDate=`${g.year+1}-02-01`;g.players.push(p);if(!(team===g.career.clubJob&&g.career.sandbox))t.budget-=c.bonus;recordCash(g,-c.bonus,'signing',p.name,true,t.id);d.bonusSpent[team]=spent+charge;d.picks.push(pick);}
function jdlFirst(g:Game,d:Draft,chosen?:string){let unresolved=[...d.order];let requested=chosen;while(unresolved.length){const choices=new Map<string,string[]>();for(const team of unresolved){const c=team===g.career.clubJob&&requested?d.candidates.find(c=>c.player.id===requested&&!c.selectedBy):best(g,d,team);if(!c){commitPick(g,d,team,1,null);continue;}const ids=choices.get(c.player.id)||[];ids.push(team);choices.set(c.player.id,ids);}const again:string[]=[];for(const [id,bidders]of choices){const winner=bidders[Math.floor(random(g)*bidders.length)];commitPick(g,d,winner,1,d.candidates.find(c=>c.player.id===id)!,bidders);again.push(...bidders.filter(t=>t!==winner));}unresolved=again;requested=undefined;}d.cursor=d.order.length;}
function finish(g:Game,d:Draft){d.complete=true;for(const [id,spent]of Object.entries(d.bonusSpent)){const pool=d.bonusPools[id];if(pool&&spent>pool){const t=g.teams.find(t=>t.id===id)!;t.budget-=(spent-pool)*.75;recordCash(g,-(spent-pool)*.75,'tax','신인 보너스 풀 부담금',true,t.id);}}g.news.unshift({date:g.day,text:`${d.year} ${DRAFT_RULES[d.league].name} 종료 · 계약 ${d.picks.filter(p=>p.status==='signed').length}명`});}
export function advanceDraft(g:Game,league:LeagueId,selected?:string,delegate=false){if(g.match)throw Error('경기 결과를 확정하세요.');const d=ensureDrafts(g).find(d=>d.league===league)!;if(g.day<d.date)throw Error(`${d.date}부터 지명할 수 있습니다.`);if(d.complete)return g;start(g,d);const my=g.career.clubJob,manual=g.career.mode==='manager'&&!delegate&&g.teams.find(t=>t.id===my)?.league===league;
 if(selected&&(!manual||(d.league!=='JDL'||d.cursor!==0)&&d.queue[d.cursor]?.team!==my||d.candidates.every(c=>c.player.id!==selected||c.selectedBy)))throw Error('지명할 수 없는 후보입니다.');
 if(d.league==='JDL'&&d.cursor===0){if(manual&&!selected)return g;jdlFirst(g,d,selected);selected=undefined;}
 for(let guard=0;d.cursor<d.queue.length&&guard<1500;guard++){const q=d.queue[d.cursor];if(d.passed.includes(q.team)){d.cursor++;continue;}if(manual&&q.team===my&&!selected)break;let c=q.team===my&&selected?d.candidates.find(c=>c.player.id===selected&&!c.selectedBy):best(g,d,q.team);if(!c){d.cursor++;commitPick(g,d,q.team,q.round,null);continue;}
 const own=g.players.filter(p=>p.team===q.team),f=finance(g,g.teams.find(t=>t.id===q.team)!);if(!selected&&((d.league==='TDL'||d.league==='JDL')&&q.round>=(own.length<45?9:6))){commitPick(g,d,q.team,q.round,null);}else commitPick(g,d,q.team,q.round,c);d.cursor++;selected=undefined;}
 if(d.cursor>=d.queue.length)finish(g,d);return g;}
export function pendingDraft(g:Game){return ensureDrafts(g).find(d=>!d.complete&&d.date<=g.day&&g.teams.find(t=>t.id===g.career.clubJob)?.league===d.league&&g.career.mode==='manager');}
export function processDraftDay(g:Game,force=false){for(const d of ensureDrafts(g)){if(!d.complete&&(g.day>=d.date||force)){const day=g.day;if(force&&g.day<d.date)g.day=d.date;advanceDraft(g,d.league,undefined,force||g.career.mode==='owner'||g.teams.find(t=>t.id===g.career.clubJob)?.league!==d.league);g.day=day;}}}
export function passDraft(g:Game,league:LeagueId){const d=ensureDrafts(g).find(d=>d.league===league)!;if(d.league==='GLB'||d.league==='KDL')throw Error('이 리그는 남은 지명을 스카우트에게 위임할 수 있습니다.');if(!g.career.clubJob||g.career.mode!=='manager'||!d.started||d.complete||d.queue[d.cursor]?.team!==g.career.clubJob)throw Error('내 지명 차례가 아닙니다.');d.passed.push(g.career.clubJob);return advanceDraft(g,league);}
// Ratings keep two decimals: a full double on eight ratings cost about 0.1 KB per player in every save.
const rating2=(v:number)=>Math.round(v*100)/100;
export function rolloverPlayers(g:Game,outgoingClubs?:Map<string,string>){const w=world(g);/* DV-02: yearly growth and ageing now come from the weekly development (player-development.ts) */
 // Aged players (45, or 35+ by chance) leave as before; about one in ten joins a club's staff, the rest keep only a name record.
 const retiring=g.players.filter(p=>p.age>=45||p.age>=35&&random(g)<clamp((p.age-34)*.065+(p.team==='FA'?.12:0),0,.9));for(const p of retiring)if(p.team===g.career.clubJob)g.news.unshift({date:g.day,text:`${p.name} · ${p.age}세 은퇴`});retirePlayers(g,retiring,p=>p.team==='FA'?(outgoingClubs?.get(p.id)||p.team):p.team);
 // Undrafted amateurs enter the free-agent pool; they never appear in an assigned squad without a transaction.
 for(const d of w.drafts.filter(d=>d.year===g.year-1)){const available=d.candidates.filter(c=>!c.selectedBy).sort((a,b)=>b.player.potential-a.player.potential).slice(0,d.league==='GLB'?80:30);const known=new Set(g.players.map(p=>p.id));for(const c of available)if(!known.has(c.player.id))g.players.push({...structuredClone(c.player),team:'FA',contractEnd:g.year,returnDate:''});}
 for(const previous of w.drafts.filter(d=>d.year<g.year&&d.complete)){
  previous.candidates=[];previous.queue=[];
 }
 const fas=g.players.filter(p=>p.team==='FA').sort((a,b)=>(b.potential+overall(b))-(a.potential+overall(a)));const held=protectedPlayers(g);removePlayers(g,new Set(fas.slice(800).filter(p=>!held.has(p.id)).map(p=>p.id)));w.drafts=w.drafts.filter(d=>d.year>=g.year-1);
 for(const t of g.teams){if(t.squad&&t.squad!=='SENIOR')continue;let intake=0;const need=t.league==='NAT'?positions.slice(0,23):positions.slice(0,23);for(const pos of new Set(need)){const count=t.league==='NAT'?g.players.filter(p=>p.nation===t.nation&&p.pos===pos).length:g.players.filter(p=>p.team===t.id&&p.pos===pos).length,target=pos==='SP'?5:pos==='RP'?7:pos==='C'?2:1;for(let i=count;i<target;i++){const free=g.players.filter(p=>p.team==='FA'&&p.pos===pos&&!(p.contract?.league===t.league&&p.contract.noSignUntil>g.day)&&(p.nation===t.nation||t.league==='GLB')).sort((a,b)=>overall(b)-overall(a))[0];if(free&&t.league!=='NAT'){try{configureSignedContract(g,free,t,t.league==='GLB'?'minor':'standard');}catch{continue;}free.team=t.id;free.contractEnd=g.year+2;free.level=t.league==='GLB'?'AAA':'reserve';free.returnDate='';t.budget-=free.salary;recordCash(g,-free.salary,'players',free.name,true,t.id);}else{if(intake>=2)continue;intake++;const p=generatePlayer(g,t,9000+w.sequence,g.year,true,{id:worldId(g,'academy'),pos,age:19});for(const key of ['contact','power','eye','speed','fielding','stuff','control','stamina'] as const)p[key]=clamp(p[key],1,p.potential);g.players.push(p);}}}
  // Release fringe reserve players to keep long careers bounded; active contracts are still paid this year.
  if(t.league!=='NAT'){const all=g.players.filter(p=>p.team===t.id).sort((a,b)=>(b.potential+overall(b))-(a.potential+overall(a)));for(const p of all.slice(t.league==='GLB'?100:75)){if(p.level==='active'||!canParticipate(p)||p.contract?.rule5&&!p.contract.rule5.complete||p.contract?.second&&!p.contract.second.complete)continue;makeFreeAgent(g,p);}}
 }
 w.lastYear=g.year;compactRetirements(g);compactHistory(g);reviewFreeAgents(g);
}
