import {healthDay} from './health-adapter';
import {canParticipate} from './contracts';
import type {Game,Player,Position,Team,TrainingFocus,IndividualTraining} from './baseball-types';
import {addDays,clamp,isPitcher,overall,random} from './rules';

export const energy=(p:Player)=>clamp(100-p.fatigue,0,100);
export const sharpness=(p:Player)=>p.sharpness??85;
// Readiness weighs energy three times as heavily as match sharpness.
export const readiness=(p:Player)=>energy(p)*.75+sharpness(p)*.25;
export const selectionScore=(p:Player)=>overall(p)*.55+readiness(p)*.45;
export const performance=(p:Player)=>.65+energy(p)*.0025+sharpness(p)*.001;
export const newTraining=():IndividualTraining=>({focus:'team',lastDay:'',position:null});
export const TRAINING_LABELS:Record<TrainingFocus,string>={team:'팀 훈련 따르기',recovery:'회복 훈련',practice:'실전 훈련',contact:'컨택 · 선구안',power:'장타력',fielding:'수비 · 주루',pitching:'구위 · 제구',position:'포지션 전환'};
export const POSITIONS:Position[]=['SP','RP','C','1B','2B','3B','SS','LF','CF','RF','DH'];
const positionGroup=(pos:Position)=>['SP','RP'].includes(pos)?'pitcher':['LF','CF','RF'].includes(pos)?'outfield':['1B','2B','3B','SS'].includes(pos)?'infield':pos;
export function positionPlan(p:Player,target:Position,team:Team){
 const same=positionGroup(p.pos)===positionGroup(target),pitching=positionGroup(p.pos)==='pitcher'||positionGroup(target)==='pitcher';
 const total=p.secondary.includes(target)?90:same?(pitching?150:120):pitching?360:target==='C'?300:target==='DH'?120:210;
 const aptitude=target==='SP'||target==='RP'?(p.stuff+p.control)/2:p.fielding;
 const leftPenalty=p.throws==='L'&&['C','2B','3B','SS'].includes(target)?18:0;
 const chance=Math.round(clamp((same?73:pitching?32:target==='C'?42:58)+(aptitude-60)*.25+(team.staff.coach-60)*.15+(team.facilities.training-2)*2-Math.max(0,p.age-27)*.7-leftPenalty,20,90));
 return {total,chance};
}
function assertControl(g:Game,team:string){
 if(g.match)throw Error('경기 결과를 확정한 후 훈련을 변경하세요.');
 if(g.career.mode==='owner')throw Error('구단주 모드에서는 감독과 코치진이 훈련을 결정합니다.');
 if(![g.career.clubJob,g.career.nationalJob].includes(team))throw Error('지휘 중인 팀이 아닙니다.');
 return g.teams.find(t=>t.id===team)!;
}
export function setTeamTraining(g:Game,team:string,focus:'recovery'|'practice'){
 const t=assertControl(g,team);if(!['recovery','practice'].includes(focus))throw Error('훈련 종류를 선택하세요.');t.training=focus;return g;
}
export function setIndividualTraining(g:Game,team:string,id:string,focus:TrainingFocus,target?:Position){
 const t=assertControl(g,team),p=g.players.find(p=>p.id===id);
 if(!p||(t.league==='NAT'?p.nation!==t.nation:p.team!==team))throw Error('관리할 수 있는 선수가 아닙니다.');
 if(!Object.hasOwn(TRAINING_LABELS,focus))throw Error('훈련 종류를 선택하세요.');
 p.training??=newTraining();
 if(focus==='position'){
  if(!target||!POSITIONS.includes(target)||target===p.pos)throw Error('현재와 다른 목표 포지션을 선택하세요.');
  if(p.training.position?.status==='active'&&p.training.position.target===target){p.training.focus='position';return g;}
  const plan=positionPlan(p,target,t);p.training.position={target,days:0,...plan,started:g.day,finished:'',status:'active'};
  g.news.unshift({date:g.day,text:`${p.name} · ${target} 전환 훈련 시작 (${plan.total}훈련일 · 성공률 ${plan.chance}%)`});
 }
 p.training.focus=focus;return g;
}
export function recordAppearance(p:Player,date:string,pitches:number,plateAppearances=0){
 p.lastAppearance=date;p.sharpness=clamp(sharpness(p)+(pitches>0?Math.min(7,2+pitches/18):Math.min(6,1.5+plateAppearances*.8)),0,100);
 p.fatigue=clamp(p.fatigue+(pitches>0?pitches*.62:Math.max(2,Math.min(10,3+plateAppearances))),0,100);
 if(pitches>0){const history=p.pitchUsage??=[];const entry=history.find(x=>x.date===date);if(entry)entry.count+=pitches;else history.push({date,count:pitches});p.pitchUsage=history.filter(x=>x.date>=addDays(date,-28)).slice(-56);if(p.lastPitch!==date)p.previousPitch=p.lastPitch;p.lastPitch=date;p.lastPitchCount=entry?entry.count:pitches;}
}
// Called once for a completed calendar day; a shared club/national player trains once.
export function advancePlayerDay(g:Game,date:string){
 healthDay(g,date);
 const teams=new Map(g.teams.map(t=>[t.id,t]));const called=new Map<string,string>();
 for(const tour of g.tournaments.filter(t=>t.date<=date&&t.end>=date))for(const [team,ids] of Object.entries(tour.rosters))for(const id of ids)called.set(id,team);
 for(const p of g.players){if(!canParticipate(p))continue;
  p.training??=newTraining();if(p.training.lastDay===date)continue;p.training.lastDay=date;
  const team=teams.get(called.get(p.id)||p.team),played=p.lastAppearance===date;
  if(!played)p.sharpness=clamp(sharpness(p)-.85,0,100);
  p.fatigue=clamp(p.fatigue-(isPitcher(p)?11:played?2:4),0,100);
  if(p.injuryUntil>date||!team)continue;
  const focus=p.training.focus==='team'?(team.training||'recovery'):p.training.focus;
  if(focus==='recovery')p.fatigue=clamp(p.fatigue-4-team.facilities.medical*.4,0,100);
  else if(focus==='practice'){p.sharpness=clamp(sharpness(p)+2.5,0,100);p.fatigue=clamp(p.fatigue+1.5,0,100);}
  else if(energy(p)>=30){
   p.fatigue=clamp(p.fatigue+1,0,100);
   if(focus==='position'){
    const plan=p.training.position;if(!plan||plan.status!=='active')continue;
    plan.days++;if(plan.days>=plan.total){
     const success=random(g)*100<plan.chance;plan.status=success?'succeeded':'failed';plan.finished=date;p.training.focus='team';
     if(success){p.secondary=[...new Set([...p.secondary.filter(pos=>pos!==plan.target),p.pos])];p.pos=plan.target;}
     if(p.team===g.career.clubJob||called.get(p.id)===g.career.nationalJob)g.news.unshift({date,text:`${p.name} · ${plan.target} 포지션 전환 ${success?'성공':'실패 — 기존 포지션 유지'}`});
    }
   }else{
    const gain=.035+team.facilities.training*.005+team.staff.coach/5000;
    const keys:('contact'|'eye'|'power'|'fielding'|'speed'|'stuff'|'control')[]=focus==='contact'?['contact','eye']:focus==='power'?['power']:focus==='fielding'?['fielding','speed']:['stuff','control'];
    for(const key of keys)if(p[key]<p.potential)p[key]=Math.min(p.potential,p[key]+gain);
   }
  }
 }
}
