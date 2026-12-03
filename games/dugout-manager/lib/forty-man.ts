import type {Game, Player} from './baseball-types';
import {contractLimits} from './contract-rules';
import {addDays, daysBetween, isPitcher, overall} from './rules';

const pitcherIL=(p:Player)=>isPitcher(p)||p.secondary.includes('SP');

export function isLongTermIL(day:string, p:Player) {
  if(p.level!=='IL')return false;
  // Legacy IL entries used a 10/15-day recall date even for a long-term injury.
  const initialDays=daysBetween(p.returnDate,p.injuryUntil)+(pitcherIL(p)?15:10);
  return p.contract?.sixtyDayIL ?? (daysBetween(day,p.injuryUntil)>=60 || initialDays>=60);
}
export function countsOnFortyMan(day:string, p:Player) {
  return p.forty && !isLongTermIL(day,p);
}

export function setInjuredList(g:Game, p:Player, glb:boolean) {
  const longTerm=glb && daysBetween(g.day,p.injuryUntil)>=60;
  if(glb&&p.contract) p.contract.sixtyDayIL=longTerm;
  p.level='IL';
  p.returnDate=addDays(g.day,longTerm?60:glb && pitcherIL(p)?15:10);
}

export function rule5ProtectionList(g:Game, team:string) {
  const eligible=g.players.filter(p=>p.team===team && countsOnFortyMan(g.day,p));
  if(eligible.length>contractLimits.GLB) {
    // Earlier releases could overfill a returning club's reserve roster. Keep the
    // active lineup and Rule 5 commitments first without changing anyone's contract.
    const priority=(p:Player)=>p.level==='active'?3:p.contract?.rule5 && !p.contract.rule5.complete?2:p.level==='IL'?1:0;
    eligible.sort((a,b)=>priority(b)-priority(a) || overall(b)-overall(a) || a.id.localeCompare(b.id));
  }
  return eligible.slice(0,contractLimits.GLB).map(p=>p.id);
}

// Leave healthy snapshots, live registrations, contracts and draft picks intact.
export function normalizeStoredProtection(game:Game):Game {
  const state=game.contracts;
  if(!Array.isArray(state?.drafts))return game;
  let drafts:typeof state.drafts|undefined;
  let players:Map<string,Player>|undefined;
  for(const [index,draft] of state.drafts.entries()){
    if(draft?.kind!=='rule5'||!draft.protected)continue;
    let corrected:Record<string,string[]>|undefined;
    for(const [team,ids] of Object.entries(draft.protected)){
      if(!Array.isArray(ids)||ids.length<=contractLimits.GLB||ids.length>40000||
         !ids.every(id=>typeof id==='string'&&id.length<=140))continue;
      const unique=[...new Set(ids)];
      let kept=unique.slice(0,contractLimits.GLB);
      if(draft.year===game.year&&!draft.complete){
        players??=new Map(game.players.map(p=>[p.id,p]));
        const priority=(id:string)=>{
          const p=players!.get(id);
          if(!p||p.team!==team)return 1;
          if(isLongTermIL(game.day,p))return 2;
          return p.level==='active'||p.contract?.rule5&&!p.contract.rule5.complete?0:1;
        };
        // Preserve the historical order among equally eligible registrations.
        const chosen=new Set([...unique].sort((a,b)=>priority(a)-priority(b)).slice(0,contractLimits.GLB));
        kept=unique.filter(id=>chosen.has(id));
      }
      corrected??={...draft.protected};
      corrected[team]=kept;
    }
    if(corrected){
      drafts??=[...state.drafts];
      drafts[index]={...draft,protected:corrected};
    }
  }
  return drafts?{...game,contracts:{...state,drafts}}:game;
}
