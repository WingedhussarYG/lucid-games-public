// Independent development schedule. No major-league stats, cash or match RNG writes.
import {z} from 'zod';
import type {Game,Player} from './baseball-types';
const count=z.number().int().nonnegative().max(99999);
const line=z.object({id:z.string().max(220),level:z.string().max(16),g:count,pa:count,h:count,hr:count,outs:count,k:count,er:count});
export const farmSchema=z.object({year:count,club:z.string().max(220),day:z.string().max(10),lines:z.array(line).max(400)});
export function farmDay(g:Game){
 const club=g.career.clubJob;if(!club)return;
 if(!g.farm||g.farm.year!==g.year||g.farm.club!==club)g.farm={year:g.year,day:'',club,lines:[]};
 const log=g.farm;
 if(g.day<=log.day||g.day<g.year+'-04-01'||g.day>g.year+'-09-22')return;
 log.day=g.day;
 const date=Math.floor(Date.parse(g.day)/86400000);
 if((date+4)%7===1)return;
 const roster=g.players.filter(p=>p.team===club&&!p.internationalOnly&&['AAA','AA','A','Rookie','reserve'].includes(p.level)&&(!p.injuryUntil||p.injuryUntil<=g.day)&&!p.returnDate);
 const seed=(s:string)=>{let n=123;for(const a of s)n=Math.imul(n^a.charCodeAt(0),16777619);return n>>>0;};
 for(const level of new Set(roster.map(p=>p.level))){
  const team=roster.filter(p=>p.level===level);
  const pick=(role:string)=>team.filter(p=>role==='BAT'?!['SP','RP'].includes(p.pos):p.pos===role).sort((a,b)=>seed(a.id+g.day)-seed(b.id+g.day));
  const starters=pick('SP').sort((a,b)=>a.id.localeCompare(b.id));
  const arms=starters.length?[starters[(date+4-Math.floor((date+4)/7))%starters.length]]:[];
  for(const p of [...pick('BAT').slice(0,9),...arms,...pick('RP').slice(0,3)]){
   let n=seed(g.day+level+p.id);const roll=()=>((n=Math.imul(n,1664525)+1013904223>>>0)/4294967296);
   let v=log.lines.find(v=>v.id===p.id&&v.level===level);
   if(!v){v={id:p.id,level,g:0,pa:0,h:0,hr:0,outs:0,k:0,er:0};log.lines.push(v);}
   const opponent=({AAA:64,AA:57,A:50,Rookie:44,reserve:57} as Record<string,number>)[level];
   v.g++;
   if(['SP','RP'].includes(p.pos)){
    const outs=p.pos==='SP'?12+Math.floor(roll()*9):2+Math.floor(roll()*4);v.outs+=outs;
    for(let i=0;i<outs;i++){if(roll()<.27+(p.stuff-opponent)*.003)v.k++;if(roll()<.16+(opponent-p.control)*.002)v.er++;}
   }else{
    const pa=3+Math.floor(roll()*3);v.pa+=pa;
    for(let i=0;i<pa;i++)if(roll()<.245+(p.contact-opponent)*.0024){v.h++;if(roll()<.11+(p.power-opponent)*.002)v.hr++;}
   }
  }
 }
 if(log.lines.length>400)log.lines=log.lines.filter(v=>roster.some(p=>p.id===v.id)||v.g>=10).slice(-400);
}
export function farmLine(g:Game,p:Player){
 const v=g.farm?.year===g.year&&g.farm.club===p.team?g.farm.lines.find(v=>v.id===p.id&&v.level===p.level):undefined;
 if(!v)return ['SP','RP'].includes(p.pos)?'0 G · 0.0 IP · 0 K':'0 G · 0 PA · 0 HR';
 return v.g+' G · '+(v.outs?Math.floor(v.outs/3)+'.'+v.outs%3+' IP · '+v.k+' K · '+(v.er*27/v.outs).toFixed(2)+' ERA':v.pa+' PA · '+v.h+' H · '+v.hr+' HR');
}
