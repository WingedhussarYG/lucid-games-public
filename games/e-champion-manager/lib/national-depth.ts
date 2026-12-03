import {selectionHealthy} from './injury-status';
import {mirrorHealth} from './health-adapter';
import {club} from './catalog';
import type {GameState,Player} from './types';
import {ROLES} from './heroes';

/** AI national teams must field every role even after an injury or old-save loss. */
export function ensureNationalMatchDepth(s:GameState,team:string){
 const national=team.startsWith('national:');for(const p of s.players)if(national?p.nationality===team.slice(9):p.team===team)mirrorHealth(s,p);
 const nationality=national?team.slice(9):(club(team)?.nation||'KOR'),pool=s.players.filter(p=>(national?p.nationality===nationality:p.team===team)&&selectionHealthy(s,p)&&(p.availableDay||0)<=s.day);
 const ids=new Set(s.players.map(p=>p.id));
 for(const role of ROLES){
  const existing=pool.filter(p=>p.role===role).sort((a,b)=>b.rating-a.rating)[0],selection=s.managerFeatures?.national[team];
  const needsNative=!national&&!pool.some(p=>p.role===role&&p.native)&&ROLES.filter(r=>pool.some(p=>p.role===r)&&!pool.some(p=>p.role===r&&p.native)).length>2;
  if(existing&&!needsNative){if(selection&&!pool.some(p=>p.role===role&&selection.confirmed.includes(p.id))){const removed=selection.confirmed.find(id=>s.players.some(p=>p.id===id&&p.role===role));if(removed){selection.confirmed=selection.confirmed.filter(id=>id!==removed);selection.draft=selection.draft.filter(id=>id!==removed);}selection.confirmed.push(existing.id);selection.draft.push(existing.id);if(!selection.pool.includes(existing.id))selection.pool.push(existing.id);}continue;}
  let index=1;while(ids.has(`medicalreserve:${team}:${s.year}:${role}:${index}`))index++;
  const id=`medicalreserve:${team}:${s.year}:${role}:${index}`,name=`${nationality} Academy ${role} ${index}`;
  const p:Player={id,name,handle:name,team,role,nationality,contractEnd:null,contractLabel:'',residency:nationality,homeRegion:'',status:'active',source:'Simulation reserve',registered:true,native:true,rating:45,skills:{laning:45,mechanics:45,teamfight:45,vision:45,macro:45,pool:45},stats:{games:0,wins:0,winRate:0,kda:0,dpm:0,cspm:0,vision:0,kp:0,gd15:0,champions:0,lastPlayed:null,source:'Simulation reserve'},confidence:'generated',fitness:100,form:75,morale:75,growth:0,injuredUntil:0,observedStarter:false,salary:0,buyout:0,fictional:true};
  s.players.push(p);pool.push(p);ids.add(id);if(selection){selection.confirmed.push(id);selection.draft.push(id);selection.pool.push(id);}
 }
}
