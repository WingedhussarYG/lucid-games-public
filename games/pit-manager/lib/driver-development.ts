import {rememberRetiringTeam,recordRaceSeat} from './player-event-facts';
import {normalizeGenerated} from './people-policy';
import type {Driver,Game} from './types';
import {clamp,random,news} from './common';
import {makeDriver,emptyStats} from './data';
export const DRIVER_SKILLS=['pace','qualifying','racecraft','tyreManagement','wet','consistency'] as const;
export function currentAbility(d:Driver){return Math.round(DRIVER_SKILLS.reduce((n,k)=>n+d[k],0)/DRIVER_SKILLS.length);}
const names=[['🇬🇧',['Oliver','Ethan','James','Alex'],['Brooks','Reed','Hartley','Wright']],['🇫🇷',['Theo','Louis','Enzo','Hugo'],['Moreau','Martin','Durand','Laurent']],['🇮🇹',['Luca','Matteo','Marco','Andrea'],['Rossi','Bianchi','Ricci','Conti']],['🇩🇪',['Leon','Felix','Max','Jonas'],['Weber','Keller','Schmidt','Vogel']],['🇯🇵',['Haru','Ryo','Ren','Hiro'],['Sato','Mori','Tanaka','Kobayashi']],['🇰🇷',['Minjun','Yunho','Jiho','Seojun'],['Kim','Lee','Park','Jeong']],['🇧🇷',['Gabriel','Rafael','Bruno','Lucas'],['Costa','Silva','Santos','Pereira']],['🇺🇸',['Noah','Daniel','Logan','Jack'],['Scott','Miller','Davis','Morgan']],['🇪🇸',['Diego','Pablo','Mateo','Adrian'],['Garcia','Lopez','Ruiz','Vega']]] as const;
export function generateDriver(g:Game):Driver{
 const pop=g.population??={nextId:1,retiredCount:0,lastIntakeYear:g.year};
 const n=pop.nextId++,nation=names[Math.floor(random(g)*names.length)];
 const first=nation[1][Math.floor(random(g)*4)],last=nation[2][Math.floor(random(g)*4)];
 // Both endpoints are reachable. Potential is an attainable ceiling, never below current ability.
 const ability=Math.floor(random(g)*101),potential=ability+Math.floor(random(g)*(101-ability));
 const d=makeDriver(`generated-${g.year}-${n}`,`${first} ${last}`,last.slice(0,3).toUpperCase(),200+n,nation[0],18+Math.floor(random(g)*4),ability,ability,Math.max(100000,Math.round((ability+10)**2*120/10000)*10000),null,'free',true);
 for(const k of DRIVER_SKILLS)d[k]=ability;
 // Balanced, zero-sum skill variation preserves the generated overall rating.
 for(let i=0;i<3;i++){const a=DRIVER_SKILLS[i*2],b=DRIVER_SKILLS[i*2+1],delta=Math.floor((random(g)*2-1)*Math.min(12,ability,100-ability));d[a]+=delta;d[b]-=delta;}
 d.potential=potential;d.contractEnd=g.year;d.retiredYear=null;d.birthYear=g.year-d.age;return normalizeGenerated(d,'racing',g.year,60);
}
export function ensurePopulation(g:Game){g.population??={nextId:1,retiredCount:0,lastIntakeYear:g.year};for(const d of g.drivers){d.retiredYear??=null;d.birthYear??=g.year-d.age;d.potential=clamp(Math.max(d.potential,currentAbility(d)));}}
export function replenishDrivers(g:Game,annual=false){ensurePopulation(g);// AI-03: at least 4 rookies a year, more when the active pool falls below 44 (22 race seats, reserves and free agents), so the supply never runs dry.
 const active=g.drivers.filter(d=>!d.retiredYear).length,count=annual?Math.max(4,Math.min(12,44-active)):0;for(let i=0;i<count;i++)g.drivers.push(generateDriver(g));if(annual){g.population.lastIntakeYear=g.year;news(g,`${g.year} 신인 드라이버 ${count}명 합류 · 현재 능력 / 잠재 능력 100점 척도`);} // Full records remain for notable retirees; bound ordinary historical objects for long saves.
 const keep=new Set(g.drivers.filter(d=>d.retiredYear).sort((a,b)=>(b.titles-a.titles)||(b.retiredYear!-a.retiredYear!)).slice(0,300).map(d=>d.id));g.drivers=g.drivers.filter(d=>!d.retiredYear||keep.has(d.id));
}
export function ageDrivers(g:Game){ensurePopulation(g);let retired=0;for(const d of g.drivers){if(d.retiredYear)continue;d.age=g.year-(d.birthYear??g.year-d.age);d.stats=emptyStats();d.fitness=98;d.sharpness=82;
 const retirementAge=d.retirementAge??46,riskAge=d.retirementAge?retirementAge-4:35;
 if(d.age>=retirementAge||(d.age>=riskAge&&random(g)<Math.min(.65,(d.age-riskAge+1)*.045))){rememberRetiringTeam(d);d.retiredYear=g.year;d.team=null;d.role='free';d.nextContract=null;g.population.retiredCount++;retired++;continue;}
 // DV-02: growth, race experience and decline now happen week by week (driver-growth.ts developmentWeek), not as a yearly roll.
 if(d.nextContract){const n=d.nextContract;const owner=g.teams.find(t=>t.id===n.team);if(n.role==='race'&&owner)recordRaceSeat(g,owner,d);d.team=n.team;d.role=n.role;d.salary=n.salary;d.contractEnd=n.end;d.nextContract=null;}else if(d.contractEnd<g.year){d.team=null;d.role='free';}
 }if(retired)news(g,`${retired}명의 드라이버가 은퇴했습니다. 은퇴자는 계약 대상에서 제외됩니다.`);}
