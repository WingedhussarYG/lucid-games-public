import {selectionHealthy} from './injury-status';
import {autoXI,role,type Game,type Player} from './game';
import {cupRule} from './cup-rules';
import {canonicalNation} from './nation-catalog';
import type {Competition} from './world-types';
export function nationalEvent(g:Game,id?:string){const c=id?g.world?.competitions[id]:undefined;const rule=cupRule(c?.qualification?.target||c?.parent||id||'');return {rule,year:c?.season||g.year,limit:rule?.rosterLimit||26};}
export function overAge(p:Player,year:number,limit=23){return Number(p.dob.slice(0,4))<year-limit;}
export function eventPool(players:Player[],c:Competition|undefined,preferred:string[]=[]){
 const rule=cupRule(c?.qualification?.target||c?.parent||c?.id||'');if(!rule?.ageLimit||!c)return players;
 const older=players.filter(p=>overAge(p,c.season,rule.ageLimit)).sort((a,b)=>Number(preferred.includes(b.id))-Number(preferred.includes(a.id))||b.rating-a.rating).slice(0,rule.overAge||0);
 return players.filter(p=>!overAge(p,c.season,rule.ageLimit)||older.some(x=>x.id===p.id));
}
export function nationalRoster(g:Game,code:string,id?:string,preferred:string[]=[]){
 const c=g.world?.competitions[id||''],pool=eventPool(g.players.filter(p=>canonicalNation(p.nation)===canonicalNation(code)&&selectionHealthy(g,p)&&p.lastAppearance!==g.day),c,preferred),{limit}=nationalEvent(g,id);
 const xi=autoXI(pool),keepers=pool.filter(p=>role(p.pos)==='GK'&&!xi.includes(p.id)).sort((a,b)=>b.rating-a.rating).slice(0,2);
 return [...new Set([...xi,...keepers.map(p=>p.id),...preferred.filter(id=>pool.some(p=>p.id===id)),...pool.sort((a,b)=>b.rating-a.rating).map(p=>p.id)])].slice(0,Math.min(23,limit));
}
export function validateNationalRoster(g:Game,ids:string[],competition?:string){const {rule,year,limit}=nationalEvent(g,competition);if(ids.length<11||ids.length>limit)throw Error(`이 대회 소집 명단은 11~${limit}명입니다.`);if(rule?.ageLimit&&g.players.filter(p=>ids.includes(p.id)&&overAge(p,year,rule.ageLimit)).length>(rule.overAge||0))throw Error(`U${rule.ageLimit} 대회: ${year-rule.ageLimit}년 이전 출생 선수는 ${rule.overAge||0}명까지 소집할 수 있습니다.`);}
export function nationalRosterNote(g:Game,id?:string){const {rule,year,limit}=nationalEvent(g,id);return `골키퍼를 포함한 11~${limit}명.`+(rule?.ageLimit?` ${year-rule.ageLimit}년 이후 출생(U${rule.ageLimit}), 초과 연령 ${rule.overAge||0}명 허용.`:'')+' 소집안을 확정하면 대표팀과 선발진에 반영됩니다.';}
