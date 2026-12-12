import {compactHistory} from './save-compaction';
import {settleSponsorSeason,contextOf,GAME_ID as SUPPORT_GAME} from './parent-support';
import {seasonDividend} from './parent-dividend';
import {EDITION as SUPPORT_EDITION} from './edition';
import {migratePeople,officeDay,ensureGameOffice,officePort} from './office-adapter';
import {officeEntry} from './club-office';
import {foundClub} from './club-founding';
import type {TeamDesign} from './team-design';
import {initializeBoardAffiliation,managementDay} from './football-management';
import {processAITrades} from './football-transactions';
import {capLimit,capUsed} from './football-cap';
import type {Database,Fixture,Game,Position,Team} from './football-types';
import {addDays,autoDepth,blankStats,clamp,defaultTactics,hash,news,POSITIONS,rand,teamOf} from './football-common';
import {createMatch,finishMatch,commitResult} from './football-match';
import {createPicks,developTo,fillRoster,generatedPlayer,generateOffers,makePools,offseason,prepareDraft} from './football-career';
import {removePlayers,retirePlayers,retirementAge} from './football-retirement';
import {futureCollege,futureAGL,nextFixture,progressPostseason,record,seasonDate} from './football-season';
import {appointBoard,settleBoard,closeBoardSeason} from './board-trust';
import {processFaOffers,answeredToday} from './fa-offers';
import {clubSystemsDay,clubSystemsSeason} from './club-systems';
import {tradeAnsweredToday} from './trade-talks';
export type * from './football-types';
export {nextFixture,record,collegeRanking,rankTeams} from './football-season';
export {teamOf,autoDepth,money,capUsed,AGL_CAP,passerRating} from './football-common';
export function createGame(db:Database,options:{founding?:TeamDesign;manager:string;team:string;mode:'manager'|'owner';sandbox?:boolean;ownerStyle?:string;wealth?:number;title?:string}):Game{
 const teams=structuredClone(db.teams),players=structuredClone(db.players),team=teams.find(t=>t.id===options.team&&t.playable);if(!team)throw Error('플레이할 팀을 선택하세요.');if(!options.manager.trim())throw Error('감독 이름을 입력하세요.');
 const g:Game={schemaVersion:1,title:options.title?.trim()||team.short+' 커리어',manager:options.manager.trim(),teamId:team.id,year:2026,day:'2026-08-01',round:0,updated:new Date().toISOString(),seed:hash(options.manager+team.id+Date.now()),teams,players,fixtures:structuredClone(db.fixtures),career:{mode:options.mode,sandbox:!!options.sandbox,job:team.id,ownerStyle:options.ownerStyle||'대기업 재벌',wealth:options.wealth??2,reputation:55,investedYear:0,history:[{team:team.id,name:options.mode==='owner'?team.manager:options.manager,from:'2026-08-01',to:null,w:0,l:0,t:0}]},match:null,checkpoint:null,picks:[],draft:{year:2026,active:false,complete:true,index:0,order:[]},playoffs:[],trophies:[],history:[],news:[],offers:[],recruitOffers:[],processed:{collegeExit:2025,aglContracts:2026,recruitYear:2026,cutdownYear:2025},sources:db.sources};
 for(const p of players)if(p.team.startsWith('agl-'))p.status='active';
 if(options.mode==='manager')team.manager=options.manager;if(options.sandbox)team.budget=1e14;
 for(const t of teams)autoDepth(g,t.id);migratePeople(g);makePools(g);createPicks(g,2027);createPicks(g,2028);generateOffers(g);initializeBoardAffiliation(g);processAITrades(g,true);news(g,`${team.name} ${options.mode==='owner'?(team.league==='CFB'?'체육국장':'구단주'):'감독'} 커리어 시작`);if(options.founding)foundClub(g,options.founding);appointBoard(g);return g;
}
function simulate(g:Game,f:Fixture){const m=createMatch(g,f,0);finishMatch(g,m);commitResult(g,m);}
/** Every calendar day processes both leagues; job matches can pause the calendar. */
export function advanceCalendar(original:Game,to:string,stopForJob=false){if(original.match)throw Error('진행 중인 경기를 먼저 확정하세요.');const g=structuredClone(original);if(to<g.day)throw Error('지난 날짜로 이동할 수 없습니다.');if(to>addDays(g.day,370))throw Error('한 번에 1년 이내로 진행하세요.');let date=g.day;
 while(date<=to){developTo(g,date);officeDay(g);managementDay(g);processAITrades(g);processFaOffers(g);clubSystemsDay(g);if(stopForJob&&(answeredToday(g)||tradeAnsweredToday(g))){g.updated=new Date().toISOString();return g;}progressPostseason(g);
  let guard=0;while(guard++<12){const due=g.fixtures.filter(f=>!f.done&&f.date<=g.day).sort((a,b)=>a.date.localeCompare(b.date)||a.id.localeCompare(b.id));if(!due.length)break;let changed=false;for(const f of due){if(stopForJob&&(f.home===g.career.job||f.away===g.career.job))return g;const managed=f.home===g.career.job||f.away===g.career.job;simulate(g,f);if(managed)news(g,`수석코치 대행: ${teamOf(g,f.home).short} ${f.score?.join('–')} ${teamOf(g,f.away).short}`);changed=true;}progressPostseason(g);if(!changed)break;}
  offseason(g);settleBoard(g);if(date===to)break;date=addDays(date,1);
 }
 g.updated=new Date().toISOString();return g;
}
export function advanceToNext(g:Game){const f=nextFixture(g);const goal=f?.date??addDays(g.day,30);return advanceCalendar(g,goal<g.day?g.day:goal,true);}
export function afterResult(g:Game){for(const f of g.fixtures.filter(f=>!f.done&&f.date<=g.day&&f.home!==g.career.job&&f.away!==g.career.job))simulate(g,f);progressPostseason(g);offseason(g);officeDay(g);managementDay(g);processAITrades(g);settleBoard(g);g.updated=new Date().toISOString();}
function replenish(g:Game,t:Team){fillRoster(g,t);let roster=g.players.filter(p=>p.team===t.id);let created=0;for(const pos of POSITIONS){if(roster.filter(p=>p.pos===pos).length>=2)continue;const p=g.players.filter(p=>p.team===(t.league==='AGL'?'FA':'HS')&&p.pos===pos).sort((a,b)=>b.rating-a.rating)[0];if(p){p.team=t.id;p.status='active';p.contractEnd=g.year+1;p.salary=t.league==='AGL'?Math.max(900000,p.salary):0;roster.push(p);}else if(created<4){const q=generatedPlayer(g,t.id,pos);q.salary=t.league==='AGL'?900000:0;g.players.push(q);roster.push(q);created++;}}if(t.league==='AGL')for(const p of roster)p.status='active';autoDepth(g,t.id);}
export function newSeason(original:Game){if(original.match)throw Error('진행 중인 경기를 먼저 마치세요.');if(original.day<`${original.year+1}-05-02`)throw Error('드래프트 이후 다음 시즌으로 이동할 수 있습니다.');if(!original.draft.complete)throw Error('신인 드래프트를 먼저 마치세요.');let g=advanceCalendar(original,original.day>`${original.year+1}-07-31`?original.day:`${original.year+1}-07-31`);closeBoardSeason(g);for(const t of g.teams.filter(t=>t.playable)){const r=record(g,t.id);g.history.push({year:g.year,team:t.id,w:r.w,l:r.l,t:r.t,pf:r.pf,pa:r.pa});}
 payParentDividend(g);g.year++;settleSponsorSeason(g);const agl=futureAGL(g),cfb=futureCollege(g),pre=g.fixtures.filter(f=>f.stage==='preseason').map((f,i)=>({...f,id:`${g.year}-AGL-pre-${i}`,date:addDays(`${g.year}-08-01`,Math.max(5,Number(f.date.slice(8))-1)),home:f.away,away:f.home,done:false,score:undefined,winner:undefined,box:undefined,quarters:undefined,actual:false}));g.fixtures=[...pre,...agl,...cfb].sort((a,b)=>a.date.localeCompare(b.date));g.playoffs=[];g.day=`${g.year}-08-01`;g.round=0;retirePlayers(g,g.players.filter(p=>p.age>=retirementAge(p)));removePlayers(g,new Set(g.players.filter(p=>['HS','PORTAL'].includes(p.team)&&p.age>=24).map(p=>p.id)));const clubs=new Set(g.teams.filter(t=>t.league==='AGL'||t.playable).map(t=>t.id));for(const p of g.players){if(p.year===0||!g.teams.some(t=>t.id===p.team&&t.league==='CFB'&&t.playable)&&p.team!=='HS')p.age++;p.stats=blankStats();p.fitness=100;p.sharpness=80;p.conditionDay=g.day;p.training.lastDay='';if(clubs.has(p.team)){
  // Veteran explosiveness tapers as the professional season turns over.
  if(p.year===0&&p.age>=26&&p.rating>78){
   const decline=Math.min(1.55,(p.age-25)*.28,(p.rating-78)*.16);
   p.speed=clamp(p.speed-decline);p.rating=clamp(p.rating-decline);
  }
  continue;
 }if(p.age>30)p.rating=clamp(p.rating-.5);else if(p.rating<p.potential)p.rating=Math.min(p.potential,clamp(p.rating+1));}
 for(const t of g.teams){replenish(g,t);t.strength=g.players.filter(p=>p.team===t.id).sort((a,b)=>b.rating-a.rating).slice(0,22).reduce((s,p)=>s+p.rating,0)/22;}for(let i=0;i<850;i++)g.players.push(generatedPlayer(g,'HS',POSITIONS[i%13],18));g.picks=g.picks.filter(p=>p.year>=g.year);createPicks(g,g.year+1);createPicks(g,g.year+2);const capPools:Record<string,number>={FA:1000,HS:1200,PORTAL:350};const kept=new Set(g.players.filter(p=>capPools[p.team]).sort((a,b)=>b.rating-a.rating).filter(p=>capPools[p.team]-->0).map(p=>p.id));removePlayers(g,new Set(g.players.filter(p=>['FA','HS','PORTAL'].includes(p.team)&&!kept.has(p.id)).map(p=>p.id)));g.recruitOffers=[];generateOffers(g);news(g,`${g.year} 시즌 개막 준비 · AGL 여름 훈련 캠프 시작, 공석을 스카우트진이 보충했습니다. 8월 등록 마감에는 53명으로 정리합니다.`);clubSystemsSeason(g);settleBoard(g);return compactHistory(g);
}

