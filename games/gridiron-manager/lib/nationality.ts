import verified from './data/nationality-verified.json';
import supplement from './data/roster-supplement.json';
import {countryCode} from './people-policy';
import type {Game} from './football-types';
const facts=verified as Record<string,{nation:string;source:string}>;
const source=new Map(supplement.filter(p=>p.nation&&p.nation!=='UNK').map(p=>[p.id,p.nation]));
// Also repair careers that have already completed the one-time people migration.
export function reconcileNationalities(g:Game){
 for(const p of g.players){
  const fact=!p.generated&&facts[p.id],known=!p.generated&&source.get(p.id);
  p.nation=countryCode(fact?fact.nation:(!p.nation||p.nation==='UNK')&&known?known:p.nation||'UNK');
  if(fact&&fact.source)p.nationalitySource=fact.source;
  else if(p.nationalitySource==='')delete p.nationalitySource;
 }
 return g;
}
