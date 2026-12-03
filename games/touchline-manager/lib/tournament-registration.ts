import {selectionHealthy} from './injury-status';
import {z} from 'zod';
import {type Game,type Player,autoXI,FORMATIONS} from './game';
import type {Competition} from './world-types';
import {cupRule} from './cup-rules';
import {associationOf} from './competition-policy';
import {selectionScore,clubUnavailable} from './player-development';
import {tacticRoles} from './formations';
const id=z.string().max(100),ids=z.array(id).max(100);
export const tournamentListSchema=z.object({competition:id,season:z.number(),team:id,listA:ids,listB:ids,baseline:ids,additions:ids,period:id,submitted:z.string(),locked:z.boolean()});
export type TournamentList=z.infer<typeof tournamentListSchema>;
const add=(d:string,n:number)=>new Date(Date.parse(d)+n*86400000).toISOString().slice(0,10);
export const tournamentTarget=(c:Competition)=>c.qualification?.target||c.id;
export const needsTournamentList=(c?:Competition)=>!!c&&c.phase!=='qualification-wait'&&!(c.qualification&&c.complete)&&c.category==='club'&&!!cupRule(tournamentTarget(c));
export const tournamentListKey=(c:Competition,team:string)=>`${tournamentTarget(c)}:${c.season}:${team}`;
export function nextClubCompetition(g:Game){const f=Object.values(g.schedules).flat(2).filter(f=>f.hg===null&&(f.h===g.teamId||f.a===g.teamId)).sort((a,b)=>a.date!.localeCompare(b.date!))[0];return f?.competition?g.world?.competitions[f.competition]:undefined;}
export function trainingEligibility(g:Game,p:Player,c:Competition){
 const history=g.world?.tenure?.[p.id],elapsed=history?.club===p.teamId?Math.max(0,(Date.parse(g.day)-Date.parse(history.from))/31557600000):0;
 const youthYears=Math.max(0,Math.min(21,p.age)-Math.max(15,p.age-elapsed));const club=youthYears>=3;
 const country=associationOf(g.teams.find(t=>t.id===p.teamId)).toUpperCase();
 const local=p.nation===country||country==='KOR'&&p.nation==='KORS'||country==='ENG'&&['SCO','WAL','NIR'].includes(p.nation);
 return {club,association:club||local,b:!!p.dob&&p.dob.slice(0,10)>=`${c.season-21}-01-01`&&elapsed>=2,estimated:!club&&local};
}
export function tournamentWindow(g:Game,c:Competition){
 const target=tournamentTarget(c),eufc=target.startsWith('eufc.'),fs=(g.schedules[c.id]||[]).flat();
 if(c.qualification){const first=fs.filter(f=>f.phase===c.phase).sort((a,b)=>a.date!.localeCompare(b.date!))[0];return {period:c.phase,deadline:add(first?.date||c.start,-1),normalDeadline:add(first?.date||c.start,-7),limit:2,label:'예선 라운드 등록'};}
 const main=fs.filter(f=>['league','groups'].includes(f.phase||''));const knockout=main.length>0&&main.every(f=>f.hg!==null);
 if(knockout){const next=fs.find(f=>f.hg===null);return {period:'knockout',deadline:eufc?`${c.season+1}-02-04`:add(next?.date||c.end,-1),limit:3,label:'본선 이후 추가 등록'};}
 return {period:'main',deadline:eufc?`${c.season}-09-02`:add(c.start,-1),limit:0,label:'본선 등록'};
}
export function autoTournamentList(g:Game,c:Competition,team=g.teamId,preferred:string[]=[]):TournamentList{
 const roster=g.players.filter(p=>p.teamId===team),eufc=tournamentTarget(c).startsWith('eufc.'),prior=new Set(preferred);
 const available=(p:Player)=>selectionHealthy(g,p)&&!clubUnavailable(g,p,g.day);
 const rank=(a:Player,b:Player)=>Number(available(b))-Number(available(a))||Number(prior.has(b.id))-Number(prior.has(a.id))||selectionScore(b,b.pos)-selectionScore(a,a.pos)||a.id.localeCompare(b.id);
 // Reserve two A-list goalkeeper slots, then outfield depth. Extra keepers must
 // never crowd ten outfield players out of a small/homegrown-limited squad.
 const keepers=new Set(roster.filter(p=>p.pos==='GK').sort(rank).slice(0,2).map(p=>p.id));
 const priority=(p:Player)=>keepers.has(p.id)?2:p.pos==='GK'?0:1;
 const ordered=[...roster].sort((a,b)=>priority(b)-priority(a)||rank(a,b));
 const listA:string[]=[],listB:string[]=[];let general=0,association=0,club=0;
 for(const p of ordered){const e=trainingEligibility(g,p,c);if(eufc&&e.b&&!(p.pos==='GK'&&listA.filter(id=>roster.find(x=>x.id===id)?.pos==='GK').length<2)){listB.push(p.id);continue;}if(listA.length>= (eufc?25:30))continue;if(eufc){if(e.club&&club<4)club++;else if(e.association&&association<4)association++;else if(general<17)general++;else continue;}listA.push(p.id);}
 return {competition:tournamentTarget(c),season:c.season,team,listA,listB,baseline:[...listA],additions:[],period:tournamentWindow(g,c).period,submitted:g.day,locked:false};
}
export function tournamentList(g:Game,c:Competition,team=g.teamId){return g.world?.tournamentLists?.[tournamentListKey(c,team)]||autoTournamentList(g,c,team);}
export function ensureTournamentLists(g:Game,date=g.day){
 if(!g.world)return g;g.world.tenure||={};
 for(const p of g.players.filter(p=>p.teamId===g.teamId)){const old=g.world.tenure[p.id];if(!old||old.club!==p.teamId)g.world.tenure[p.id]={club:p.teamId,from:date,association:associationOf(g.teams.find(t=>t.id===p.teamId))};}
 const lists=g.world.tournamentLists||={};for(const c of Object.values(g.world.competitions))if(needsTournamentList(c)&&c.teams.includes(g.teamId)){
  const key=tournamentListKey(c,g.teamId),window=tournamentWindow(g,c);const list=lists[key]||autoTournamentList(g,c);lists[key]=list;const owned=new Set(g.players.filter(p=>p.teamId===g.teamId).map(p=>p.id));list.listA=list.listA.filter(id=>owned.has(id));list.listB=list.listB.filter(id=>owned.has(id));
  if(list.period!==window.period){list.period=window.period;list.baseline=[...list.listA];list.additions=[];list.locked=false;}
  if(date>(window.normalDeadline||window.deadline)&&!list.locked){list.baseline=[...list.listA];list.locked=true;}
 }
 for(const key of Object.keys(lists))if(lists[key].season<Number(date.slice(0,4))-2)delete lists[key];return g;
}
export function validateTournamentList(g:Game,c:Competition,list:TournamentList){
 const all=[...list.listA,...list.listB],roster=g.players.filter(p=>p.teamId===list.team),players=new Map(roster.map(p=>[p.id,p]));
 if(new Set(all).size!==all.length||all.some(id=>!players.has(id)))throw Error('중복 선수 또는 현재 소속이 아닌 선수가 있습니다.');
 const eufc=tournamentTarget(c).startsWith('eufc.');if(list.listA.length>(eufc?25:30))throw Error(`대회 A명단은 최대 ${eufc?25:30}명입니다.`);
 if(eufc){const a=list.listA.map(id=>trainingEligibility(g,players.get(id)!,c)),club=a.filter(e=>e.club).length,association=a.filter(e=>e.association&&!e.club).length;
  if(list.listA.length>17+Math.min(4,club)+Math.min(4,association+Math.max(0,club-4)))throw Error('EUFC A명단: 일반 17명 + 협회 양성 4명 + 구단 양성 4명. 부족한 양성 자리는 비워야 합니다.');
  if(list.listB.some(id=>!trainingEligibility(g,players.get(id)!,c).b))throw Error('B명단은 연령 기준과 이 구단에서 관측된 2년 재적을 충족해야 합니다.');
 }else if(list.listB.length)throw Error('이 대회는 별도 B명단을 사용하지 않습니다.');
 const goalkeepers=roster.filter(p=>p.pos==='GK').length;if(list.listA.filter(id=>players.get(id)?.pos==='GK').length<Math.min(2,goalkeepers))throw Error('A명단에 골키퍼 2명을 포함하세요. 보유 선수가 부족하면 보유 인원까지만 적용합니다.');
 if(all.length<11)throw Error('대회 선수는 최소 11명을 등록하세요.');
}
export function submitTournamentList(game:Game,competition:string,listA:string[],listB:string[]){
 if(game.match||game.career?.national?.match)throw Error('진행 중인 경기를 먼저 마치세요.');if(game.career?.mode==='owner')throw Error('구단주 모드에서는 감독이 선수 등록을 담당합니다.');
 let g={...game,world:structuredClone(game.world!)};ensureTournamentLists(g);const c=g.world.competitions[competition];if(!needsTournamentList(c)||!c.teams.includes(g.teamId))throw Error('참가 중인 대회를 선택하세요.');
 const old=tournamentList(g,c),window=tournamentWindow(g,c),newIds=listA.filter(id=>!old.baseline.includes(id));
 const list={...old,listA,listB,submitted:g.day,additions:[...new Set([...old.additions,...newIds])]};
 if(g.day>window.deadline&&JSON.stringify(listA)!==JSON.stringify(old.listA))throw Error(`등록 마감: ${window.deadline}. 다음 등록 기간까지 A명단을 변경할 수 없습니다.`);
 if((window.period==='knockout'||c.qualification&&g.day>window.normalDeadline!)&&list.additions.length>window.limit)throw Error(`추가 등록은 누적 ${window.limit}명까지 가능합니다.`);
 if(c.qualification&&g.day<=window.normalDeadline!){list.baseline=[...listA];list.additions=[];}
 validateTournamentList(g,c,list);g.world.tournamentLists![tournamentListKey(c,g.teamId)]=list;return g;
}
export function tournamentPlayers(g:Game,c:Competition,team=g.teamId){const list=tournamentList(g,c,team),ids=new Set([...list.listA,...list.listB]);return g.players.filter(p=>p.teamId===team&&ids.has(p.id));}
export function tournamentXI(g:Game,c:Competition,formation=g.tactics.formation){const roster=tournamentPlayers(g,c).filter(p=>selectionHealthy(g,p)&&!clubUnavailable(g,p,g.day));return autoXI(roster,formation,formation===g.tactics.formation?tacticRoles(g.tactics):FORMATIONS[formation]);}
export function validateTournamentLineup(g:Game,c:Competition,ids:string[]){const list=tournamentList(g,c),owned=new Set(g.players.filter(p=>p.teamId===g.teamId).map(p=>p.id));validateTournamentList(g,c,{...list,listA:list.listA.filter(id=>owned.has(id)),listB:list.listB.filter(id=>owned.has(id))});const allowed=new Set(tournamentPlayers(g,c).map(p=>p.id));if(ids.some(id=>!allowed.has(id)))throw Error(`${c.name} 등록 명단에 없는 선수가 있습니다. 리그 센터의 대회별 등록을 확인하세요.`);}
