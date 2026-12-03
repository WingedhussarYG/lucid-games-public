import type {Game,Stats,Team,Track} from './types';
import {TRACKS} from './data';
export const clamp=(n:number,lo=0,hi=100)=>Math.max(lo,Math.min(hi,n));
export function gameId(){if(typeof crypto.randomUUID==='function')return crypto.randomUUID();const b=crypto.getRandomValues(new Uint8Array(16));b[6]=(b[6]&15)|64;b[8]=(b[8]&63)|128;const s=Array.from(b,x=>x.toString(16).padStart(2,'0')).join('');return `${s.slice(0,8)}-${s.slice(8,12)}-${s.slice(12,16)}-${s.slice(16,20)}-${s.slice(20)}`;}
export function random(s:{seed:number}){s.seed=(Math.imul(s.seed,1664525)+1013904223)>>>0;return s.seed/4294967296;}
export function teamOf(g:Game,id=g.teamId){const t=g.teams.find(t=>t.id===id);if(!t)throw Error('팀을 찾을 수 없습니다.');return t;}
export function driverOf(g:Game,id:string){const d=g.drivers.find(d=>d.id===id);if(!d)throw Error('드라이버를 찾을 수 없습니다.');return d;}
export function trackOf(g:Game):Track{return TRACKS.find(t=>t.id===g.calendar[Math.min(g.round,g.calendar.length-1)].track)!;}
export function addDays(day:string,n:number){return new Date(Date.parse(day+'T12:00:00Z')+n*86400000).toISOString().slice(0,10);}
export function news(g:Game,text:string){g.news.unshift({day:g.day,text});g.news=g.news.slice(0,100);}
export function money(n:number){return '$'+(Math.abs(n)>=1e6?(n/1e6).toFixed(1)+'M':Math.abs(n)>=1e3?(n/1e3).toFixed(0)+'K':Math.round(n));}
export function lapTime(n:number){if(!n||!Number.isFinite(n))return '—';return `${Math.floor(n/60)}:${(n%60).toFixed(3).padStart(6,'0')}`;}
export function rankStats(a:Stats,b:Stats){if(a.points!==b.points)return b.points-a.points;for(let i=0;i<Math.max(a.finishes.length,b.finishes.length);i++){const d=(b.finishes[i]||0)-(a.finishes[i]||0);if(d)return d;}for(let i=0;i<Math.max(a.qualifyingFinishes?.length??0,b.qualifyingFinishes?.length??0);i++){const d=(b.qualifyingFinishes?.[i]||0)-(a.qualifyingFinishes?.[i]||0);if(d)return d;}return 0;}
export function teamRanking(g:Game){return [...g.teams].sort((a,b)=>rankStats(a.stats,b.stats));}
export function driverRanking(g:Game){return [...g.drivers].filter(d=>d.stats.starts>0||d.role==='race'||d.stats.points>0).sort((a,b)=>rankStats(a.stats,b.stats));}
export function staffSkill(g:Game,t:Team,role:string){const staff=g.staff.filter(s=>s.team===t.id),members=staff.filter(s=>s.role===role);let skill=members.length?members.reduce((n,s)=>n+s.skill,0)/members.length:60;if(role==='pit'){const crew=staff.filter(s=>s.role==='mechanic');if(crew.length)skill=skill*.8+crew.reduce((n,s)=>n+s.skill,0)/crew.length*.2;}return skill;}
export function driverControl(g:Game){return g.career.mode==='manager'||g.career.mode==='owner'||g.career.sandbox;}
export function ownerControl(g:Game){return g.career.mode==='owner'||g.career.sandbox;}
export function assertDriver(g:Game){if(!driverControl(g))throw Error('소유주 모드에서는 고용한 감독이 드라이버와 레이스를 운영합니다.');}
export function assertOwner(g:Game){if(!ownerControl(g))throw Error('차량 개발과 인력·시설 투자는 이사회가 담당합니다. 개발 방향을 요청할 수 있습니다.');}
export function idleOnly(g:Game){if(g.weekend&&g.weekend.stage!=='complete')throw Error('레이스 주말을 마친 뒤 변경하세요.');}
