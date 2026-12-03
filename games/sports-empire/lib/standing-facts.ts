import type {State} from './empire-game';
import {SANDBOX_CLUBS} from './empire-sandbox';
import {footballDate,footballDivision} from './football-rules';
import {footballStandings} from './football-season';
import {standingFact,tableFacts,versus,type StandingFact} from './standing-math';

export function standingFacts(g:State,teamId?:string):StandingFact[]{
  const facts:StandingFact[]=Object.values(g.portfolioSeasons||{}).flatMap(p=>p.facts.filter(f=>!teamId||f.teamId===teamId));
  const names=new Map([...SANDBOX_CLUBS,...g.clubs].map(c=>[c.id,c.name]));
  const name=(id:string)=>names.get(id)||id;
  for(const season of Object.values(g.football?.leagues||{})){
    if(!season) continue;
    const league=season.league,all=Object.keys(season.teams),cgl=league==='CGL';
    if(teamId&&!all.includes(teamId)) continue;
    const date=(week:number)=>footballDate((season.season-2026)*52+week);
    const events=season.fixtures.filter(f=>f.phase==='regular').map(f=>
      versus(date(f.week),f.home,f.away,f.result?[f.result.home.points,f.result.away.points]:undefined,cgl?2:4,cgl?1:2));
    const groups=cgl?[all.filter(id=>footballDivision(id)==='동부'),all.filter(id=>footballDivision(id)==='서부')]:[all];
    const order=()=>footballStandings(season).map(t=>t.id);
    for(const [i,ids] of groups.entries()){
      const label=league+(cgl?(i===0?' East':' West'):'');
      facts.push(...tableFacts({season:season.season,id:label,label,ids,events,name,only:teamId,
        award:'regular',last:!cgl,order}));
    }
    if(cgl) facts.push(...tableFacts({season:season.season,id:league,label:league,ids:all,events,name,only:teamId,
      award:'none',last:true,order}));
    const final=season.fixtures.find(m=>m.id.endsWith(':FINAL')&&m.result?.winner);
    if(final?.result?.winner && (!teamId||final.result.winner===teamId)){
      const winner=final.result.winner;
      facts.push(standingFact('trophy','playoff',season.season,league+':final',final.round,winner,name(winner),date(final.week),1));
    }
  }
  return facts;
}
