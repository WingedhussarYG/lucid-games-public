// Independent round-robin development leagues. These never consume the senior game RNG.
import {z} from 'zod';
import type {Game,Player} from './baseball-types';
const count=z.number().int().nonnegative().max(99999),id=z.string().max(220);
const line=z.object({id,level:z.string().max(16),g:count,pa:count,h:count,hr:count,outs:count,k:count,er:count});
const record=z.object({club:id,level:z.string().max(16),w:count,l:count,d:count,rf:count,ra:count});
const fixture=z.object({day:z.string().max(10),level:z.string().max(16),home:id,away:id,a:count,h:count});
export const farmSchema=z.object({year:count,club:id,day:z.string().max(10),lines:z.array(line).max(12000),
 table:z.array(record).max(500).optional(),results:z.array(fixture).max(320).optional()});
type Row=z.infer<typeof record>;
const key=(id:string,level:string)=>id+'|'+level;
const pitching=(p:Player)=>p.pos==='SP'||p.pos==='RP';
function seed(s:string){let n=123;for(const a of s)n=Math.imul(n^a.charCodeAt(0),16777619);return n>>>0;}
const levels=['AAA','AA','A','Rookie','reserve'];
export function farmDay(g:Game){
 const club=g.career.clubJob||'';
 if(!g.farm||g.farm.year!==g.year)g.farm={year:g.year,day:'',club,lines:[]};
 const log=g.farm;log.club=club;
 if(g.day<=log.day||g.day<g.year+'-04-01'||g.day>g.year+'-09-22')return;
 log.day=g.day;
 const date=Math.floor(Date.parse(g.day)/86400000);
 if((date+4)%7===1)return;
 const round=date-Math.floor((date+3)/7);
 const rosters=new Map<string,Player[]>(),stats=new Map(log.lines.map(r=>[key(r.id,r.level),r]));
 const table=log.table??=[],results=log.results??=[];
 const ranks=new Map(table.map(r=>[key(r.club,r.level),r]));
 const leagues=new Map<string,string[]>();
 for(const t of g.teams)if(t.league!=='NAT'){
  const league=leagues.get(t.league)||[];league.push(t.id);leagues.set(t.league,league);
 }
 for(const p of g.players){
  if(p.internationalOnly||!levels.includes(p.level)||p.team==='FA'||p.returnDate||p.injuryUntil>g.day)continue;
  const k=key(p.team,p.level),r=rosters.get(k)||[];r.push(p);rosters.set(k,r);
 }
 function sheet(club:string,level:string){
  const k=key(club,level);
  let row=ranks.get(k);
  if(!row){row={club,level,w:0,l:0,d:0,rf:0,ra:0};ranks.set(k,row);table.push(row);}
  const pool=rosters.get(k)||[],start=pool.filter(p=>p.pos==='SP'),pens=pool.filter(p=>p.pos==='RP');
  const rotate=(a:Player[],i:number)=>a.length?a.slice(i%a.length).concat(a.slice(0,i%a.length)):[];
  const bats=rotate(pool.filter(p=>!pitching(p)),round).slice(0,9);
  const arms=[rotate(start,round)[0],...rotate(pens,round*3).slice(0,3)];
  const used=new Set<string>();
  function stat(p:Player|undefined){
   if(!p)return;
   const k=key(p.id,level);let v=stats.get(k);
   if(!v){v={id:p.id,level,g:0,pa:0,h:0,hr:0,outs:0,k:0,er:0};log.lines.push(v);stats.set(k,v);}
   if(!used.has(k)){v.g++;used.add(k);}
   return v;
  }
  return {row,bats,arms,stat};
 }
 type Side=ReturnType<typeof sheet>;
 // Sparse rosters use an uncredited replacement in a vacant spot, never a first-team player.
 function attack(team:Side,def:Side,roll:()=>number){
  let index=0,runs=0;
  for(let inning=0;inning<9;inning++){
   const arm=def.arms[Math.max(0,inning-5)],pitch=def.stat(arm);
   let outs=0,bases=0;
   for(let plate=0;outs<3&&plate<32;plate++){
    const bat=team.bats[index++%9],hit=team.stat(bat);
    if(hit)hit.pa++;
    const chance=.25+((bat?.contact??52)-(arm?.control??52))*.0026;
    if(roll()<chance){
     const hr=roll()<.108+((bat?.power??52)-(arm?.stuff??52))*.0017;
     if(hit){hit.h++;if(hr)hit.hr++;}
     const advance=hr?4:roll()<.22?2:1;
     bases=((bases<<1)|1)<<(advance-1);
     for(let over=bases>>3;over;over>>=1)if(over&1){runs++;if(pitch)pitch.er++;}
     bases&=7;
    }else{
     outs++;const strike=roll()<.28+((arm?.stuff??52)-(bat?.eye??52))*.003;
     if(pitch){pitch.outs++;if(strike)pitch.k++;}
    }
   }
  }
  return runs;
 }
 function result(row:Row,rf:number,ra:number){row.rf+=rf;row.ra+=ra;if(rf>ra)row.w++;else if(rf<ra)row.l++;else row.d++;}
 for(const clubs of leagues.values())for(const level of levels){
  const ids=clubs.filter(c=>rosters.has(key(c,level))||ranks.has(key(c,level))).sort();
  if(ids.length<2)continue;
  if(ids.length%2)ids.push('');
  const fixed=ids.shift()!,n=ids.length,turn=round%n;
  const order=[fixed,...ids.slice(turn),...ids.slice(0,turn)];
  for(let i=0;i<order.length/2;i++){
   let home=order[i],away=order[order.length-i-1];if(!home||!away)continue;
   if((Math.floor(round/n)+(i?i:turn))%2)[home,away]=[away,home];
   const one=sheet(home,level),two=sheet(away,level);
   let state=seed(g.day+level+home+away);
   const roll=()=>((state=(Math.imul(state,1664525)+1013904223)>>>0)/4294967296);
   const a=attack(two,one,roll),h=attack(one,two,roll);
   result(one.row,h,a);result(two.row,a,h);
   results.push({day:g.day,level,home,away,a,h});
  }
 }
 if(results.length>320)results.splice(0,results.length-320);
 if(log.lines.length>12000)log.lines=log.lines.sort((a,b)=>b.g-a.g).slice(0,12000);
}
export function farmReport(g:Game,club:string){
 const log=g.farm,league=g.teams.find(t=>t.id===club)?.league;
 if(!log||!league||log.year!==g.year)return [];
 const members=new Map(g.teams.filter(t=>t.league===league).map(t=>[t.id,t.short]));
 return levels.flatMap(level=>{
  const table=(log.table||[]).filter(r=>r.level===level&&members.has(r.club));
  const pct=(r:Row)=>r.w/Math.max(1,r.w+r.l);
  table.sort((a,b)=>pct(b)-pct(a)||(b.rf-b.ra)-(a.rf-a.ra)||a.club.localeCompare(b.club));
  const index=table.findIndex(r=>r.club===club);
  if(index<0)return [];
  const r=table[index],last=[...(log.results||[])].reverse().find(v=>v.level===level&&(v.home===club||v.away===club));
  return [{level,table,members,summary:'#'+(index+1)+'/'+table.length+' · '+r.w+' W '+r.l+' L '+r.d+' D'+(last?' · '+last.day+' '+members.get(last.away)+' '+last.a+'–'+last.h+' '+members.get(last.home):'')}];
 });
}
export function farmLine(g:Game,p:Player){
 const v=g.farm?.year===g.year?g.farm.lines.find(v=>v.id===p.id&&v.level===p.level):undefined;
 if(!v)return '0 G';
 return v.g+' G · '+(v.outs?Math.floor(v.outs/3)+'.'+v.outs%3+' IP · '+v.k+' K · '+(v.er*27/v.outs).toFixed(2)+' ERA':v.pa+' PA · '+v.h+' H · '+v.hr+' HR');
}
