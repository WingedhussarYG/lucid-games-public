import type {GameState} from './types';
import {nameOf} from './catalog';
import {table} from './engine';
import {standingFact,tableFacts,versus,type StandingFact} from './standing-math';

export function standingFacts(g:GameState,teamId?:string):StandingFact[] {
  const facts:StandingFact[]=[];
  const date=(day:number)=>new Date(Date.UTC(g.year,0,1+day)).toISOString().slice(0,10);
  for(const c of g.competitions){
    if(teamId&&!c.teams.includes(teamId)) continue;
    const fs=g.fixtures.filter(f=>f.comp===c.id);
    if(c.kind==='bracket'){
      if(c.finished && (c.meta?.finalOf||c.meta?.globalFinal) && c.ranking[0]){
        const winner=c.ranking[0];
        const final=fs.filter(f=>f.result?.winner===winner).sort((a,b)=>a.day-b.day).at(-1);
        if(final&&(!teamId||teamId===winner))
          facts.push({...standingFact('trophy','playoff',g.year,c.id,c.name,winner,nameOf(winner),date(final.day),1),national:!!c.meta?.national});
      }
      continue;
    }
    // Swiss opponents and remaining pairings are only drawn at the end of
    // each round. The Swiss stage is a qualification stage, never a title.
    if(c.kind==='swiss' || !(c.meta?.domestic||c.league==='ERX')) continue;
    const events=fs.map(f=>versus(date(f.day),f.home,f.away,f.result?.score,f.weight||1));
    const split=c.kind==='groups'&&c.groups?.length;
    const groups=split?c.groups!:[c.teams];
    for(const [i,ids] of groups.entries()){
      const group=String.fromCharCode(65+i);
      const label=c.name+(split?' · '+group:'');
      facts.push(...tableFacts({season:g.year,id:c.id+(split?':'+group:''),label,ids,events,
        name:nameOf,only:teamId,award:c.league==='ERX'?'league':'regular',last:true,
        order:()=>table(g,c).map(r=>r.team)}));
    }
  }
  return facts;
}
