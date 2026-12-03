import {injuryFor,selectionHealthy} from './injury-status';
import {absoluteDay} from './health';
import {nextClubCompetition,needsTournamentList,tournamentXI,tournamentPlayers,validateTournamentLineup} from './tournament-registration';
import {salaryBudget} from './afd-budget';
import {selectionScore,clubUnavailable} from './player-development';
import {tacticRoles} from './formations';
import {autoXI,FORMATIONS,role,mySquad,myTeam,roundDate,type Game,type Player} from './game';
export type Registration={players:string[];exempt:string[];trained:string[];clubTrained:string[]};
const NATIONS:Record<string,string[]>={eng:['ENG','SCO','WAL','NIR'],esp:['ESP'],ger:['GER'],ita:['ITA'],fra:['FRA'],por:['POR'],ned:['NED'],sco:['SCO','ENG','WAL','NIR'],bel:['BEL'],tur:['TUR'],bra:['BRA'],arg:['ARG'],jpn:['JPN'],ksa:['KSA'],mex:['MEX'],chn:['CHN'],rsa:['RSA'],egy:['EGY'],ind:['IND'],aus:['AUS','NZL'],kor:['KORS','KOR'],usa:['USA','CAN']};
export const EU=new Set(['ESP','FRA','GER','ITA','POR','NED','BEL','AUT','DEN','SWE','FIN','POL','CZE','SVK','SVN','CRO','ROM','BUL','GRE','HUN','IRL','CYP','MLT','LUX','LVA','LTU','EST','NOR','ISL','LIE','SUI']);
export function registrationRules(league:string){const code=league.replace('reserve:','').split('.')[0];const foreign:Record<string,number>={esp:3,fra:4,tur:14,arg:6,ksa:10,mex:9,chn:6,rsa:5,egy:5,ind:6,aus:5};const match:Record<string,number>={bra:9,arg:5,jpn:league==='jpn.2'?4:5,ksa:8,mex:7,chn:5,ind:4,kor:league==='kor.2'?4:5};return {code,squad:code==='aus'?26:['eng','esp','ita'].includes(code)?25:99,foreign:foreign[code]||99,match:match[code]||99,youth:code==='eng'?21:code==='ita'?22:0,trained:['eng','ita'].includes(code)};}
export function foreignPlayer(g:Game,p:Player,reg:Registration){const r=registrationRules(myTeam(g).league);if(reg.exempt.includes(p.id)||NATIONS[r.code]?.includes(p.nation))return false;if(['esp','fra'].includes(r.code)&&EU.has(p.nation))return false;if(r.code==='jpn'&&['THA','VIE','MYA','CAM','SIN','IDN','MAS'].includes(p.nation))return false;return true;}
export function autoRegistration(g:Game):Registration{const ps=mySquad(g),r=registrationRules(myTeam(g).league),reg:Registration={players:[],exempt:[],trained:ps.filter(p=>NATIONS[r.code]?.includes(p.nation)).map(p=>p.id),clubTrained:[]};const matchDate=roundDate(g),healthy=ps.filter(p=>selectionHealthy(g,p)&&!clubUnavailable(g,p,matchDate)),starters=autoXI(healthy,g.tactics.formation),keeper=starters.find(id=>ps.find(p=>p.id===id)?.pos==='GK'),ordered=[...ps].sort((a,b)=>Number(healthy.includes(b))-Number(healthy.includes(a))||Number(b.id===keeper)-Number(a.id===keeper)||Number(starters.includes(b.id))-Number(starters.includes(a.id))||b.rating-a.rating);let f=0,senior=0,nontrained=0,foreignSenior=0;for(const p of ordered){const youth=r.youth&&p.age<r.youth,foreign=foreignPlayer(g,p,reg);if(r.code==='tur'&&foreign&&!turkishYouth(g,p)&&foreignSenior>=10)continue;if(!youth&&(senior>=r.squad||foreign&&f>=r.foreign||r.trained&&!reg.trained.includes(p.id)&&nontrained>=17))continue;reg.players.push(p.id);if(!youth){senior++;if(foreign){f++;if(!turkishYouth(g,p))foreignSenior++;}if(!reg.trained.includes(p.id))nontrained++;}}return reg;}
export function registrationOf(g:Game){const old=g.registrations?.[g.teamId];if(!old)return autoRegistration(g);const ids=new Set(mySquad(g).map(p=>p.id));return {...old,players:old.players.filter(id=>ids.has(id))};}
export function eligibleXI(g:Game,formation=g.tactics.formation){
 const cup=nextClubCompetition(g);
 if(needsTournamentList(cup))return tournamentXI(g,cup!,formation);
 const squad=mySquad(g);
 if(g.teamId.startsWith('NT:'))return autoXI(squad,formation,undefined,g);
 const reg=registrationOf(g),rules=registrationRules(myTeam(g).league),matchDate=roundDate(g);
 const allowed=new Set(reg.players),available=squad.filter(p=>allowed.has(p.id)&&selectionHealthy(g,p)&&!clubUnavailable(g,p,matchDate));
 const used=new Set<string>(),lineup:string[]=[];
 let foreign=0;
 for(const pos of formation===g.tactics.formation?tacticRoles(g.tactics):FORMATIONS[formation]){
  let best:Player|undefined,high=-Infinity;
  const keeper=role(pos)==='GK';
  for(const p of available){
   if(used.has(p.id)||(role(p.pos)==='GK')!==keeper||foreign>=rules.match&&foreignPlayer(g,p,reg))continue;
   const score=selectionScore(p,pos);
   if(score>high){best=p;high=score;}
  }
  if(best){used.add(best.id);lineup.push(best.id);if(foreignPlayer(g,best,reg))foreign++;}
 }
 return lineup;
}
// A short injury during a preparation checkpoint does not displace a starter due back before kickoff.
export function healthyByMatch(g:Game,p:Player,matchDate:string){
 const injury=injuryFor(g,p);
 return !injury||g.day<matchDate&&injury.until<=absoluteDay(matchDate);
}
// Fill only places a calendar event took away. Unchanged starters keep their exact slots.
export function coverClubAbsences(g:Game,previouslyHealthy:Set<string>|undefined,matchDate:string):Game{
 if(!previouslyHealthy)return g;
 const squad=mySquad(g),byId=new Map(squad.map(p=>[p.id,p]));
 const lineup=g.tactics.lineup,absent=new Set(lineup.filter(id=>{
  const p=byId.get(id);
  return p&&(previouslyHealthy.has(id)&&!healthyByMatch(g,p,matchDate)||clubUnavailable(g,p,matchDate));
 }));
 if(!absent.size)return g;
 const cup=g.world?nextClubCompetition(g):undefined,domestic=!needsTournamentList(cup),reg=registrationOf(g);
 const allowed=domestic?new Set(reg.players):new Set(tournamentPlayers(g,cup!,g.teamId).map(p=>p.id));
 const pool=squad.filter(p=>allowed.has(p.id)&&selectionHealthy(g,p)&&!clubUnavailable(g,p,matchDate));
 const used=new Set(lineup.filter(id=>!absent.has(id))),roles=tacticRoles(g.tactics);
 const limit=domestic?registrationRules(myTeam(g).league).match:Infinity;
 let foreign=0;
 for(const id of used){const p=byId.get(id);if(p&&domestic&&foreignPlayer(g,p,reg))foreign++;}
 const next=[...lineup];
 for(let i=0;i<next.length;i++){
  if(!absent.has(next[i]))continue;
  const candidates=pool.filter(p=>!used.has(p.id)&&(foreign<limit||!foreignPlayer(g,p,reg)));
  const id=autoXI(candidates,g.tactics.formation,[roles[i]])[0];
  if(!id)return g;
  next[i]=id;used.add(id);
  if(domestic&&foreignPlayer(g,byId.get(id)!,reg))foreign++;
 }
 return {...g,tactics:{...g.tactics,lineup:next}};
}
export function validateRegistration(g:Game,reg:Registration){const r=registrationRules(myTeam(g).league),ps=mySquad(g).filter(p=>reg.players.includes(p.id)),senior=ps.filter(p=>!r.youth||p.age>=r.youth);if(senior.length>r.squad)throw Error(`성인 등록 한도 ${r.squad}명입니다.`);if(senior.filter(p=>foreignPlayer(g,p,reg)).length>r.foreign)throw Error(`외국인 등록 한도 ${r.foreign}명입니다.`);if(r.code==='tur'&&ps.filter(p=>foreignPlayer(g,p,reg)&&!turkishYouth(g,p)).length>10)throw Error('튀르키예 외국인 14명 중 성인 자유 슬롯은 10명입니다. 나머지는 23세 이하여야 합니다.');if(r.trained&&senior.filter(p=>!reg.trained.includes(p.id)&&!reg.clubTrained.includes(p.id)).length>17)throw Error('비홈그로운 성인은 최대 17명입니다.');}
export function validateLineup(g:Game,ids=g.tactics.lineup){const cup=nextClubCompetition(g);if(needsTournamentList(cup)){validateTournamentLineup(g,cup!,ids);return;}if(g.teamId.startsWith('NT:'))return;if(myTeam(g).league==='usa.1'&&!g.career?.sandbox&&!salaryBudget(g).valid)throw Error('AFD 급여 예산 또는 DP 등록을 확인하세요.');const reg=registrationOf(g),r=registrationRules(myTeam(g).league);validateRegistration(g,reg);if(ids.some(id=>!reg.players.includes(id)))throw Error('등록 명단에 없는 선수가 있습니다. 선수단의 리그 등록을 확인하세요.');if(ids.filter(id=>foreignPlayer(g,g.players.find(p=>p.id===id)!,reg)).length>r.match)throw Error(`외국인 출전 한도 ${r.match}명입니다.`);}
export function validateSub(g:Game,out:string,into:string){const m=g.match!;if(m.bench&&!m.bench.includes(into))throw Error('경기 엔트리에 포함된 후보만 투입할 수 있습니다.');const limit=m.minute>90?6:5,windows=[...(m.subWindows||[])];if(m.subs>=limit)throw Error(`교체 한도 ${limit}명입니다.`);if(m.minute!==45&&!windows.includes(m.minute)&&windows.length>=(m.minute>90?4:3))throw Error('교체 기회를 모두 사용했습니다.');const xi=(m.home===g.teamId?m.homeXI:m.awayXI).map(id=>id===out?into:id);validateLineup(g,xi);if(!g.teamId.startsWith('NT:')&&!needsTournamentList(nextClubCompetition(g))){const reg=registrationOf(g),rules=registrationRules(myTeam(g).league);if(['kor','jpn','chn','bra'].includes(rules.code)){const used=[...new Set([...xi,...m.off.filter(id=>g.players.some(p=>p.id===id&&p.teamId===g.teamId)),out])];if(used.filter(id=>foreignPlayer(g,g.players.find(p=>p.id===id)!,reg)).length>rules.match)throw Error('교체된 선수를 포함한 외국인 출전 한도를 초과합니다.');}if(myTeam(g).league==='kor.2'){const used=[...new Set([...xi,...m.off.filter(id=>g.players.some(p=>p.id===id&&p.teamId===g.teamId)),out])],youth=used.filter(id=>isU22(g,g.players.find(p=>p.id===id)!)).length,starters=(m.startingXI||g.matchCheckpoint?.initial[m.home===g.teamId?'homeXI':'awayXI']||g.tactics.lineup).filter(id=>isU22(g,g.players.find(p=>p.id===id)!)).length,max=starters>=2||starters>=1&&youth>=2?5:starters===1||youth>=2?4:3;if(m.subs>=max)throw Error('K디비전 2 U22 출전 수에 따른 교체 한도입니다.');}}
return m.minute===45||windows.includes(m.minute)?windows:[...windows,m.minute];}

