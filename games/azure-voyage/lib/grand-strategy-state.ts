import {z} from 'zod';
import {ports} from './world.ts';
import {products} from './commodities.ts';
const cash=z.number().int().min(0).max(9e12),count=z.number().int().min(0).max(Number.MAX_SAFE_INTEGER),score=z.number().min(0).max(100),id=z.string().min(1).max(60);
export const strategyRoles=['merchant','privateer','charter','admiral','governor','minister','sovereign'] as const;
export const strategyRoleNames={merchant:'상인·제독',privateer:'사략 제독',charter:'왕실 특허 상인',admiral:'국가 해군 지휘관',governor:'식민지 총독',minister:'왕실 고위 대신',sovereign:'독립국 통치자'};
export const strategyPolicyNames={balanced:'균형 정책',commerce:'통상 정책',naval:'해군 정책',protection:'보호무역 정책'};
export const strategyTreatyNames={none:'협정 없음',access:'항구 사용권',trade:'무역 특권',alliance:'방위 동맹'};
export const strategySubjectNames={none:'독립 외교',protectorate:'보호국',tributary:'조공국',vassal:'속국'};
export const strategyColonyNames=['발견','탐사','교역권','교역 거점','자치 통치권'];
export const strategyMissionNames={trade:'국가 교역 후원',explore:'해외 조사 원정',escort:'해상 안전 확보',develop:'거점 개발 후원'};
// The state founded through the independence agreement. Every other polity exists from the start.
// How busy the other nations are. A save without the field plays as `normal`.
export const strategyIntensities=['calm','normal','stormy'] as const;
export const strategyProposalNames={alliance:'방위 동맹',trade:'무역 특권',join:'참전 요청'};
export const warMissionNames={supply:'전시 물자 수송',runner:'해상 봉쇄 돌파',escort:'적국 함대 격퇴'};
export const strategyNewsKinds=['war','join','refuse','peace','cession','occupation','alliance','trade','break','tension','proposal'] as const;
export const PLAYER_STATE='플레이어 독립국';
const portId=z.number().int().min(0).max(ports.length-1),goodId=z.number().int().min(0).max(products.length-1);
const nation=z.object({id,legacy:id,active:z.boolean(),treasury:cash,tradeIncome:cash.default(0),army:score,navy:score,stability:score,policy:z.enum(['balanced','commerce','naval','protection']),income:z.number().int(),expense:count,overlord:id.nullable(),subject:z.enum(['none','protectorate','tributary','vassal'])});
const territory=z.object({port:portId,owner:id,controller:id.nullable(),region:id,population:count,development:z.number().int().min(1).max(5),supply:score,prosperity:score,unrest:score,garrison:score,blockade:id.nullable(),resource:goodId});
const relation=z.object({a:id,b:id,value:z.number().min(-100).max(100),treaty:z.enum(['none','access','trade','alliance']),truceUntil:count,asked:count.optional()});
const war=z.object({id,a:id,b:id,started:count,score:z.number().min(-100).max(100),target:portId.nullable(),wearyA:score.optional(),wearyB:score.optional(),joined:id.optional()});
const colony=z.object({port:portId,nation:id,stage:z.number().int().min(0).max(4),supplies:score,unrest:score,investment:cash,leaseUntil:count,governor:z.boolean()});
const company=z.object({id,name:z.string().min(1).max(32),fleetId:id,nation:id,from:portId,to:portId,good:goodId,capital:cash,stock:count,basis:cash,location:portId,target:portId,arrives:count,km:z.number().nonnegative(),running:z.boolean(),recall:z.boolean(),profit:z.number().int().min(-9e12).max(9e12),trips:count,status:z.string().max(100),ledger:z.array(z.object({month:count,port:portId,kind:z.enum(['buy','sell','cost','loss','deposit']),qty:count,amount:z.number().int()})).max(24)});
const mission=z.object({id,nation:id,kind:z.enum(['trade','explore','escort','develop']),start:count,goal:count,reward:cash,expires:count,claimed:z.boolean()});
// Everything below was added later. It stays optional, and outside the older lists, so that earlier
// saves load unchanged and an earlier release can still read a save written by this one.
const proposal=z.object({id,from:id,to:id,kind:z.enum(['alliance','trade','join']),month:count,expires:count,war:id.optional()});
const warMission=z.object({id,nation:id,kind:z.enum(['supply','runner','escort']),war:id,enemy:id,port:portId.nullable(),progress:count,bought:count,goal:count,reward:cash,expires:count,claimed:z.boolean()});
const flow=z.object({from:portId,to:portId,qty:count});
const event=z.object({month:count,text:z.string().max(220),kind:z.enum(strategyNewsKinds).optional(),a:id.optional(),b:id.optional(),port:portId.optional()});
const office=z.object({nation:id,role:z.enum(strategyRoles),port:portId.nullable()});
export const grandStrategySchema=z.object({version:z.literal(1),month:count,lastAt:count,paused:z.boolean(),skipped:count,seed:count,nations:z.array(nation).max(80),territories:z.record(territory),relations:z.array(relation).max(2000),wars:z.array(war).max(8),colonies:z.array(colony).max(8),companies:z.array(company).max(4),missions:z.array(mission).max(12),commission:office,previous:office.nullable().optional(),ruler:id.optional(),navalWins:count,developmentWork:count,raids:z.record(count),events:z.array(event).max(40),intensity:z.enum(strategyIntensities).optional(),proposals:z.array(proposal).max(6).optional(),warMissions:z.array(warMission).max(6).optional(),flows:z.array(flow).max(8).optional()}).superRefine((g,ctx)=>{
 const ids=new Set(g.nations.map(n=>n.id)),bad=()=>ctx.addIssue({code:'custom',message:'국가 명령의 대상과 수치를 확인하세요.'});
 if(ids.size!==g.nations.length||!ids.has(g.commission.nation)||g.ruler!==undefined&&!ids.has(g.ruler)||Object.keys(g.territories).length>ports.length)bad();
 for(const n of g.nations){if(!['독립','베네치아','프랑스','스페인','포르투갈','잉글랜드','네덜란드','오스만','중국','일본','한국','해적','집행 전단'].includes(n.legacy))bad();if(n.overlord&&(!ids.has(n.overlord)||n.overlord===n.id))bad();}
 for(const [key,t] of Object.entries(g.territories))if(String(t.port)!==key||!ids.has(t.owner)||t.controller&&!ids.has(t.controller)||t.blockade&&!ids.has(t.blockade))bad();
 if(g.commission.port!==null&&!g.territories[g.commission.port])bad();
 const relationKeys=new Set<string>();for(const r of g.relations){const key=[r.a,r.b].sort().join(':');if(!ids.has(r.a)||!ids.has(r.b)||r.a===r.b||relationKeys.has(key))bad();relationKeys.add(key);}
 const warKeys=new Set<string>();for(const w of g.wars){const key=[w.a,w.b].sort().join(':');if(!ids.has(w.a)||!ids.has(w.b)||w.a===w.b||(w.target!==null&&!g.territories[w.target])||warKeys.has(key))bad();warKeys.add(key);}
 for(const c of g.colonies)if(!ids.has(c.nation)||!g.territories[c.port])bad();
 if(new Set(g.colonies.map(c=>c.port)).size!==g.colonies.length||new Set(g.companies.map(c=>c.fleetId)).size!==g.companies.length||new Set(g.companies.map(c=>c.id)).size!==g.companies.length)bad();
 for(const c of g.companies)if(!ids.has(c.nation)||!g.territories[c.from]||!g.territories[c.to]||c.from===c.to||![c.from,c.to].includes(c.location)||![c.from,c.to].includes(c.target)||c.stock>100000)bad();
 for(const m of g.missions)if(!ids.has(m.nation))bad();
 for(const p of g.proposals??[])if(!ids.has(p.from)||!ids.has(p.to)||p.from===p.to)bad();
 for(const m of g.warMissions??[])if(!ids.has(m.nation)||!ids.has(m.enemy)||m.port!==null&&!g.territories[m.port])bad();
 for(const f of g.flows??[])if(!g.territories[f.from]||!g.territories[f.to])bad();
});
export type GrandStrategy=z.infer<typeof grandStrategySchema>;
export type StrategicNation=GrandStrategy['nations'][number];
export type StrategicTerritory=GrandStrategy['territories'][string];
export type StrategyCompany=GrandStrategy['companies'][number];
export type StrategyState={sandbox?:boolean;grandStrategy?:GrandStrategy|null;nationality?:string;reputations?:Record<string,number|undefined>};
export const grandStrategyFields={grandStrategy:grandStrategySchema.nullable().default(null)};
export const STRATEGY_MONTH_MS=30*10000,MAX_STRATEGY_CATCHUP=3;
export type StrategyOffice=GrandStrategy['commission'];
// `previous` is the one office a player can return to. `ruler` marks a separate ruler record;
// lib/ruler-record.ts removes it from every other record before any command runs.
export const canRule=(g:GrandStrategy,nation:string)=>nation===PLAYER_STATE||!!g.ruler&&nation===g.ruler;
export const playerRules=(g:GrandStrategy,nation:string)=>!!g.ruler&&nation===g.ruler||g.commission.role==='sovereign'&&nation===g.commission.nation;
// The office the player holds right now, for decisions that wait for the player.
export const leads=(g:GrandStrategy,nation:string)=>g.commission.nation===nation&&g.commission.role==='sovereign';
export const ministers=(g:GrandStrategy,nation:string)=>g.commission.nation===nation&&strategyRoles.indexOf(g.commission.role)>=5;
export const strategyOf=(s:StrategyState)=>s.grandStrategy??null;
