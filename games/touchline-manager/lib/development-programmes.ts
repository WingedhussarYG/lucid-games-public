// Backlog DV-03 (football): a few special development programmes. Each has limited places, a fixed length, a weekly fee
// and takes part of the player's weekly training hours (lib/player-growth.ts), so it is an opportunity cost, not a
// button that buys ability. Every week writes a progress report; at the end the result can be a success, a partial gain
// or no change at all (age, headroom and missed weeks decide the odds; the roll is fixed per programme, not re-rollable).
import {hash,notify,type Game,type Player} from './game';
import {recordCash} from './accounting';
import {weekKey,hoursUsed,relevantGroup,GROUP_LABEL,type GrowthGroup} from './player-growth';

export type ProgrammeKind='finishing'|'playmaking'|'defending'|'athletic'|'keeping';
export const PROGRAMMES:Record<ProgrammeKind,{group:GrowthGroup;label:string;weeks:number;weekly:number;hours:number}>={
 finishing:{group:'attack',label:'마무리 특별반',weeks:8,weekly:40000,hours:3},
 playmaking:{group:'passing',label:'경기 조율 특별반',weeks:8,weekly:40000,hours:3},
 defending:{group:'defence',label:'수비 특별반',weeks:8,weekly:40000,hours:3},
 athletic:{group:'physical',label:'신체 강화 특별반',weeks:6,weekly:55000,hours:3},
 keeping:{group:'keeping',label:'골키퍼 특별반',weeks:8,weekly:35000,hours:3},
};
export const PROGRAMME_SLOTS=3;
export type ProgrammeOutcome='success'|'partial'|'none';
export type Programme={id:string;player:string;kind:ProgrammeKind;start:string;end:string;weekly:number;done:number;missed:number;paid:number;last:string;
 reports:{day:string;week:number;progress:number;note:'ok'|'injured'|'away'}[];outcome?:ProgrammeOutcome;closed?:string;gain?:number};
