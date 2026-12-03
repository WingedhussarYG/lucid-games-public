import {standings,teamName,leagueName,type Game,type Fixture} from './game';
import {ruleFor} from './competition-rules';
import type {Competition} from './world-types';
import {standingFact,tableFacts,versus,type StandingFact} from './standing-math';

const played=(f:Fixture)=>f.hg!==null&&f.ag!==null;
const lastDate=(fs:Fixture[])=>fs.filter(played).map(f=>f.date||'').sort().at(-1)||'';

function drops(g:Game,c:Competition){
  if(!g.world||c.category||c.parent||c.id.startsWith('bra.camp.')||c.format==='argentina') return 0;
  const lower=c.id.endsWith('.1')&&g.world.competitions[c.id.replace(/\.1$/,'.2')];
  if(!lower && !g.world.pools[c.id]?.some(b=>!c.teams.includes(b.team.id))) return 0;
  if(c.id==='kor.1') return c.season===2026?0:3;
  if(c.id==='egy.1') return c.season===2026?4:3;
  if(c.id==='ind.1') return c.season===2026?0:1;
  return ruleFor(c.id).down;
}

export function standingFacts(g:Game,teamId?:string):StandingFact[] {
  const facts:StandingFact[]=[];
  const names=new Map(g.teams.map(t=>[t.id,teamName(t)]));
  const name=(id:string)=>names.get(id)||id;
  const mapped=(fs:Fixture[])=>fs.map(f=>versus(f.date!,f.h,f.a,played(f)?[f.hg!,f.ag!]:undefined,3,1));
  for(const [id,rounds] of Object.entries(g.schedules)){
    const c=g.world?.competitions[id],league=g.leagues.find(l=>l.id===id);
    const teams=c?.teams||league?.teams.map(t=>t.id)||[];
    if(!teams.length||teamId&&!teams.includes(teamId)) continue;
    const season=c?.season??g.year,label=c?.name||leagueName(league);
    // Saves from the original round-based career predate fixture dates.
    const all=rounds.flatMap((round,i)=>round.map(f=>f.date?f:{...f,date:new Date(Date.UTC(season,7,8+i*4)).toISOString().slice(0,10)}));
    const counting=all.filter(f=>f.counts!==false&&!f.stage);
    const terminal=(winner:string,phaseFixtures:Fixture[],compId:string,compLabel:string,national=false)=>{
      const date=lastDate(phaseFixtures);
      if(!date||teamId&&teamId!==winner) return;
      facts.push({...standingFact('trophy','playoff',season,compId,compLabel,winner,name(winner),date,1),national});
    };
    const ranking=()=>standings(g,id).map(r=>r.team.id);
    if(!c) {
      const rel=league?.tier===1&&g.leagues.some(l=>l.id===id.split('.')[0]+'.2')&&!['usa','mex','arg'].includes(id.split('.')[0])?3:0;
      facts.push(...tableFacts({season,id,label,ids:teams,events:mapped(counting),name,only:teamId,
        award:id==='usa.1'?'regular':'league',down:rel,order:ranking}));
      if(id==='usa.1'&&g.afd?.champion) terminal(g.afd.champion,all.filter(f=>f.stage==='cup'),id+':final','AFD Cup');
      continue;
    }
    const finals=all.filter(f=>f.phase==='final'||f.stage==='cup');
    if(c.category || id.startsWith('bra.camp.') || ['argentina','mexico','sprint'].includes(c.format)) {
      if(c.id==='arg.1'){
        // Both short tournaments contribute to Argentina's annual points table
        // and three-year average. Reserve one entire return competition while
        // the second short tournament has yet to be generated.
        const pending=c.special==='apertura'?(counting.filter(f=>f.h===teams[0]||f.a===teams[0]).length):0;
        const events=mapped(counting);
        const prior=(club:string)=>{
          const seasons=(g.world!.averages[club]||[]).filter(x=>x.year>=season-2&&x.year<season);
          return {points:seasons.reduce((n,x)=>n+x.points,0),games:seasons.reduce((n,x)=>n+x.played,0)};
        };
        const annual={season,id:id+':annual',label,ids:teams,events,name,only:teamId,pending:pending*3,pendingGames:pending};
        facts.push(...tableFacts({...annual,award:'regular',down:1}));
        for(const f of tableFacts({...annual,award:'none',down:1,percentage:true,prior}))
          facts.push({...f,id:[season,id+':annual','relegation',f.teamId].join(':')});
      }
      if(c.format==='argentina'||c.format==='mexico'){
        // The first title is archived and c.champion is reset before Clausura.
        for(const f of finals.filter(f=>f.decider&&played(f)&&f.winner)){
          const split=f.tie?.includes(':apertura:')?'apertura':'clausura';
          terminal(f.winner!,[f],id+':'+split,label+(split==='apertura'?' Apertura':' Clausura'));
        }
      }else if(c.champion && !c.qualification && finals.length) terminal(c.champion,finals,id,label,c.category==='national');
    }else {
      const events=mapped(counting),split=c.format==='split'||c.format==='egypt';
      const postseason=c.format==='australia'||c.format==='afd';
      const title=postseason?'regular':'league';
      const down=drops(g,c);
      const base={season,id,label,events,ids:teams,name,only:teamId,order:ranking,
        allowFirstTie:id!=='ita.1',allowDropTie:id!=='ita.1'};
      if(split){
        const before=counting.filter(f=>f.phase==='regular');
        const after=counting.filter(f=>f.phase==='split');
        const size=c.format==='egypt'?6:Math.floor(teams.length/2);
        const roundsLeft=(n:number)=>(n-1)*(c.format==='split'&&teams.length===14?2:1);
        // Before groups are known, an entrant may still land in the longer group.
        const pending=3*Math.max(roundsLeft(size),roundsLeft(teams.length-size));
        facts.push(...tableFacts({...base,events:mapped(before),pending,award:title,down}));
        if(after.length&&c.groups.length===2){
          const notBefore=lastDate(before);
          facts.push(...tableFacts({...base,ids:c.groups[0],notBefore,award:title}));
          facts.push(...tableFacts({...base,ids:c.groups[1],notBefore,award:'none',down}));
        }
      }else{
        facts.push(...tableFacts({...base,award:title,down}));
      }
      if(postseason&&c.champion&&finals.length) terminal(c.champion,finals,id+':final',label);
      if(id==='ita.1'&&c.champion){
        const date=lastDate(all.filter(f=>f.phase==='italy-title'));
        if(date&&(!teamId||teamId===c.champion))
          facts.push(standingFact('clinch','league',season,id,label,c.champion,name(c.champion),date,1));
      }
    }
    // Some relegations are decided in a playout or by a statutory rule.
    for(const club of c.relegated){
      const scope=c.format==='argentina'?id+':annual':id;
      if(teamId&&club!==teamId||facts.some(f=>f.season===season&&f.competitionId===scope&&f.kind==='relegation'&&f.teamId===club)) continue;
      const ballot=all.filter(f=>[f.h,f.a].includes(club)&&/bar|playout|italy-down/.test(f.phase||''));
      const date=lastDate(ballot)||lastDate(counting);
      if(date) facts.push(standingFact('relegation','none',season,scope,label,club,name(club),date));
    }
  }
  const unique=new Map<string,StandingFact>();
  for(const fact of facts){const old=unique.get(fact.id);if(!old||fact.date<old.date) unique.set(fact.id,fact);}
  return [...unique.values()];
}
