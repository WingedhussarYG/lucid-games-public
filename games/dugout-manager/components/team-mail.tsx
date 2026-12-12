'use client';
import {useMemo} from 'react';
import {useLanguage,localiseText} from './language-provider';
import {lexicon} from './market-words';
import './calendar-strip.css';
import {knowledge} from '@/lib/scouting';
const sport:string='D',goals:Record<string,number>={SP:5,RP:7,C:2,'1B':1,'2B':1,'3B':1,SS:1,LF:1,CF:1,RF:1,DH:1};
const assess=(g:any,p:any,prospect:any):any=>knowledge(g,p);
const unit=(p:any):any=>p.pos;
const group=(p:any):any=>['AAA','AA','A','Rookie','reserve'].includes(p.level)?p.level:'';
const expiry=(g:any,p:any,terms:any,team:any):any=>p.team==='FA'?'':(p.contractEnd+1)+'-02-28';
const foreign=(p:any,team:any,g:any):any=>!!team&&!!p.nation&&p.nation!==team.nation;
const historyOf=(p:any):any=>p.pos==='SP'||p.pos==='RP'?Math.floor(p.stats.outs/3)+'.'+p.stats.outs%3+' IP · '+p.stats.ks+' K':p.stats.pa+' PA · '+p.stats.hr+' HR';
const applicants=(g:any,team:any):any=>(g.world?.drafts||[]).filter((d:any)=>!d.complete&&d.league===team?.league&&d.year===g.year).flatMap((d:any)=>d.candidates.filter((c:any)=>!c.selectedBy).map((c:any)=>c.player));
const include=(g:any,p:any,team:any,terms:any):any=>p.team==='FA'||p.contractEnd<=g.year;

