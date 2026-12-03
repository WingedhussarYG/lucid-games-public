import {normalizeGenerated} from './people-policy';
import {chargeRedesign} from './office-adapter';
import type {Game,Driver} from './types';
import {checkFounding,shuffled,type TeamDesign} from './team-design';
import {generateDriver} from './driver-development';
import {random,teamOf,driverOf,idleOnly,news} from './common';
import {emptyStats} from './data';
import {foundingCountry} from './team-nationality';

export function foundClub(g:Game,raw:TeamDesign,country?:string){
 const design=checkFounding(g.career.mode,raw),t=teamOf(g);
 const flag=country===undefined?t.country:foundingCountry(country);
 const real=shuffled(g.drivers.filter(d=>!d.generated&&!d.retiredYear&&d.superLicence),()=>random(g)).slice(0,2);if(real.length!==2)throw Error('현역 드라이버 자료가 부족합니다.');
 const fresh=[generateDriver(g),generateDriver(g)];for(const d of fresh){d.pace=60+Math.floor(random(g)*21);d.qualifying=d.pace;d.racecraft=d.pace;d.tyreManagement=d.pace;d.wet=d.pace;d.consistency=d.pace;d.potential=Math.max(d.pace,d.potential);normalizeGenerated(d,'racing',g.year,60);d.superLicence=true;d.salary=500000;}
 const chosen=new Set(real.map(d=>d.id));for(const d of real){if(d.team&&d.team!==t.id){const donor=teamOf(g,d.team),q=generateDriver(g);q.team=donor.id;q.role=d.role;q.superLicence=true;q.contractEnd=g.year+1;g.drivers.push(q);donor.drivers=donor.drivers.map(id=>id===d.id?q.id:id) as [string,string];if(donor.reserve===d.id)donor.reserve=q.id;}}
 for(const d of g.drivers)if(d.team===t.id&&!chosen.has(d.id)){d.team=null;d.role='free';d.nextContract=null;}
 g.drivers.push(...fresh);const squad=[real[0],fresh[0],real[1],fresh[1]];for(const [i,d]of squad.entries()){d.team=t.id;d.role=i<2?'race':'reserve';d.nextContract=null;d.contractEnd=g.year+1;d.stats=emptyStats();}
 t.drivers=[squad[0].id,squad[1].id];t.reserve=squad[2].id;t.foundation={design,year:g.year,slotName:t.name,real:2,generated:2};t.name=design.name;t.short=design.short;t.color=design.carPrimary;t.titles=0;t.driverTitles=0;t.stats=emptyStats();t.car.name=design.short+'-26';
 t.country=flag;g.business.contracts=g.business.contracts.filter(p=>p.basis!=='reference');news(g,`${design.name} 창단 · 정규·리저브 합계 현역 2명 / 생성 2명`);return g;
}
export function redesignClub(g:Game,raw:TeamDesign){idleOnly(g);const design=checkFounding(g.career.mode,raw),t=teamOf(g);if(!t.foundation)throw Error('직접 창단한 팀만 편집할 수 있습니다.');chargeRedesign(g);t.foundation.design=design;t.name=design.name;t.short=design.short;t.color=design.carPrimary;}
export function releaseDriver(g:Game,id:string){
 idleOnly(g);const t=teamOf(g),d=driverOf(g,id);if(d.team!==t.id)throw Error('내 팀 드라이버만 방출할 수 있습니다.');
 // An empty reserve seat is valid. Race seats use another contracted driver; no forced signing or fee.
 const remaining=g.drivers.filter(x=>x.team===t.id&&x.id!==id&&!x.retiredYear);if(remaining.length<2)throw Error('두 대의 차량에 배치할 드라이버 2명은 유지해야 합니다.');
 d.team=null;d.role='free';d.salary=0;d.contractEnd=g.year-1;if(d.nextContract?.team===t.id)d.nextContract=null;
 const kept=t.drivers.filter(x=>x!==id);for(const x of remaining)if(kept.length<2&&!kept.includes(x.id))kept.push(x.id);t.drivers=kept as [string,string];for(const x of remaining)x.role=kept.includes(x.id)?'race':'reserve';t.reserve=remaining.find(x=>x.role==='reserve')?.id??'';
 news(g,`${d.name} 무보상 방출 · 보상 선수·이적료·해지 보상금 없음`);
}
