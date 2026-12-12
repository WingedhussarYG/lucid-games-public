// Backlog DV-01 (role succession, contract and growth paths) and DV-02 (ability-specific growth with finite training
// time and recovery). Shared by the five club games; no imports. Copy to <game>/lib/development-plan.ts.
// The sport supplies roles, ability groups and its own growth curve (GrowthCurve); the same functions run for AI clubs.

// ---------- DV-01: succession ----------
export type RolePlayer={id:string;role:string;age:number;ability:number;potential:number;
 /** last day under contract; undefined = no recorded contract (treated as staying) */
 contractEnd?:string;loanUntil?:string;injuredUntil?:string;peakEnd:number};
export type RoleSlot={role:string;starters:number;label?:string};
export type Gap={when:'now'|'next';reason:'contract'|'age'|'loan'|'injury'|'depth';players:string[]};
export type Successor={id:string;now:number;potential:number;age:number;readyIn:number;path:'ready'|'develop'|'loan-out'|'convert'};
export type RolePlan={role:string;label?:string;starters:string[];gaps:Gap[];successors:Successor[];actions:('renew'|'promote'|'develop'|'recruit')[];severity:0|1|2};
export const GAP_LABEL:Record<Gap['reason'],string>={contract:'계약 만료',age:'전성기 이후 하락',loan:'임대 복귀',injury:'장기 부상',depth:'선수 수 부족'};
export const ACTION_LABEL:Record<RolePlan['actions'][number],string>={renew:'재계약 검토',promote:'내부 후보 기용',develop:'육성 계획',recruit:'영입 검토'};
export const PATH_LABEL:Record<Successor['path'],string>={ready:'바로 대체 가능',develop:'훈련·출전으로 성장', 'loan-out':'임대로 출전 경험',convert:'포지션 전환'};

/** For each role: who starts now, what goes missing this season and next (contract end, age past peak, loans ending,
 * long injuries, not enough players), internal successors with an estimated time to readiness, and suggested actions.
 * `seasonEnd` = last day of the current season, `nextEnd` = last day of the next one. `growthPerYear` = typical rating
 * gain per year for a young player in this sport (the game passes its own figure). */
export function successionPlan(players:RolePlayer[],slots:RoleSlot[],i:{today:string;seasonEnd:string;nextEnd:string;growthPerYear?:number;margin?:number}):RolePlan[]{
 const grow=i.growthPerYear??3,margin=i.margin??3;
 return slots.map(slot=>{
  const pool=players.filter(p=>p.role===slot.role).sort((a,b)=>b.ability-a.ability||a.id.localeCompare(b.id));
  const starters=pool.slice(0,slot.starters),bench=pool.slice(slot.starters),gaps:Gap[]=[];
  const leaving=(p:RolePlayer,end:string)=>!!p.contractEnd&&p.contractEnd<=end;
  const add=(when:Gap['when'],reason:Gap['reason'],ps:RolePlayer[])=>{if(ps.length)gaps.push({when,reason,players:ps.map(p=>p.id)});};
  add('now','contract',starters.filter(p=>leaving(p,i.seasonEnd)));
  add('now','loan',starters.filter(p=>p.loanUntil&&p.loanUntil<=i.seasonEnd));
  add('now','injury',starters.filter(p=>p.injuredUntil&&p.injuredUntil>i.today&&(Date.parse(p.injuredUntil)-Date.parse(i.today))/86400000>=28));
  add('next','contract',starters.filter(p=>!leaving(p,i.seasonEnd)&&leaving(p,i.nextEnd)));
  add('next','age',starters.filter(p=>p.age+1>p.peakEnd));
  if(pool.length<slot.starters)add('now','depth',pool);
  else if(pool.length<slot.starters+1)gaps.push({when:'next',reason:'depth',players:[]});
  const bar=starters.length?Math.min(...starters.map(p=>p.ability)):60;
  const successors:Successor[]=bench.map(p=>{
   const short=Math.max(0,bar-margin-p.ability),room=p.potential-p.ability;
   const readyIn=short<=0?0:room>=short?Math.ceil(short/Math.max(.5,grow*(p.age<=21?1.3:p.age<=24?1:.5))*10)/10:Infinity;
   const path:Successor['path']=readyIn===0?'ready':p.age<=21&&readyIn>1?'loan-out':'develop';
   return {id:p.id,now:p.ability,potential:p.potential,age:p.age,readyIn,path};
  }).filter(s=>Number.isFinite(s.readyIn)&&s.readyIn<=3).sort((a,b)=>a.readyIn-b.readyIn||b.potential-a.potential).slice(0,3);
  const actions:RolePlan['actions']=[];
  if(gaps.some(g=>g.reason==='contract'))actions.push('renew');
  if(successors.some(s=>s.readyIn===0))actions.push('promote');
  if(successors.some(s=>s.readyIn>0))actions.push('develop');
  if(gaps.length&&!successors.some(s=>s.readyIn<=1))actions.push('recruit');
  const severity:RolePlan['severity']=gaps.some(g=>g.when==='now')?2:gaps.length?1:0;
  return {role:slot.role,label:slot.label,starters:starters.map(p=>p.id),gaps,successors,actions,severity};
 });
}