export function isU22(g:Game,p:Player){return p?.dob&&/^\d{4}-/.test(p.dob)?Number(g.day.slice(0,4))-Number(p.dob.slice(0,4))<=22:p?.age<=22;}
export function matchdayBench(g:Game,xi=g.tactics.lineup){const cup=nextClubCompetition(g),r=registrationRules(myTeam(g).league),reg=registrationOf(g),domestic=!needsTournamentList(cup)&&!g.teamId.startsWith('NT:'),entryLimit=domestic&&r.code==='kor'?20:23;let foreign=xi.filter(id=>foreignPlayer(g,g.players.find(p=>p.id===id)!,reg)).length;const entryForeign=domestic&&['kor','jpn'].includes(r.code),roster=needsTournamentList(cup)?tournamentPlayers(g,cup!,g.teamId):mySquad(g);const matchDate=roundDate(g),candidates=roster.filter(p=>!xi.includes(p.id)&&selectionHealthy(g,p)&&!clubUnavailable(g,p,matchDate)&&(!domestic||reg.players.includes(p.id))).sort((a,b)=>(domestic&&r.code==='kor'?Number(isU22(g,b))-Number(isU22(g,a)):0)||Number(b.pos==='GK')-Number(a.pos==='GK')||selectionScore(b,b.pos)-selectionScore(a,a.pos));const bench:string[]=[];for(const p of candidates){if(entryForeign&&foreignPlayer(g,p,reg)&&foreign>=r.match)continue;if(bench.length>=entryLimit-11)break;bench.push(p.id);if(foreignPlayer(g,p,reg))foreign++;}if(domestic&&myTeam(g).league==='kor.1'){const youth=[...xi,...bench].filter(id=>isU22(g,g.players.find(p=>p.id===id)!)).length;return bench.slice(0,7+Math.min(2,youth));}return bench;}

export function turkishYouth(g:Game,p:Player){return p.dob?Number(p.dob.slice(0,4))>=Number(g.day.slice(0,4))-(g.day.slice(5,7)<'07'?1:0)-23:p.age<=23;}

/** Keep vacant positions explicit instead of retaining an injured XI when depth is exhausted. */
export function selectionSlots(g:Game,ids:string[]){
 const pool=ids.map(id=>g.players.find(p=>p.id===id)).filter((p):p is Player=>!!p&&selectionHealthy(g,p));
 const keeper=pool.find(p=>role(p.pos)==='GK'),field=pool.filter(p=>role(p.pos)!=='GK');
 return [keeper?.id||'',...Array.from({length:10},(_,i)=>field[i]?.id||'')];
}