// Bridge byes and qualification windows without delegating the next user fixture.
export function bridgePostseason(g:Game){if(g.match||!g.career.job)return g;const own=teamOf(g,g.career.job),regular=g.fixtures.filter(f=>f.league===own.league&&f.stage==='regular'&&(f.home===own.id||f.away===own.id));if(!regular.length||regular.some(f=>!f.done))return g;for(let i=0;i<90;i++){progressPostseason(g);const f=nextFixture(g);if(f)return advanceCalendar(g,f.date>g.day?f.date:g.day,true);const p=g.playoffs.find(p=>p.league===own.league);if(p?.champion||p&&p.stage>=1&&p.seeds.length&&!p.seeds.some(seed=>seed.includes(own.id))||g.day>=`${g.year+1}-02-20`)break;const eliminated=g.fixtures.some(f=>f.done&&f.stage!=='regular'&&f.stage!=='conference'&&(f.home===own.id||f.away===own.id)&&f.winner!==own.id);if(eliminated)break;g=advanceCalendar(g,addDays(g.day,1),true);}return g;}
/** Season settlement: the parent dividend to the group that supports this owner career (parent-dividend.ts). Season = Aug–Jul. */
function payParentDividend(g:Game){const y=g.year,p=officePort(g);
 const r=seasonDividend(g,{edition:SUPPORT_EDITION,game:SUPPORT_GAME,mode:g.career.sandbox?'sandbox':'player',clubId:g.teamId,owned:contextOf(g,0).owned,career:String(g.seed)},{season:y,from:`${y}-08-01`,to:`${y+1}-07-31`,cash:p.balance,day:g.day},(amount,label)=>officeEntry(ensureGameOffice(g),officePort(g),-amount,'모기업 배당',label));
 if(r)news(g,`모기업 배당 지급 · ${y} 시즌 · ${r.amount.toLocaleString('en-US')} ${r.currency}`);}
