import type {Game,Player,Match} from './game';
import {ADJACENT,canonicalPosition} from './formations';
import {spendSession,techniqueSession,GROWTH_GROUPS,type GrowthGroup} from './player-growth';

export type IndividualTraining={focus:'recovery'|'sharpness'|'technique'|'position';target?:string;from?:string;group?:GrowthGroup};
const clamp=(n:number)=>Math.round(Math.max(0,Math.min(100,n))*10)/10;
export const sharpness=(p:Player)=>p.sharpness??75;
export const adjacentPositions=(p:Player)=>ADJACENT[canonicalPosition(p.pos)]||[];
export function proficiency(p:Player,pos:string){const key=canonicalPosition(pos),primary=canonicalPosition(p.pos);return p.positionSkills?.[key]??(key===primary?100:p.positions?.includes(key)?85:(ADJACENT[primary]||[]).includes(key)?45:10);}
export function selectionScore(p:Player,pos:string){
 const keeper=canonicalPosition(pos)==='GK',isKeeper=canonicalPosition(p.pos)==='GK';
 if(keeper!==isKeeper)return -10000;
 // Fitness has more than twice the weight of sharpness; proficiency still matters.
 return p.rating*.55+p.fitness*.7+sharpness(p)*.3+proficiency(p,pos)*.4-(p.fitness<45?35:0)-(p.injury?10000:0);
}
export function recoverCondition(p:Player,day:string,from:string):Player {
 const days=Math.max(0,Math.round((Date.parse(day)-Date.parse(p.conditionDay||from))/86400000));
 if(!days)return p;
 return {...p,conditionDay:day,fitness:clamp(p.fitness+days*3),sharpness:clamp(sharpness(p)-days*.65),injury:p.injury};
}
export function appearanceCondition(p:Player,minutes:number,day:string,press='보통'):Player {
 if(minutes<=0||p.lastAppearance===day)return p;
 p=recoverCondition(p,day,day);
 return {...p,conditionDay:day,lastAppearance:day,fitness:clamp(p.fitness-minutes*(press==='강하게'?.28:press==='약하게'?.16:.2)),sharpness:clamp(sharpness(p)+minutes*.1)};
}
export function matchMinutes(m:Match):Record<string,number>{
 return m.minutes||Object.fromEntries([...new Set([...m.homeXI,...m.awayXI,...m.off])].map(id=>[id,m.off.includes(id)?Math.min(60,m.minute):m.minute]));
}
export function trainPlayer(p:Player,focus:string,day:string):Player {
 if(p.injury||p.trainedDay===day||p.lastAppearance===day)return p;
 const plan=p.individualTraining,kind=plan?.focus||focus;
 // DV-02: every session costs part of the player's weekly hours; once the week is full the session is rest.
 const spent=spendSession(p,kind,day);
 let out={...spent.player,trainedDay:day,sharpness:sharpness(p)};
 if(spent.rest)return out;
 if(kind==='recovery'||kind==='회복')return {...out,fitness:clamp(p.fitness+8),morale:clamp(p.morale+1)};
 if(p.fitness<30)return {...out,fitness:clamp(p.fitness+5)};
 if(kind==='sharpness'||kind==='실전'||kind==='체력')return {...out,fitness:clamp(p.fitness-4),sharpness:clamp(sharpness(p)+6),morale:clamp(p.morale+1)};
 // FB-04: a tactical session teaches the plan (lib/tactical-readiness.ts), not technique; preparation studies the next opponent.
 if(kind==='전술')return {...out,fitness:clamp(p.fitness-2),morale:clamp(p.morale+1)};
 if(kind==='경기 준비')return {...out,fitness:clamp(p.fitness-1),sharpness:clamp(sharpness(p)+1)};
 if(kind==='position'&&plan?.target){
  const from=plan.from||canonicalPosition(p.pos),target=plan.target;
  const skills={...p.positionSkills,[from]:clamp(Math.max(50,proficiency(p,from)-.4)),[target]:clamp(proficiency(p,target)+1.5)};
  return {...out,fitness:clamp(p.fitness-3),positionSkills:skills,...(skills[target]>=90?{pos:target,individualTraining:undefined}:{})};
 }
 return techniqueSession(p,out,plan?.focus==='technique'?plan.group:undefined);
}
export function setIndividualTraining(g:Game,id:string,focus:IndividualTraining['focus']|'team',target?:string,group?:GrowthGroup):Game {
 if(g.career?.mode==='owner'||g.career?.clubJob===null)throw Error('프로팀 감독직에서 개별 훈련을 지시할 수 있습니다.');
 if(g.match||g.career?.national?.match)throw Error('경기 결과를 확정한 뒤 훈련을 변경하세요.');
 const p=g.players.find(p=>p.id===id&&p.teamId===g.teamId);if(!p)throw Error('내 구단 선수를 선택하세요.');
 if(!['team','recovery','sharpness','technique','position'].includes(focus))throw Error('훈련 종류를 확인하세요.');
 if(focus==='position'&&(!target||!adjacentPositions(p).includes(target)))throw Error('주 포지션과 인접한 포지션만 선택할 수 있습니다.');
 if(group!==undefined&&!GROWTH_GROUPS.includes(group))throw Error('훈련 분야를 확인하세요.');
 return {...g,players:g.players.map(x=>x.id===id?{...x,individualTraining:focus==='team'?undefined:{focus,...(focus==='position'?{target,from:canonicalPosition(p.pos)}:{}),...(focus==='technique'&&group?{group}:{})}}:x)};
}
export function clubUnavailable(g:Game,p:Player,day=g.day){
 if(p.lastAppearance===day)return true;
 const n=g.career?.national;
 return !!n&&n.squad.includes(p.id)&&n.fixtures.some(f=>(f.date||new Date(Date.UTC(f.year,7,8+f.round*4)).toISOString().slice(0,10))===day);
}

export function canPlayPosition(p:Player,pos:string){return proficiency(p,pos)>=60;}
export function positionLabel(p:Player){return [...new Set([p.pos,...(p.positions||[]),...Object.entries(p.positionSkills||{}).filter(([,v])=>v>=60).map(([key])=>key)])].join(' / ')+(p.positionEstimated?' · 범주 추정':'');}
