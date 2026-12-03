import personNationalities from './data/nationality-overrides.json';
import headStaff from './data/staff-heads.json';
import {ensureGameBoard,boardAction} from './board-adapter';
import {postMoney} from './finance';
import type {GameState,Staff} from './types';
import {STAFF_JOBS} from './rules';
import {compactCareer} from './player-event-facts';
const today=(s:GameState)=>new Date(Date.UTC(s.year,0,1)+s.day*86400000);
export const staffCapacity=(job:string)=>job==='코치'?5:1;
export function severance(s:GameState,p:Staff){const remaining=p.contractEnd?Math.max(0,(Date.parse(p.contractEnd)-today(s).getTime())/86400000):30;return Math.round(p.salary*remaining/365);}
// Adapt the imported roster to the requested in-game positions once per career.
export const medicalRole=(job:string)=>job==='의료 책임자'?'medical_head':job==='피지컬·재활'?'medic':job==='감독'?'manager':job==='코치'?'coach':'operations';
// Every load path runs this, so it also compacts older saves (see compactCareer).
export function normaliseStaff(s:GameState){compactCareer(s);for(const p of s.staff)p.role=medicalRole(p.job);ensureGameBoard(s);for(const p of s.players){const n=(personNationalities as Record<string,{countryCode:string;nationality:string}>)[p.id];if(n&&!p.fictional)Object.assign(p,n);}if(s.staffPolicy===2)return s;for(const p of headStaff)if(!s.staff.some(x=>x.id===p.id))s.staff.push(structuredClone(p));const counts=new Map<string,number>();for(const p of [...s.staff].sort((a,b)=>b.rating-a.rating)){if(!p.team||p.team.startsWith('national:'))continue;const key=p.team+'|'+p.job,n=counts.get(key)||0;if(n>=staffCapacity(p.job)){p.team='';p.contractEnd=null;p.contractLabel='자유계약';}else counts.set(key,n+1);}for(const p of s.staff)p.role=medicalRole(p.job);s.staffPolicy=2;return s;}
export function hireQuote(s:GameState,id:string,job:string){const candidate=s.staff.find(p=>p.id===id),position=STAFF_JOBS.find(p=>p.name===job);if(!candidate||!position||candidate.team===s.club||candidate.team.startsWith('national:'))throw Error('채용할 인재와 보직을 선택하세요.');const incumbents=s.staff.filter(p=>p.team===s.club&&p.job===job);if(job==='코치'&&incumbents.length>=5)throw Error('코치는 최대 5명입니다. 기존 코치의 계약을 먼저 해지하세요.');const replaced=job==='코치'?[]:incumbents;const salary=candidate.salary,signing=Math.round(salary*.5),termination=replaced.reduce((n,p)=>n+severance(s,p),0);return {candidate,replaced,salary,signing,termination,total:signing+termination};}
function pay(s:GameState,cost:number,label:string){if(!s.sandbox&&s.cash<cost)throw Error('계약 정산 예산이 부족합니다.');postMoney(s,-cost,label,'staffContract');}
function release(p:Staff){p.team='';p.contractEnd=null;p.contractLabel='자유계약';}
export function hireStaff(s:GameState,id:string,job:string,board=false){const q=hireQuote(s,id,job);if(!board&&s.mode==='manager'){boardAction(s,{type:'boardRequest',kind:'staff',key:id+'|'+job,amount:q.salary,name:q.candidate.handle});return q;}if(!board&&s.mode==='owner'&&!['단장','감독','수석코치','수석 스카우트','의료 책임자','운영 책임자'].includes(job))throw Error('구단주는 분야별 책임자를 선임하고 실무진은 감독에게 맡깁니다.');pay(s,q.total,q.candidate.handle+' · 채용 및 교체 정산');q.replaced.forEach(release);Object.assign(q.candidate,{team:s.club,job,role:medicalRole(job),salary:q.salary,contractEnd:(s.year+1)+'-11-16',contractLabel:(s.year+1)+'-11-16'});s.news.unshift({day:s.day,text:q.candidate.handle+' · '+job+' 채용'});s.news=s.news.slice(0,80);return q;}
export function dismissStaff(s:GameState,id:string){const p=s.staff.find(p=>p.id===id&&p.team===s.club);if(!p)throw Error('우리 구단의 스태프만 계약 해지할 수 있습니다.');const cost=severance(s,p);pay(s,cost,p.handle+' · 스태프 계약 해지');release(p);s.news.unshift({day:s.day,text:p.handle+' · 스태프 계약 해지'});s.news=s.news.slice(0,80);return cost;}
