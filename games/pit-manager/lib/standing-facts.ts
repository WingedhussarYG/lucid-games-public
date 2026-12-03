import type {Game} from './types';
import {addDays,driverRanking,teamRanking} from './common';
import {tableFacts,type StandingFact,type RankEvent} from './standing-math';

export function standingFacts(g:Game,teamId?:string):StandingFact[] {
  const constructors=teamRanking(g),drivers=driverRanking(g);
  const sessions=g.calendar.flatMap(round=>(['sprint','race'] as const)
    .filter(kind=>kind==='race'||round.sprint)
    .map(kind=>({kind,date:kind==='sprint'?addDays(round.date,-1):round.date,result:round.results[kind]})));
  const facts:StandingFact[]=[];
  for(const constructor of [true,false]){
    const rows=constructor?constructors:drivers,ids=rows.map(r=>r.id);
    const names=new Map(rows.map(r=>[r.id,r.name]));
    const events:RankEvent[]=sessions.map(s=>{
      const points=new Map<string,number>();
      for(const result of s.result||[]) {
        const id=constructor?result.team:result.driver;
        points.set(id,(points.get(id)||0)+result.points);
      }
      return {date:s.date,entrants:ids,max:constructor?(s.kind==='race'?43:15):(s.kind==='race'?25:8),
        earned:s.result?.length?ids.map(id=>points.get(id)||0):undefined};
    });
    const earned=tableFacts({season:g.year,id:constructor?'constructors':'drivers',
      label:constructor?'컨스트럭터 챔피언십':'드라이버 챔피언십',ids,events,
      name:id=>names.get(id)||id,award:constructor?'constructor':'driver',order:()=>ids,
      // A newly substituted driver can still enter the table with zero points.
      last:constructor||g.calendar.every(r=>r.done)});
    for(const fact of earned){
      if(!constructor){
        fact.participantId=fact.teamId;
        const id=fact.participantId;
        const lastTeam=sessions.filter(s=>s.date<=fact.date).flatMap(s=>s.result||[]).filter(r=>r.driver===id).at(-1)?.team;
        fact.teamId=lastTeam||g.drivers.find(d=>d.id===id)?.team||id;
        if(fact.kind==='bottom') fact.date=sessions.filter(s=>s.result?.length).at(-1)?.date||fact.date;
      }
      if(!teamId||teamId===fact.teamId) facts.push(fact);
    }
  }
  return facts;
}
