import type {Game,LeagueId} from './baseball-types';
import {standings} from './schedule';
import {standingFact,tableFacts,versus,type StandingFact} from './standing-math';

export function standingFacts(g: Game, teamId?: string): StandingFact[] {
  const facts: StandingFact[]=[];
  const names=new Map(g.teams.map(t=>[t.id,t.name]));
  const name=(id:string)=>names.get(id)||id;
  for(const league of ['GLB','KDL','JDL','TDL'] as LeagueId[]) {
    const teams=g.teams.filter(t=>t.league===league);
    if(teamId && !teams.some(t=>t.id===teamId)) continue;
    const regular=g.fixtures.filter(f=>f.league===league && f.stage==='정규시즌' && !f.tournament);
    function group(id:string,label:string,ids:string[],first:boolean,last:boolean,half?:1|2) {
      const games=half?regular.filter(f=>f.half===half):regular;
      const events=games.map(f=>versus(f.date,f.home,f.away,f.done?f.score:undefined,1,0,true));
      facts.push(...tableFacts({season:g.year,id,label,ids,events,name,only:teamId,percentage:true,last,
        award:first?'regular':'none',order:()=>standings(g,league,half?{half}:undefined).map(r=>r.team)}));
    }
    const all=teams.map(t=>t.id);
    if(league==='GLB'||league==='JDL') {
      for(const division of new Set(teams.map(t=>t.division))) {
        const ids=teams.filter(t=>t.division===division).map(t=>t.id);
        group(league+':'+division,league+' '+division,ids,true,true);
      }
      group(league,league,all,false,true);
    } else if(league==='TDL') {
      group(league+':H1',league+' H1',all,true,false,1);
      group(league+':H2',league+' H2',all,true,false,2);
      group(league,league,all,false,true);
    } else group(league,league,all,true,true);
    const playoff=g.playoffs.find(p=>p.league===league);
    if(!playoff?.champion || teamId && playoff.champion!==teamId) continue;
    const final=playoff.series.at(-1);
    const date=g.fixtures.filter(f=>f.done && f.series===final?.id).map(f=>f.date).sort().at(-1);
    if(final?.winner===playoff.champion && date)
      facts.push(standingFact('trophy','playoff',g.year,league+':final',final.label,final.winner,name(final.winner),date,1));
  }
  for(const t of g.tournaments) {
    if(t.date.slice(0,4)!==String(g.year)||t.format==='qualifier'||!t.champion||teamId&&t.champion!==teamId) continue;
    const final=g.fixtures.filter(f=>f.tournament===t.id&&f.done&&f.winner===t.champion).sort((a,b)=>a.date.localeCompare(b.date)).at(-1);
    if(final) facts.push({...standingFact('trophy','playoff',g.year,t.id,t.name,t.champion,name(t.champion),final.date,1),national:true});
  }
  return facts;
}
