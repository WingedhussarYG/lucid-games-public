import {rosterLimit,reserveLimit} from './international-calendar';
import type {Game} from './baseball-types';
import {automaticNationalRoster,ensureNationalDepth} from './national';
import {nationalPool,selectNational} from './roster';
import {assertManager,prepareNationalSelection,editNationalSelection,confirmNationalSelection,features,type NationalListAction} from './manager-features';
export function nationalSelection(g:Game,force=false){const key=g.career.nationalJob;if(!key)throw Error('국가대표 감독직이 없습니다.');const tour=g.tournaments.filter(t=>t.teams.includes(key)&&t.end>=g.day&&!t.champion).sort((a,b)=>a.date.localeCompare(b.date))[0],window=tour?.id||'reserve:'+g.year;const max=reserveLimit(tour,g.day);let pool=tour?ensureNationalDepth(g,tour,key,tour.rosters[key]||[]):nationalPool(g,key,tour),recommended=features(g).national[key]?.recommended||[];
 if(tour&&(!features(g).national[key]||features(g).national[key].window!==window||force)){const shadow=structuredClone(g),target=shadow.tournaments.find(t=>t.id===tour.id)!;const excluded=new Set(features(g).national[key]?.excluded||[]);shadow.players=shadow.players.filter(p=>!excluded.has(p.id));automaticNationalRoster(shadow,target,key);recommended=target.rosters[key].filter(id=>pool.some(p=>p.id===id));}
 const confirmed=tour?.rosters[key]||[],selection=prepareNationalSelection(g,key,window,pool,recommended,confirmed,max,force);
 const valid=new Set(pool.map(p=>p.id)),eligible=(id:string)=>valid.has(id)&&!selection.excluded.includes(id);
 selection.draft=selection.draft.slice(0,rosterLimit(tour));
 selection.pool=[...new Set([...selection.draft,...selection.pinned,...selection.recommended,...selection.pool])].filter(eligible).slice(0,max);
 return {key,tour,pool,max:rosterLimit(tour),selection};}
export function nationalSelectionAction(g:Game,action:NationalListAction|'refresh'|'confirm',id=''){const {key,pool,tour,selection}=nationalSelection(g);assertManager(g,key);if(g.match)throw Error('경기를 마친 뒤 명단을 변경하세요.');if(action==='refresh'){nationalSelection(g,true);return g;}if(action==='confirm'){if(!tour)throw Error('다음 참가 대회가 배정되면 선수를 소집할 수 있습니다.');if(g.day>=tour.date)throw Error('대회 개막 후에는 등록 명단을 바꿀 수 없습니다.');confirmNationalSelection(g,key,ids=>{selectNational(g,key,ids);});return g;}if(action==='draftAdd'&&!selection.draft.includes(id)&&selection.draft.length>=rosterLimit(tour))throw Error(`선발 가능한 선수 ${rosterLimit(tour)}명을 선택하세요.`);
 editNationalSelection(g,key,action,id,pool);
 if(action==='reserveAdd'||action==='draftAdd'){
  selection.pinned=[id,...selection.pinned.filter(x=>x!==id)];
  selection.pool=[...new Set([...selection.draft,id,...selection.pool])].slice(0,reserveLimit(tour,g.day));
 }
 return g;}
