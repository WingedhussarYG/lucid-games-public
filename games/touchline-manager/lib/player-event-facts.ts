import type {Game} from './game';
import {nationName} from './career';
import {retirementFact,callupFact,type PlayerEventFact} from './player-event';
export function playerEventFacts(g:Game):PlayerEventFact[]{
 const retired=(g.lifecycle?.retired||[]).filter(p=>p.year>=g.year-1);
 const notes=(g.managerFeatures?.callupHistory||[]).filter(n=>n.date>=String(g.year-1));
 return [...retired.map(p=>retirementFact(p.day||p.year+'-07-01',p.team||'FREE',p.id,p.name)),...notes.map(n=>
  callupFact(n.date,n.club,n.country,n.window,n.id,n.name,nationName(n.country.slice(3))))];
}
export function rememberCallups(g:Game,key:string,old:string[],ids:string[]){
 const f=g.managerFeatures,selection=f?.national[key];
 if(!f||!selection)return;
 const prior=new Set(old),added=ids.filter(id=>!prior.has(id));
 const notes=f.callupHistory??=[];
 for(const id of added){
  const p=g.players.find(x=>x.id===id);
  if(p&&!notes.some(n=>n.window===selection.window&&n.country===key&&n.id===id))
   notes.push({id,name:p.name,club:p.teamId,country:key,date:g.day,window:selection.window});
 }
 if(notes.length>500)notes.splice(0,notes.length-500);
}