type Candidate={id:string;name:string;role:string;pos:string;age:number;available:boolean;farm:string;free:boolean;foreign:boolean;end:string;stats:string;ability:number;potential:number;rating:string;team:string;salary:number;own:boolean;locked:boolean};
function report(g:any,locale:string){
 const t=lexicon(locale),now=typeof g.day==='number'?new Date(Date.UTC(g.year,0,1+g.day)).toISOString().slice(0,10):g.day;
 const club=g.club||g.career?.clubJob||g.teamId;
 const teams=new Map<string,any>((g.teams||[]).map((v:any)=>[v.id,v])),team=teams.get(club);
 const terms=new Map<string,string>((g.finance?.contracts||[]).filter((c:any)=>!c.loan).map((c:any)=>[c.player,c.end]));
 const money=new Intl.NumberFormat(locale,{style:'currency',currency:sport==='T'?'EUR':'USD',maximumFractionDigits:0});
 const render=(p:any,prospect=false):Candidate=>{
  const owner=p.teamId??p.team,own=owner===club,free=!owner||owner==='FA'||owner==='FREE',k=assess(g,p,prospect);
  const known= k.source==='true',age=p.age||(p.birthDate?g.year-Number(p.birthDate.slice(0,4)):0);
  const rating=known?Math.round(k.current||0)+' / '+(k.potential?Math.round(k.potential):'—'):k.range?k.range.join('–')+(k.potentialRange?' / '+k.potentialRange.join('–'):''):t('observe');
  const end=expiry(g,p,terms,team),role=unit(p),farm=group(p);
  return {id:p.id,role,age,name:localiseText(p.handle||p.name),pos:sport==='P'?t(p.role):localiseText(p.pos||p.role),available:!(p.injury>0||p.injuryUntil>now||p.injuredUntil>g.day||p.returnDate>now||p.status==='IR'||p.level==='IL'||p.status==='redshirt'),
   own,farm,free,foreign:foreign(p,team,g),end,stats:historyOf(p),rating,ability:known?k.current||0:k.range?(k.range[0]+k.range[1])/2:0,potential:known?k.potential||0:k.potentialRange?k.potentialRange[0]:0,team:free?'FA':localiseText(teams.get(owner)?.short||owner||''),salary:p.salary||p.wage||0,locked:!!p.nextContract};
 };
 const mine:Candidate[]=[],market:Candidate[]=[],draft:Candidate[]=[];
 const intake=applicants(g,team);
 for(const p of g.drivers||g.players||[]){
  if(p.retiredYear||p.internationalOnly||p.team==='DRAFT'||p.team==='HS')continue;
  if((p.teamId??p.team)===club&&club){mine.push(render(p));continue;}
  if(!include(g,p,team,terms))continue;
  market.push(render(p));
 }
 for(const p of intake)draft.push(render(p,true));
 const ageLine=(p:Candidate)=>p.age?' · '+p.age:'';
 const line=(p:Candidate)=>p.name+' · '+p.pos+ageLine(p)+' · '+p.rating;
 const ownedStats=(p:Candidate)=>line(p)+(p.stats?' · '+t('seasonStats')+' '+p.stats:'');
 const depth=Object.entries(goals).map(([role,need])=>{
  const active=mine.filter(x=>x.role===role&&x.available&&!x.farm);
  return {role,need,count:active.length,lack:need-active.length,best:Math.max(0,...active.map(x=>x.ability))};
 }).sort((a,b)=>b.lack-a.lack||a.best-b.best);
 const urgent=(p:Candidate)=>depth.find(x=>x.role===p.role);
 const value=(p:Candidate)=>p.ability+Math.max(0,urgent(p)?.lack||0)*7+(p.free?2:0);
 const candidates=market.filter(p=>p.available&&!p.locked).sort((a,b)=>value(b)-value(a)||a.salary-b.salary||a.name.localeCompare(b.name));
 const roleName=(s:string)=>sport==='P'?t(s):s;
 const gaps=depth.map(d=>roleName(d.role)+' · '+t('ready')+' '+d.count+' / '+d.need+(d.lack>0?' · '+t('suggest')+' +'+d.lack:''));
 const watch=(p:Candidate)=>line(p)+' · '+p.team+(p.end&&!p.free?' · '+p.end:'')+(p.salary?' · '+money.format(p.salary)+(sport==='T'?'/wk':''):'');
 const farm=mine.filter(p=>p.farm).sort((a,b)=>Number(b.available)-Number(a.available)||value(b)-value(a));
 const used=new Set<string>();
 const reserves=farm.map(p=>{
  const d=urgent(p),promote=p.available&&!used.has(p.role)&&d&&(d.lack>0||p.ability>d.best);
  if(promote)used.add(p.role);
  return (promote?'↑ '+t('next')+' · ':'')+t(p.farm)+' · '+ownedStats(p)+(p.available?'':' · —');
 });
 const horizon=(n:number)=>{const date=new Date(now);const day=date.getUTCDate();date.setUTCDate(1);date.setUTCMonth(date.getUTCMonth()+n);date.setUTCDate(Math.min(day,new Date(Date.UTC(date.getUTCFullYear(),date.getUTCMonth()+1,0)).getUTCDate()));return date.toISOString().slice(0,10);};
 const bounds=[1,3,6,12].map(n=>({n,end:horizon(n)}));
 const renew=mine.filter(p=>p.end&&p.end>=now&&p.end<=bounds[3].end&&!p.locked).sort((a,b)=>a.end.localeCompare(b.end)).map(p=>{
  const left=Math.ceil((Date.parse(p.end)-Date.parse(now))/86400000);
  return t('m'+bounds.find(b=>p.end<=b.end)!.n)+' · '+line(p)+' · '+p.end+' ('+left+t('days')+')'+(['D','F','P'].includes(sport)?' · '+t('estimate'):'');
 });
 const youth=mine.filter(p=>(p.age&&p.age<=(sport==='E'?20:sport==='P'?23:22))||p.id.startsWith('academy:')&&p.age<=21).sort((a,b)=>b.potential-a.potential||b.ability-a.ability);
 const top=candidates.filter(p=>p.ability>0&&((urgent(p)?.lack||0)>0||p.ability>=(urgent(p)?.best||0)-4));
 const list:[string,string[]][]=[['gap',gaps],['contract',renew]];
 if(farm.length||sport==='D')list.push([sport==='P'?'reserve':sport==='F'?'practice':'farm',reserves]);
 list.push(['kids',youth.map(ownedStats)],['scout',(top.length?top:candidates).slice(0,8).map(watch)]);
 if(sport==='D'||sport==='F')list.push(['draft',draft.sort((a,b)=>value(b)-value(a)||b.potential-a.potential).slice(0,10).map(p=>line(p)+' · '+t('draft'))]);
 if(['D','E','T'].includes(sport))list.push(['foreign',candidates.filter(p=>p.foreign).slice(0,8).map(watch)]);
 list.push(['deals',[...candidates.filter(p=>p.free).slice(0,6),...candidates.filter(p=>!p.free).slice(0,5)].map(watch)]);
 return {list,now};
}
export function TeamMail({game}:{game:any}){
 const locale=useLanguage(),t=lexicon(locale),{list,now}=useMemo(()=>report(game,locale),[game,game.day,locale]);
 return <section className="club-mail" translate="no"><header>{t('notes')} · {now}</header>
  {list.map(([kind,items])=><details key={kind} data-brief={kind}><summary><strong>{t(kind)} · {items.length}</strong><span>{items[0]||t('none')}</span></summary>
   <div>{items.length?items.map((v,i)=><p key={kind+i}>{v.startsWith('↑')?<em>{v}</em>:v}</p>):<p>{t('none')}</p>}</div>
  </details>)}
 </section>;
}
