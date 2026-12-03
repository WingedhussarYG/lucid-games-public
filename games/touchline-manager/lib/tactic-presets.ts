import {selectionHealthy} from './injury-status';
import {type Game,type Tactics,type Player,autoXI,notify} from './game';
import {tacticRoles} from './formations';
import {canPlayPosition} from './player-development';
export type Instruction={duty:'hold'|'balanced'|'attack';passing:'safe'|'balanced'|'risk';press:'low'|'normal'|'high'};
export type TacticPreset={name:string;day:string;tactics:Tactics};
export const defaultInstruction:Instruction={duty:'balanced',passing:'balanced',press:'normal'};
export function tacticKey(g:Game,scope:'club'|'national'){return scope==='national'?'NT:'+g.career!.national!.country:g.teamId;}
export function assignStarter(t:Tactics,players:Player[],slot:number,id:string,g?:Game):Tactics{
 const roles=tacticRoles(t),p=players.find(p=>p.id===id);
 if(!p||(g?!selectionHealthy(g,p):!!p.injury)||!canPlayPosition(p,roles[slot]))throw Error('해당 포지션에 적합한 선수만 선택할 수 있습니다.');
 const lineup=[...t.lineup],other=lineup.indexOf(id);
 if(other>=0&&other!==slot){const previous=players.find(p=>p.id===lineup[slot]);if(lineup[slot]&&(!previous||!canPlayPosition(previous,roles[other])))throw Error('교환할 선수의 포지션이 맞지 않습니다. 다른 후보를 선택하세요.');lineup[other]=lineup[slot];}
 lineup[slot]=id;return {...t,lineup};
}
export function presetAction(g:Game,scope:'club'|'national',slot:number,action:'save'|'load'|'delete',name=''):Game{
 if(g.career?.mode==='owner')throw Error('전술은 고용한 감독이 관리합니다.');
 if(g.match||g.career?.national?.match)throw Error('경기 종료 후 전술 보관함을 사용하세요.');
 if(!Number.isInteger(slot)||slot<0||slot>2)throw Error('전술은 팀별로 3개까지 보관합니다.');
 const key=tacticKey(g,scope),t=scope==='club'?g.tactics:g.career!.national!.tactics;
 const presets=[...(g.tacticPresets?.[key]||[null,null,null])];
 if(action==='save')presets[slot]={name:name.trim().slice(0,40)||`전술 ${slot+1}`,day:g.day,tactics:structuredClone(t)};
 else if(action==='delete')presets[slot]=null;
 else {
  const preset=presets[slot];if(!preset)throw Error('저장된 전술이 없습니다.');
  const pool=g.players.filter(p=>scope==='club'?p.teamId===g.teamId:g.career!.national!.squad.includes(p.id)),roles=tacticRoles(preset.tactics);
  const tactics=structuredClone(preset.tactics),used=new Set<string>(),fallback=autoXI(pool,tactics.formation,roles,g);
  tactics.lineup=tactics.lineup.map((id,i)=>{let p=pool.find(p=>p.id===id&&selectionHealthy(g,p)&&canPlayPosition(p,roles[i])&&!used.has(p.id));p??=pool.filter(p=>selectionHealthy(g,p)&&!used.has(p.id)&&canPlayPosition(p,roles[i])).sort((a,b)=>b.rating-a.rating)[0];const chosen=p?.id||fallback.find(id=>!used.has(id))||'';used.add(chosen);return chosen;});
  if(tactics.lineup.some(id=>!id))throw Error('전술을 불러올 선수가 부족합니다. 선수단을 보강하세요.');
  g=scope==='club'?{...g,tactics}:{...g,career:{...g.career!,national:{...g.career!.national!,tactics}}};
 }
 return notify({...g,tacticPresets:{...g.tacticPresets,[key]:presets}},'전술 보관함',action==='save'?'포메이션·선발·개별 지시를 저장했습니다.':action==='load'?'전술을 불러왔습니다. 이적·은퇴·부상 선수는 가능한 후보로 대체했습니다.':'저장 전술을 삭제했습니다.');
}
