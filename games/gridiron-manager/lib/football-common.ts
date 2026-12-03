import {selectionHealthy} from './injury-status';
import type {Game,Player,Position,Stats,Tactics,Team} from './football-types';
export const POSITIONS:Position[]=['QB','RB','WR','TE','OT','OG','C','DL','LB','CB','S','K','P'];
export const POSITION_NAMES:Record<Position,string>={QB:'쿼터백',RB:'러닝백',WR:'와이드 리시버',TE:'타이트엔드',OT:'오펜시브 태클',OG:'오펜시브 가드',C:'센터',DL:'디펜시브 라인',LB:'라인배커',CB:'코너백',S:'세이프티',K:'키커',P:'펀터'};
export const OFFENSE:Position[]=['C','OG','OG','OT','OT','QB','RB','TE','WR','WR','WR'];
export const DEFENSE:Position[]=['DL','DL','DL','DL','LB','LB','LB','CB','CB','S','S'];
export const ADJACENT:Record<Position,Position[]>={QB:['RB','WR'],RB:['WR','TE'],WR:['RB','TE'],TE:['WR','OT'],OT:['OG','C'],OG:['C','OT'],C:['OG','OT'],DL:['LB','OT'],LB:['DL','S'],CB:['S','WR'],S:['CB','LB'],K:['P'],P:['K']};
export function blankStats():Stats{return {games:0,snaps:0,passAtt:0,passCmp:0,passYds:0,passTD:0,interceptions:0,rushAtt:0,rushYds:0,rushTD:0,targets:0,receptions:0,recYds:0,recTD:0,tackles:0,sacks:0,defInt:0,fumbles:0,fgAtt:0,fg:0,xpAtt:0,xp:0,punts:0,puntYds:0,returnYds:0,returnTD:0};}
export const clamp=(v:number,lo=0,hi=100)=>Math.min(hi,Math.max(lo,v));
export function rand(state:{seed:number}){state.seed=(Math.imul(state.seed,1664525)+1013904223)>>>0;return state.seed/4294967296;}
export function hash(s:string){let v=2166136261;for(const c of s)v=Math.imul(v^c.charCodeAt(0),16777619);return v>>>0;}
export function addDays(s:string,n:number){const d=new Date(s+'T12:00:00Z');d.setUTCDate(d.getUTCDate()+n);return d.toISOString().slice(0,10);}
export function daysBetween(a:string,b:string){return Math.round((Date.parse(b)-Date.parse(a))/86400000);}
export function money(n:number){return '$'+((n===0?0:n)/1000000).toLocaleString('en-US',{maximumFractionDigits:2})+'M';}
export function teamOf(g:Game,id=g.teamId){const t=g.teams.find(t=>t.id===id);if(!t)throw Error('팀 정보를 찾을 수 없습니다.');return t;}
export function news(g:Game,text:string){g.news.unshift({date:g.day,text});g.news=g.news.slice(0,150);}
export function defaultTactics():Tactics{return {offense:'Shotgun',defense:'Nickel',style:'balanced',coverage:'zone',tempo:'normal',fourth:'balanced',depth:{}};}
export function available(p:Player,day:string,g?:Game){return p.status==='active'&&(g?selectionHealthy(g,p):(!p.injuryUntil||p.injuryUntil<=day));}
export function readiness(p:Player,pos=p.pos){return p.rating*.25+p.fitness*.55+p.sharpness*.20+(p.skills[pos]??(p.pos===pos?100:25))*.15-(p.fitness<55?20:0);}
export function lineup(g:Game,t:Team,defense=false){let roles=defense?[...DEFENSE]:[...OFFENSE];if(!defense&&t.tactics.offense==='Empty'){roles[6]='WR';roles[7]='WR';}if(!defense&&t.tactics.offense==='I-Form')roles[10]='RB';if(!defense&&t.tactics.offense==='Singleback')roles[10]='TE';if(defense&&t.tactics.defense==='3-4')roles[3]='LB';if(defense&&t.tactics.defense==='Nickel')roles[6]='CB';if(defense&&t.tactics.defense==='Dime'){roles[5]='CB';roles[6]='CB';}const pool=g.players.filter(p=>p.team===t.id&&available(p,g.day,g)),used=new Set<string>();return roles.map(pos=>{const choices=pool.filter(p=>!used.has(p.id)).sort((a,b)=>{const depth=t.tactics.depth[pos]??[];const ia=depth.indexOf(a.id),ib=depth.indexOf(b.id);const av=(a.pos===pos?120:ADJACENT[pos].includes(a.pos)?30:0)+readiness(a,pos)+(ia>=0?500-ia*25:0);const bv=(b.pos===pos?120:ADJACENT[pos].includes(b.pos)?30:0)+readiness(b,pos)+(ib>=0?500-ib*25:0);return bv-av;});if(!choices.length)throw Error(`${t.name}: 출전 가능한 선수 11명이 필요합니다.`);used.add(choices[0].id);return choices[0].id;});}
export function autoDepth(g:Game,id=g.teamId){const t=teamOf(g,id),pool=g.players.filter(p=>p.team===id&&available(p,g.day,g));t.tactics.depth=Object.fromEntries(POSITIONS.map(pos=>[pos,pool.filter(p=>p.pos===pos).sort((a,b)=>readiness(b)-readiness(a)).map(p=>p.id)]));}
export {capUsed,AGL_CAP} from './football-cap';
export function passerRating(s:Stats,college=false){if(!s.passAtt)return 0;if(college)return (8.4*s.passYds+330*s.passTD+100*s.passCmp-200*s.interceptions)/s.passAtt;const c=(n:number)=>clamp(n,0,2.375);return (c((s.passCmp/s.passAtt-.3)*5)+c((s.passYds/s.passAtt-3)*.25)+c(s.passTD/s.passAtt*20)+c(2.375-s.interceptions/s.passAtt*25))/6*100;}
