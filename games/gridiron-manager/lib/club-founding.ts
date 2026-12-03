import {normalizeGenerated} from './people-policy';
import {chargeRedesign} from './office-adapter';
import type {Game,Position,Player} from './football-types';
import {checkFounding,shuffled,type TeamDesign} from './team-design';
import {generatedPlayer} from './football-career';
import {rand,autoDepth,blankStats,news,teamOf,OFFENSE,DEFENSE} from './football-common';

export function foundClub(g:Game,raw:TeamDesign){
 const design=checkFounding(g.career.mode,raw),t=teamOf(g),target:Position[]=[...OFFENSE,...DEFENSE,'K','P','QB','RB'];
 const pool=shuffled(g.players.filter(p=>!p.generated&&g.teams.some(x=>x.id===p.team&&x.league===t.league)),()=>rand(g));
 const real:Player[]=[];for(const pos of target){const p=pool.find(p=>p.pos===pos&&!real.includes(p));if(!p)throw Error(`현역 ${pos} 선수 자료가 부족합니다.`);real.push(p);}
 const fresh=target.map(pos=>{const p=generatedPlayer(g,t.id,pos,t.league==='CFB'?18+Math.floor(rand(g)*4):21+Math.floor(rand(g)*7));p.rating=55+Math.floor(rand(g)*25);p.potential=Math.max(p.rating,65+Math.floor(rand(g)*31));normalizeGenerated(p,'football-us',g.year);p.salary=t.league==='AGL'?900000+Math.floor(rand(g)*500000):0;return p;});
 const moved=new Set(real.map(p=>p.id)),affected=new Set<string>();for(const p of real){if(p.team!==t.id){affected.add(p.team);const q=generatedPlayer(g,p.team,p.pos,p.age);q.rating=Math.max(50,p.rating-8);q.skill=q.rating;q.potential=Math.max(q.rating,q.potential);normalizeGenerated(q,'football-us',g.year);q.salary=t.league==='AGL'?900000:0;g.players.push(q);}}
 for(const p of g.players){if(p.team===t.id&&!moved.has(p.id)){p.team=t.league==='CFB'?'PORTAL':'FA';p.salary=0;p.bonus=0;p.bonusAnnual=0;p.guarantee=0;p.contractEnd=g.year-1;}if(moved.has(p.id)){p.team=t.id;p.status='active';p.injuryUntil='';p.fitness=100;p.sharpness=85;p.stats=blankStats();p.bonus=0;p.bonusAnnual=0;p.guarantee=0;p.contractEnd=g.year+2;}}
 g.players.push(...fresh);t.foundation={design,year:g.year,slotName:t.name,real:26,generated:26};t.name=design.name;t.short=design.short;t.color=design.primary;t.stadium=design.name+' 스타디움';t.deadCap=0;t.deadCapNext=0;t.capCarry=0;
 const payroll=g.players.filter(p=>p.team===t.id).reduce((sum,p)=>sum+p.salary,0);if(payroll>240e6)for(const p of g.players.filter(p=>p.team===t.id))p.salary=Math.floor(p.salary*240e6/payroll);
 for(const id of [...affected,t.id])autoDepth(g,id);
 if(g.management){g.management.affiliations=g.management.affiliations.filter(a=>a.club!==t.id&&a.partner!==t.id);delete g.management.records[t.id];g.management.offers=g.management.offers.filter(o=>!moved.has(o.player));}
 news(g,`${design.name} 창단 · 현역 26명 / 생성 26명. ${t.foundation.slotName}의 참가 자리에서 시작합니다.`);return g;
}
export function redesignClub(g:Game,raw:TeamDesign){if(g.match)throw Error('경기를 확정하세요.');const design=checkFounding(g.career.mode,raw),t=teamOf(g);if(g.career.job!==t.id||!t.foundation)throw Error('직접 창단한 소속 구단만 편집할 수 있습니다.');chargeRedesign(g);t.foundation.design=design;t.name=design.name;t.short=design.short;t.color=design.primary;return g;}
