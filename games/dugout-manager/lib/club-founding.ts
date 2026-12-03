import {contractOf} from './contracts';
import {normalizeGenerated} from './people-policy';
import {chargeRedesign} from './office-adapter';
import type {Game,Player,Position} from './baseball-types';
import {checkFounding,shuffled,type TeamDesign} from './team-design';
import {generatePlayer,positions} from './generation';
import {random,ZERO} from './rules';
import {activateRoster} from './game';
import {autoLineup,registrationIssues} from './roster';

export function foundClub(g:Game,raw:TeamDesign){
 const design=checkFounding(g.career.mode,raw),t=g.teams.find(t=>t.id===g.teamId)!;
 const all=shuffled(g.players.filter(p=>!p.generated&&g.teams.some(t=>t.id===p.team&&t.league!=='NAT')),()=>random(g));
 // Prefer the chosen league; national registration remains the responsibility of the manager.
 const same=all.filter(p=>g.teams.find(t=>t.id===p.team)?.league===t.league);const pool=[...same,...all.filter(p=>!same.includes(p))];
 const target:Position[]=[...positions.slice(0,29),'SP'];
 const real:Player[]=[];for(const pos of target){const p=pool.find(p=>p.pos===pos&&!real.includes(p))??pool.find(p=>!real.includes(p));if(!p)throw Error('현역 선수 자료가 부족합니다.');real.push(p);}
 const fresh=target.map((pos,i)=>generatePlayer(g,t,60000+i,g.year,false,{id:`found_${t.id}_${g.seed}_${i}`,pos,age:20+i%9}));
 const taken=new Set(real.map(p=>p.id)),affected=new Set<string>();
 for(const [i,p]of real.entries()){if(p.team!==t.id){const donor=g.teams.find(t=>t.id===p.team)!;affected.add(donor.id);g.players.push(generatePlayer(g,donor,61000+i,g.year,false,{pos:p.pos,age:23}));}}
 for(const p of g.players){if(p.team===t.id&&!taken.has(p.id)){p.team='FA';p.level='reserve';p.forty=false;p.salary=0;p.contractAav=0;p.contractEnd=g.year-1;}if(taken.has(p.id)){p.team=t.id;p.level=t.league==='GLB'?'AAA':'reserve';p.forty=false;const c=contractOf(g,p);c.league=t.league;c.kind=t.league==='GLB'?'minor':'standard';c.status='normal';delete c.rule5;delete c.second;p.stats=ZERO();p.injuryUntil='';p.fatigue=0;p.sharpness=85;p.returnDate='';}}
 g.players.push(...fresh);t.foundation={design,year:g.year,slotName:t.name,real:30,generated:30};t.name=design.name;t.short=design.short;t.color=design.primary;t.stadium=design.name+' 파크';
 for(const id of [...affected,t.id])activateRoster(g,g.teams.find(t=>t.id===id)!);
 if(g.world){g.world.affiliations=g.world.affiliations.filter(a=>a.from!==t.id&&a.to!==t.id);delete g.world.records[t.id];g.world.offers=g.world.offers.filter(o=>!taken.has(o.target));}
 g.news.unshift({date:g.day,text:`${design.name} 창단 · 현역 30명 / 생성 30명. 1군 등록 한도를 초과한 선수는 육성 명단에서 시작합니다.`});return g;
}
export function redesignClub(g:Game,raw:TeamDesign){if(g.match)throw Error('경기를 확정하세요.');const design=checkFounding(g.career.mode,raw),t=g.teams.find(t=>t.id===g.career.clubJob);if(!t?.foundation)throw Error('직접 창단한 소속 구단만 편집할 수 있습니다.');chargeRedesign(g);t.foundation.design=design;t.name=design.name;t.short=design.short;t.color=design.primary;return g;}
export {releaseProcedure as releasePlayer} from './contracts';