// ---------- DV-02: ability-specific growth with a finite weekly training budget ----------
export type AbilityKind='physical'|'technical'|'mental';
export type GrowthCurve={
 /** age at which growth slows / decline starts, per ability kind (physical declines first) */
 peak:Record<AbilityKind,[number,number]>;
 /** points per 10 focused hours for a 20-year-old with plenty of room to grow */
 rate:number;
 /** yearly decline after the peak window, per kind (points per year) */
 decline:Record<AbilityKind,number>;
};
export type TrainingWeek={hours:Record<string,number>;recovery:number};
export type DevState={abilities:Record<string,number>;potential:number;age:number;fatigue:number;matchMinutes:number};
export const WEEKLY_HOURS=12;
export const KIND_LABEL:Record<AbilityKind,string>={physical:'신체',technical:'기술',mental:'정신'};
const clamp=(n:number,a=0,b=100)=>Math.max(a,Math.min(b,n));
/** Check a week plan: total hours (training + recovery) cannot exceed the budget. */
export function validateWeek(w:TrainingWeek,budget=WEEKLY_HOURS){const total=Object.values(w.hours).reduce((a,b)=>a+Math.max(0,b),0)+Math.max(0,w.recovery);if(total>budget+1e-9)throw Error(`주간 훈련 시간은 최대 ${budget}시간입니다.`);return total;}
/** Even default split over the given abilities with 2 hours of recovery. */
export function defaultWeek(keys:string[],budget=WEEKLY_HOURS):TrainingWeek{const rec=2,each=keys.length?(budget-rec)/keys.length:0;return {hours:Object.fromEntries(keys.map(k=>[k,Math.round(each*10)/10])),recovery:rec};}
/**
 * One week of development. Separate sources, as the backlog asks:
 * - training: hours on an ability grow it, scaled by age (kind-specific peak) and room to potential; fatigue lowers it;
 * - match: minutes played grow 'mental' abilities a little (experience) and add fatigue;
 * - ageing: past the kind's peak window abilities decline each week whatever the training (training only slows it).
 * Recovery hours remove fatigue; high fatigue raises the injury `risk` the game may use. Returns the new state and a
 * per-source breakdown (so a report can show where the change came from). Pure: AI and user call the same function.
 */
export function developWeek(s:DevState,kinds:Record<string,AbilityKind>,w:TrainingWeek,c:GrowthCurve){
 const trainingHours=validateWeek(w)-Math.max(0,w.recovery);
 const room=clamp((s.potential-avg(s.abilities))/20,0,1.2),tired=clamp(1-s.fatigue/120,.3,1);
 const out:Record<string,number>={},src={training:0,match:0,ageing:0};
 for(const [k,v] of Object.entries(s.abilities)){
  const kind=kinds[k]||'technical',[p0,p1]=c.peak[kind];
  const ageF=s.age<p0?1.15-Math.max(0,s.age-17)*.03:s.age<=p1?.45:.05;
  const t=(w.hours[k]||0)/10*c.rate*ageF*room*tired*(v<s.potential?1:.2);
  const m=kind==='mental'?Math.min(90,s.matchMinutes)/90*.05:0;
  const a=s.age>p1?-c.decline[kind]/52*(1-Math.min(.5,(w.hours[k]||0)/20)):0;
  out[k]=Math.round(clamp(v+t+m+a)*100)/100;src.training+=t;src.match+=m;src.ageing+=a;
 }
 const fatigue=clamp(s.fatigue+trainingHours*1.6+s.matchMinutes*.12-w.recovery*6-4);
 return {state:{...s,abilities:out,fatigue,matchMinutes:0},sources:src,risk:fatigue>70?(fatigue-70)/100:0};
}
const avg=(r:Record<string,number>)=>{const v=Object.values(r);return v.length?v.reduce((a,b)=>a+b,0)/v.length:0;};
