import {z} from 'zod';

export type Sport='football'|'baseball'|'gridiron'|'racing'|'esports';
export type Care={facility:number;head:number;rehab:number};
export type Injury={event:string;athlete:string;diagnosis:string;area:string;severity:'minor'|'moderate'|'major';restriction:'limited'|'out';onset:number;baseDays:number;minimum:number;until:number;progress:number;lastRecovery:number;attentionUntil:number;protected:boolean;clearance:number};
export type Load={day:number;short:number;long:number;matchDay:number;lastEvent:string;trainingDay:number};
export type HealthState={version:1;seed:number;lastDay:number;records:Record<string,Injury>;loads:Record<string,Load>};
const finite=z.number().finite(),day=finite.int(),text=z.string().max(300);
export const injurySchema=z.object({event:text,athlete:text,diagnosis:text,area:text,severity:z.enum(['minor','moderate','major']),restriction:z.enum(['limited','out']),onset:day,baseDays:finite.positive().max(900),minimum:day,until:day,progress:finite.min(0).max(1),lastRecovery:day,attentionUntil:day,protected:z.boolean(),clearance:finite.int().min(0).max(14)});
export const healthSchema=z.object({version:z.literal(1),seed:finite,lastDay:day,records:z.record(injurySchema),loads:z.record(z.preprocess(value=>{
 // Older saves use named fields. Validate compact rows with exactly the same schema.
 if(!Array.isArray(value)||value.length!==6)return value;
 const [day,short,long,matchDay,lastEvent,trainingDay]=value;
 return {day,short,long,matchDay,lastEvent,trainingDay};
},z.object({day,short:finite,long:finite,matchDay:day,lastEvent:text,trainingDay:day})))});
export const absoluteDay=(value:string|number,year?:number)=>typeof value==='number'?Math.floor(Date.UTC(year!,0,1+value)/86400000):Math.floor(Date.parse(value.slice(0,10))/86400000);
export const healthDate=(day:number)=>new Date(day*86400000).toISOString().slice(0,10);
export const clamp=(n:number,a=0,b=1)=>Math.max(a,Math.min(b,n));
export function hash(value:string){let h=2166136261;for(const c of value)h=Math.imul(h^c.charCodeAt(0),16777619);h^=h>>>16;h=Math.imul(h,0x7feb352d);h^=h>>>15;h=Math.imul(h,0x846ca68b);return (h^(h>>>16))>>>0;}
export const draw=(key:string)=>hash(key)/4294967296;
export function medicalFactors(c:Care){const f=clamp((c.facility-1)/4),q=clamp((.6*c.head+.4*c.rehab)/100);return {incidence:Math.max(.65,1/(1+.18*f+.22*q+.10*f*q)),duration:Math.max(.70,1/(1+.15*f+.20*q+.08*f*q))};}
type Diagnosis={id:string;area:string;weight:number;days:[number,number,number];severity:Injury['severity'];restriction?:Injury['restriction'];contact?:boolean;protected?:boolean;clearance?:number};
const d=(id:string,area:string,weight:number,days:[number,number,number],severity:Injury['severity']='minor',extra:Partial<Diagnosis>={}):Diagnosis=>({id,area,weight,days,severity,...extra});
// Tunable simulation parameters. These are not individual athletes' medical histories.
export const DIAGNOSES:Record<Sport,Diagnosis[]>={
 football:[d('bruise','leg',30,[1,3,7],'minor',{contact:true}),d('muscle','thigh',42,[8,14,28],'moderate'),d('ankle','ankle',20,[7,14,35],'moderate',{contact:true}),d('fracture','leg',5,[29,45,90],'major',{contact:true,protected:true}),d('concussion','head',2,[7,14,28],'moderate',{contact:true,clearance:3}),d('acl','knee',1,[180,240,330],'major',{protected:true})],
 baseball:[d('bruise','leg',36,[2,4,7],'minor',{contact:true}),d('hamstring','thigh',23,[10,18,35],'moderate'),d('oblique','trunk',18,[10,20,35],'moderate'),d('shoulder','shoulder',16,[10,21,35],'moderate'),d('handFracture','hand',5,[30,45,75],'major',{contact:true,protected:true}),d('concussion','head',1,[7,14,28],'moderate',{contact:true,clearance:3}),d('ucl','elbow',1,[360,450,600],'major',{protected:true})],
 gridiron:[d('bruise','leg',30,[1,3,7],'minor',{contact:true}),d('muscle','thigh',27,[7,14,28],'moderate'),d('ankle','ankle',23,[7,21,60],'moderate',{contact:true}),d('shoulder','shoulder',10,[14,29,60],'moderate',{contact:true}),d('concussion','head',8,[7,14,28],'moderate',{contact:true,clearance:3}),d('acl','knee',2,[180,240,330],'major',{contact:true,protected:true})],
 racing:[d('soreness','neck',48,[3,5,10],'minor',{restriction:'limited',contact:true}),d('concussion','head',22,[7,14,28],'moderate',{contact:true,clearance:3}),d('handFracture','hand',25,[28,42,70],'major',{contact:true,protected:true}),d('fracture','leg',5,[28,49,70],'major',{contact:true,protected:true})],
 esports:[d('warning','wrist',72,[1,2,3],'minor',{restriction:'limited'}),d('strain','neck',18,[4,6,10],'minor'),d('overuse','wrist',8,[14,21,35],'moderate'),d('tendon','elbow',2,[42,60,90],'major')]
};
export function newHealth(seed:number,day:number):HealthState{return {version:1,seed:seed>>>0,lastDay:day-1,records:{},loads:{}};}
export function loadFactor(state:HealthState,id:string,day:number,fitness=100){const l=state.loads[id],gap=l?Math.max(0,day-l.day):30,short=l?l.short*Math.exp(-gap/7):0,long=l?l.long*Math.exp(-gap/28):0;const spike=long>2?Math.max(0,short/(long/4)-1)*.12:0;return clamp(.85+(100-fitness)/125+spike,.75,1.6);}
// Three decimals are far below what loadFactor can tell apart; full doubles roughly double the size of the load table in a save.
const load3=(v:number)=>Math.round(v*1000)/1000;
export function recordLoad(state:HealthState,id:string,day:number,amount:number,event:string,match=true){const l=state.loads[id]||{day,short:0,long:0,matchDay:-1,lastEvent:'',trainingDay:-1};if(l.lastEvent===event)return;const gap=Math.max(0,day-l.day);l.short=load3(l.short*Math.exp(-gap/7)+amount);l.long=load3(l.long*Math.exp(-gap/28)+amount);l.day=Math.max(day,l.day);l.lastEvent=event;if(match)l.matchDay=day;state.loads[id]=l;}
export function recoverInjury(r:Injury,day:number,care:Care){if(day<=r.lastRecovery||r.progress>=1&&r.lastRecovery>=r.until)return r;const elapsed=day-r.lastRecovery,factor=r.protected?Math.max(.90,medicalFactors(care).duration):medicalFactors(care).duration,total=r.baseDays*factor+r.clearance,completion=Math.max(r.minimum,r.lastRecovery+Math.ceil(Math.max(0,1-r.progress)*total-1e-9));r.progress=clamp(r.progress+elapsed/total);if(r.progress>1-1e-9)r.progress=1;r.lastRecovery=day;const remaining=Math.ceil(Math.max(0,1-r.progress)*total-1e-9);r.until=Math.max(r.minimum,day+remaining);if(r.progress>=1&&day>=r.minimum){r.until=completion;r.attentionUntil=completion+45;}return r;}
export const unavailable=(r:Injury|undefined,day:number)=>!!r&&day>=r.onset&&r.restriction==='out'&&(r.progress<1||r.until>day);
export const recovering=(r:Injury|undefined,day:number)=>!!r&&day>=r.onset&&(r.progress<1||r.until>day);
export function sampleInjury(state:HealthState,opts:{sport:Sport;id:string;event:string;day:number;exposure:number;rate:number;care:Care;fitness?:number;position?:string;training?:boolean}):Injury|undefined{
 const {sport,id,event,day,care}=opts,old=state.records[id];if(recovering(old,day))return;
 const key=state.seed+':'+event+':'+id,table=DIAGNOSES[sport].filter(d=>!(opts.training&&d.contact)&&!(d.id==='ucl'&&!['SP','RP','P'].includes(opts.position||'')));
 let ticket=draw(key+':diagnosis')*table.reduce((n,d)=>n+d.weight,0),diagnosis=table.at(-1)!;for(const row of table){ticket-=row.weight;if(ticket<0){diagnosis=row;break;}}
 const recurrence=old&&old.area===diagnosis.area&&old.attentionUntil>=day?1.2:1,factors=medicalFactors(care),incidence=diagnosis.contact?Math.max(.85,factors.incidence):factors.incidence;
 const p=1-Math.exp(-Math.max(0,opts.rate)*Math.max(0,opts.exposure)*loadFactor(state,id,day,opts.fitness)*recurrence*incidence);
 if(draw(key+':risk')>=p)return;
 const [lo,mode,hi]=diagnosis.days,u=draw(key+':days'),split=(mode-lo)/(hi-lo||1),baseDays=Math.round(u<split?lo+Math.sqrt(u*(hi-lo)*(mode-lo)):hi-Math.sqrt((1-u)*(hi-lo)*(hi-mode))),duration=diagnosis.protected?Math.max(.9,factors.duration):factors.duration,clearance=diagnosis.clearance||0;
 const until=day+Math.max(lo,Math.ceil(baseDays*duration))+clearance;
 return {event,athlete:id,diagnosis:diagnosis.id,area:diagnosis.area,severity:diagnosis.severity,restriction:diagnosis.restriction||'out',onset:day,baseDays,minimum:day+lo+clearance,until,progress:0,lastRecovery:day,attentionUntil:until+45,protected:!!diagnosis.protected,clearance};
}
export function applyInjury(state:HealthState,r:Injury){const old=state.records[r.athlete];if(old?.event===r.event||old&&old.onset>r.onset)return false;state.records[r.athlete]={...r};return true;}
export function migrateInjury(state:HealthState,id:string,day:number,until:number){if(state.records[id]||until<=day)return;const days=Math.min(900,until-day);state.records[id]={event:'legacy:'+id,athlete:id,diagnosis:'legacy',area:'unspecified',severity:'moderate',restriction:'out',onset:day,baseDays:days,minimum:day+days,until:day+days,progress:0,lastRecovery:day,attentionUntil:day+days+45,protected:true,clearance:0};}
export function pruneHealth(state:HealthState,day:number){for(const [id,r]of Object.entries(state.records))if(!recovering(r,day)&&r.attentionUntil<day)delete state.records[id];for(const [id,l]of Object.entries(state.loads))if(l.day<day-35)delete state.loads[id];}

export function compactHealth<T extends {managerFeatures?:{health?:HealthState}}>(game:T){
 const f=game.managerFeatures,h=f?.health;
 if(!h)return game;
 const loads=Object.fromEntries(Object.entries(h.loads).map(([key,l])=>[key,[l.day,l.short,l.long,l.matchDay,l.lastEvent,l.trainingDay]]));
 return {...game,managerFeatures:{...f,health:{...h,loads}}};
}
