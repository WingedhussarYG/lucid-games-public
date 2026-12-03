import type {Game,Player,Team,Tournament} from './baseball-types';
import {DEFAULT_STRATEGY,NATIONS} from './rules';
import {personHash} from './people-policy';

export const NATIONAL_SQUADS=['SENIOR','U23','U18','U15','U12','WOMEN'] as const;
export type NationalSquad=typeof NATIONAL_SQUADS[number];
export const SQUAD_LABELS:Record<NationalSquad,string>={SENIOR:'성인 남자',U23:'U23',U18:'U18',U15:'U15',U12:'U12',WOMEN:'여자'};
export const squadTeamId=(nation:string,squad:NationalSquad='SENIOR')=>squad==='SENIOR'?'NAT_'+nation:`NAT_${squad}_${nation}`;
export const squadOfKind=(kind?:string):NationalSquad=>kind?.startsWith('WOMEN')?'WOMEN':(['U23','U18','U15','U12'] as const).find(s=>kind===s)||'SENIOR';
export function squadEligible(p:Player,squad:NationalSquad){
 if(squad==='WOMEN')return p.sex==='F'&&p.age>=16;
 if(p.sex==='F')return false;
 const [min,max]=squad==='U23'?[18,23]:squad==='U18'?[16,18]:squad==='U15'?[13,15]:squad==='U12'?[11,12]:[16,100];
 return p.age>=min&&p.age<=max;
}
export function ensureSquadTeam(g:Game,nation:string,squad:NationalSquad):Team{
 const id=squadTeamId(nation,squad),existing=g.teams.find(t=>t.id===id);if(existing)return existing;
 const name=NATIONS[nation]||nation,label=SQUAD_LABELS[squad];
 const team:Team={id,name:`${name} ${label} 국가대표`,short:squad==='SENIOR'?name:`${name} ${label}`,squad,league:'NAT',nation,division:label,color:'#679cc0',stadium:'국제대회 구장',budget:0,strength:55,manager:'대표팀 감독',training:'recovery',lineup:{order:[],positions:[],rotation:[],strategy:DEFAULT_STRATEGY()},facilities:{training:2,medical:2,scouting:2,stadium:2},staff:{manager:65,coach:60,scout:60}};
 g.teams.push(team);return team;
}
export function ensureTournamentTeams(g:Game,tours:Tournament[]){for(const tour of tours)for(const id of tour.teams){if(g.teams.some(t=>t.id===id))continue;const squad=tour.squad||'SENIOR';ensureSquadTeam(g,id.split('_').at(-1)!,squad);}}
const femaleNames:Record<string,[string[],string[]]>={KOR:[['김','이','박','최','정','강','윤','서'],['서연','수빈','지우','하은','민서','채원','유진','지민']],JPN:[['佐藤','鈴木','田中','渡辺','高橋','伊藤'],['葵','陽菜','結衣','美咲','七海','優花']],TPE:[['陳','林','王','張','黃','李'],['雅婷','怡君','佳蓉','雅雯','欣怡','佩珊']],CHN:[['王','李','张','刘','陈','杨'],['佳怡','雨桐','欣妍','雅静','子涵','晓彤']],OTHER:[['Maria','Anna','Sofia','Elena','Isabella','Camila','Emma','Olivia','Sarah','Laura'],['Garcia','Miller','Rivera','Martin','Santos','Wilson','Torres','Lopez']]};
export function setSquadPlayer(p:Player,squad:NationalSquad){
 if(squad==='WOMEN'){p.sex='F';const [family,given]=femaleNames[p.nation]||femaleNames.OTHER,h=personHash(p.id);p.name=family[h%family.length]+(['KOR','JPN','TPE','CHN'].includes(p.nation)?'':' ')+given[Math.floor(h/family.length)%given.length];p.age=18+h%15;p.internationalOnly=true;}
 else if(squad==='U12'||squad==='U15'||squad==='U18'){p.age=(squad==='U12'?11:squad==='U15'?13:16)+personHash(p.id)%(squad==='U12'?2:3);p.internationalOnly=true;}
 else p.age=squad==='U23'?18+personHash(p.id)%6:20+personHash(p.id)%10;
 p.service=0;p.salary=0;p.majorContract=false;p.contractAav=0;
}
// Age groups share an identity across seasons; a generated child is promoted
// into the next federation cohort instead of being deleted or becoming a
// professional free agent while still below draft age.
export function advanceDevelopmentCohorts(g:Game){
 for(const p of g.players){
  if(!p.internationalOnly||p.sex==='F')continue;
  const team=g.teams.find(t=>t.id===p.team),squad=team?.squad||'SENIOR';if(squadEligible(p,squad))continue;
  const next:NationalSquad=p.age<=15?'U15':p.age<=18?'U18':p.age<=23?'U23':'SENIOR';
  p.team=ensureSquadTeam(g,p.nation,next).id;p.contractEnd=Math.max(p.contractEnd,g.year+1);
  if(next==='SENIOR')p.internationalOnly=false;
 }
}
