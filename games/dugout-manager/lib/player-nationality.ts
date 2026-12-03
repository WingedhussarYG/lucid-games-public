import audit from './data/player-nationalities.json';
import {countryCode} from './people-policy';
import type {Player,Tournament} from './baseball-types';
export type NationalityFact={nation:string;source:string;basis:string;status:string;nationalities?:string[];wdcNation?:string;personId?:string};
const facts=audit.players as Record<string,NationalityFact>;
export function nationalityFact(p:Pick<Player,'id'|'generated'>){return p.generated?undefined:facts[p.id];}
export function realPersonId(p:Pick<Player,'id'|'generated'>){return nationalityFact(p)?.personId||p.id;}
export function applyRealNationality(p:Player){const fact=nationalityFact(p);if(!fact)return;p.nation=fact.nation;if(fact.wdcNation)p.wdcNation=fact.wdcNation;else delete p.wdcNation;}
/** Citizenship and the documented WDC representation are separate facts. */
export function eligibleForNationalTeam(p:Player,nation:string,kind?:Tournament['kind']){
 const fact=nationalityFact(p),code=countryCode(nation);if(!p.generated&&!fact)return false;
 const wdc=fact?fact.wdcNation:p.wdcNation,nationalities=fact?.nationalities||[fact?.nation||p.nation];
 const eligible=kind==='WDC'&&wdc?[wdc]:nationalities;
 return code!=='UNK'&&eligible.some(n=>countryCode(n)===code&&countryCode(n)!=='UNK');
}