export type Programmes={v:1;seq:number;active:Programme[];history:Programme[]};
export const OUTCOME_LABEL:Record<ProgrammeOutcome,string>={success:'성공',partial:'일부 향상',none:'변화 없음'};
export const NOTE_LABEL={ok:'정상 진행',injured:'부상으로 불참',away:'팀 이탈로 중단'} as const;
const addDays=(d:string,n:number)=>new Date(Date.parse(d)+n*86400000).toISOString().slice(0,10);
const book=(g:Game):Programmes=>g.programmes||{v:1,seq:0,active:[],history:[]};
export function programmeView(g:Game){const b=book(g);return {active:b.active,history:b.history,free:PROGRAMME_SLOTS-b.active.length};}
/** Success odds before the roll (shown to the user as a range, not as a promise). */
export function programmeOdds(p:Player,missed=0){
 const head=p.potential-p.rating;
 const base=.5+(p.age<=21?.15:p.age<=24?.05:p.age>=29?-.2:0)+(head>=5?.1:head<=0?-.35:0)-missed*.12;
 return Math.max(.05,Math.min(.85,base));
}
export function enrolProgramme(g:Game,pid:string,kind:ProgrammeKind):Game{
 if(g.career?.mode==='owner'||g.career?.clubJob===null)throw Error('프로팀 감독직에서 특별 육성 프로그램을 운영할 수 있습니다.');
 const def=PROGRAMMES[kind];if(!def)throw Error('프로그램 종류를 확인하세요.');
 const p=g.players.find(x=>x.id===pid&&x.teamId===g.teamId);if(!p)throw Error('내 구단 선수를 선택하세요.');
 if(p.injury)throw Error('부상 선수는 등록할 수 없습니다.');
 if(kind==='keeping'?p.pos!=='GK':p.pos==='GK'&&def.group!=='physical')throw Error('이 선수의 포지션에 맞지 않는 프로그램입니다.');
 const b=book(g);if(b.active.some(x=>x.player===pid))throw Error('이미 프로그램에 참여 중인 선수입니다.');
 if(b.active.length>=PROGRAMME_SLOTS)throw Error(`특별 육성 프로그램 정원(${PROGRAMME_SLOTS}명)이 찼습니다.`);
 if(!g.career?.sandbox&&g.balance<def.weekly*def.weeks)throw Error('프로그램 전체 비용을 낼 현금이 부족합니다.');
 const seq=b.seq+1,item:Programme={id:'dp'+seq,player:pid,kind,start:g.day,end:addDays(g.day,def.weeks*7),weekly:def.weekly,done:0,missed:0,paid:0,last:g.day,reports:[]};
 return {...g,programmes:{...b,seq,active:[...b.active,item]}};
}
export function cancelProgramme(g:Game,id:string):Game{
 const b=book(g),item=b.active.find(x=>x.id===id);if(!item)throw Error('진행 중인 프로그램이 아닙니다.');
 return {...g,programmes:{...b,active:b.active.filter(x=>x.id!==id),history:[{...item,outcome:'none' as const,closed:g.day,gain:0},...b.history].slice(0,30)}};
}
/** Daily: weekly reports, fee and training hours; the result at the end. */
export function settleProgrammes(g:Game):Game{
 const b=g.programmes;if(!b?.active.length)return g;
 let out:Game={...g,players:g.players},active:Programme[]=[],history=[...b.history];
 const msgs:[string,string][]=[];
 for(const item0 of b.active){
  let item={...item0,reports:[...item0.reports]};const def=PROGRAMMES[item.kind];
  while(addDays(item.last,7)<=out.day&&item.reports.length<def.weeks){
   const day=addDays(item.last,7),p=out.players.find(x=>x.id===item.player);
   const note:'ok'|'injured'|'away'=!p||p.teamId!==out.teamId?'away':p.injury?'injured':'ok';
   if(note==='away'){item.reports.push({day,week:item.reports.length+1,progress:Math.round(item.done/def.weeks*100),note});item.last=day;break;}
   if(note==='ok'){item.done++;
    // the programme takes its hours from that week's training time
    out.players=out.players.map(x=>x.id===item.player?{...x,growth:{...x.growth,h:{w:weekKey(day),u:Math.round((hoursUsed(x,day)+def.hours)*10)/10}}}:x);}
   else item.missed++;
   if(!out.career?.sandbox){out.balance-=item.weekly;recordCash(out,-item.weekly,'staff','특별 육성 프로그램',true);}
   item.paid+=item.weekly;item.last=day;item.reports.push({day,week:item.reports.length+1,progress:Math.round(item.done/def.weeks*100),note});
  }
  const p=out.players.find(x=>x.id===item.player),gone=!p||p.teamId!==out.teamId;
  if(!gone&&item.reports.length<def.weeks){active.push(item);continue;}
  // result: fixed roll per programme
  let outcome:ProgrammeOutcome='none',gain=0;
  if(!gone&&p){
   const odds=programmeOdds(p,item.missed),roll=(hash(item.id+item.player+item.start)%1000)/1000;
   outcome=roll<odds?'success':roll<odds+.25?'partial':'none';
   gain=outcome==='success'?3:outcome==='partial'?1.5:0;
   if(gain){const grp=def.group,up=outcome==='success'&&relevantGroup(p,grp)&&p.rating<p.potential?1:0;
    out.players=out.players.map(x=>x.id===p.id?{...x,rating:x.rating+up,growth:{...x.growth,a:{...x.growth?.a,[grp]:Math.round(Math.min(15,(x.growth?.a?.[grp]||0)+gain-(up?1:0))*10)/10}}}:x);}
   msgs.push([`${def.label} 종료 · ${OUTCOME_LABEL[outcome]}`,`${p.name}: ${GROUP_LABEL[def.group]} ${gain?'+'+gain:'변화 없음'} · 참여 ${item.done}/${def.weeks}주`]);
  }
  history=[{...item,outcome,closed:out.day,gain},...history].slice(0,30);
 }
 out={...out,programmes:{...b,active,history}};
 for(const [t,body] of msgs)out=notify(out,t,body);
 return out;
}
