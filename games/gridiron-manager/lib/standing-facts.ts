import type {Game,Team,Fixture} from './football-types';
import {rankTeams} from './football-season';
import {standingFact,tableFacts,versus,type StandingFact} from './standing-math';

export function standingFacts(g:Game,teamId?:string):StandingFact[] {
  const facts:StandingFact[]=[];
  const teams=new Map(g.teams.map(t=>[t.id,t]));
  const name=(id:string)=>teams.get(id)?.name||id;
  for(const league of ['AGL','CFB'] as const) {
    const members=g.teams.filter(t=>t.league===league && t.playable);
    if(teamId&&!members.some(t=>t.id===teamId)) continue;
    const fixtures=g.fixtures.filter(f=>f.league===league);
    const reg=fixtures.filter(f=>f.stage==='regular');
    function group(label:string,groupTeams:Team[],matches:Fixture[],first:boolean,last:boolean,confOnly=false) {
      if(teamId&&!groupTeams.some(t=>t.id===teamId)) return;
      const events=matches.map(f=>versus(f.date,f.home,f.away,f.done?f.score:undefined,1,.5));
      facts.push(...tableFacts({season:g.year,id:label,label,ids:groupTeams.map(t=>t.id),events,name,percentage:true,
        only:teamId,award:first?'regular':'none',last,order:()=>rankTeams(g,groupTeams,confOnly).map(t=>t.id)}));
    }
    for(const conf of new Set(members.map(t=>t.conference))) {
      const groupTeams=members.filter(t=>t.conference===conf);
      if(league==='AGL'){
        for(const div of new Set(groupTeams.map(t=>t.division)))
          group(conf+' '+div,groupTeams.filter(t=>t.division===div),reg,true,true);
      }else if(conf!=='Independent'){
        // In-conference record alone chooses the participants in the CFB title game.
        const inConference=reg.filter(f=>f.conferenceGame!==false&&teams.get(f.home)?.conference===conf&&teams.get(f.away)?.conference===conf);
        if(conf==='Sun Coast'){
          for(const div of new Set(groupTeams.map(t=>t.division)))
            group(conf+' '+div,groupTeams.filter(t=>t.division===div),inConference,true,true,true);
        } else group(conf,groupTeams,inConference,true,true,true);
      }
    }
    if(league==='AGL') group('AGL',members,reg,false,true);
    // The CFB national poll includes strength of schedule plus scores and
    // capped margin; a win percentage is not the playoff committee ranking.
    for(const f of fixtures.filter(f=>f.done&&f.winner&&['conference','crownbowl','cfp4'].includes(f.stage))){
      if(teamId&&f.winner!==teamId) continue;
      const title=f.stage==='crownbowl'?'Crown Bowl':f.stage==='cfp4'?'College Championship Playoff':(teams.get(f.winner!)?.conference||'CFB');
      facts.push(standingFact('trophy','playoff',g.year,league+':'+f.stage+':'+title,title,f.winner!,name(f.winner!),f.date,1));
    }
  }
  return facts;
}
