'use client';
import {useEffect,useMemo,useState} from 'react';
import {useLanguage,mediaLabel} from './language-provider';
import {lexicon} from './market-words';
import type {WorldMedia} from '@/lib/world-media';
import './calendar-strip.css';
const date=(time:number)=>new Date(time).toISOString().slice(0,10);
const day=86400000;
export function ClubCalendar({game:g}:{game:any}){
 const today=typeof g.day==='number'?date(Date.UTC(g.year,0,1+g.day)):g.day;
 return g.match?null:<DayStrip today={today} media={g.managerFeatures?.media}/>;
}
type EventRow={date:string;competition:string;home:string;away:string;score:string};
export function DayStrip({today,media,results,from}:{from?:string;today:string;media?:WorldMedia;results?:EventRow[]}){
 const locale=useLanguage(),t=lexicon(locale),target=Date.parse(today),[cursor,move]=useState(from?Date.parse(from):target),[pick,choose]=useState(''),[index,rotate]=useState(0);
 const [review,pause]=useState(false);
 const weekday=useMemo(()=>new Intl.DateTimeFormat(locale,{weekday:'short',timeZone:'UTC'}),[locale]);
 useEffect(()=>{choose('');rotate(0);pause(false);},[today]);
 useEffect(()=>{
  const n=(target-cursor)/day;
  if(review||!Number.isFinite(n)||n===0)return;
  if(n<0||window.matchMedia('(prefers-reduced-motion: reduce)').matches){move(target);return;}
  const timer=setTimeout(()=>move(c=>Math.min(target,c+day)),n>60?34:n>14?70:165);
  return ()=>clearTimeout(timer);
 },[cursor,target,review]);
 const rows=useMemo(()=>{
  const out:{when:string;line:string}[]=[];
  const add=(when:string,line:string)=>{if(line&&when&&Math.abs(Date.parse(when)-cursor)<=10*day)out.push({when,line});};
  for(const v of media?.dispatch?.items||[])add(v.date,t(v.kind)+' · '+v.lines[0].replace(/⟦([^⟧]+)⟧/g,(_,key)=>t(key)));
  for(const q of media?.press?.active||[])add(q.date,q.topic);
  for(const r of results||[])add(r.date,[r.competition,r.home,r.score,r.away].join(' · '));
  for(const a of media?.articles||[]){
   
   if(a.template==='roundup'){for(const x of a.lines)add(a.date,[x.note,x.left,x.score,x.right].join(' · '));continue;}
   if(a.template==='result'||a.template==='race'||a.template==='champion'||a.template==='progress'||a.template==='opening'||a.template==='operation'||a.template==='finance'||a.template==='season'){
    add(a.date,a.fields.filter(Boolean).slice(0,4).join(' · ').slice(0,175));
   }
  }
  return out.filter((v,i)=>out.findIndex(x=>x.when===v.when&&x.line===v.line)===i);
 },[media,results,today,target,cursor,locale]);
 const on=pick||date(Number.isFinite(cursor)?cursor:0);
 const feed=rows.filter(r=>r.when===on);
 if(!feed.length&&!pick)feed.push(...rows.filter(r=>r.when<on).sort((a,b)=>b.when.localeCompare(a.when)).slice(0,12));
 useEffect(()=>{if(feed.length<2)return;const h=setInterval(()=>rotate(i=>i+1),5200);return ()=>clearInterval(h);},[feed.length]);
 if(!Number.isFinite(cursor))return null;
 const current=feed[index%feed.length];
 return <section className="club-strip" translate="no" aria-label={t('changes')}>
  <div style={{animationDuration:target-cursor>60*day?'32ms':target-cursor>14*day?'65ms':'150ms'}} key={String(cursor)} className="club-week">{[-3,-2,-1,0,1,2,3].map(n=>{
   const at=cursor+n*day,dt=date(at);
   return <button type="button" key={dt} onClick={()=>{pause(true);move(Math.min(at,target));choose(dt);rotate(0);}} aria-pressed={on===dt} aria-current={n===0?'date':undefined} title={dt} className={rows.some(r=>r.when===dt)?'club-event':''}><small>{n===0?t('today'):weekday.format(at)}</small><b>{dt.slice(5).replace('-','/')}</b></button>;
  })}</div>
  <div className="club-time">
   <button type="button" aria-label={t('replay')+' −7'} onClick={()=>{pause(true);move(v=>v-7*day);choose('');rotate(0);}}>‹ 7</button>
   <button type="button" onClick={()=>{pause(false);move(target);choose('');rotate(0);}}>{cursor===target&&!review?t('today'):t('follow')} · {today}</button>
   <button type="button" aria-label={t('replay')+' +7'} disabled={cursor>=target} onClick={()=>{pause(true);move(v=>Math.min(target,v+7*day));choose('');rotate(0);}}>7 ›</button>
  </div>
  <details><summary><b>{t('changes')}</b><span>{current?current.when+'  '+mediaLabel(current.line):on+' · '+t('quiet')}</span><small>{feed.length||'–'} ▾</small></summary>
   <div>{feed.map((r,i)=><p key={r.when+i}>{r.when} · {mediaLabel(r.line)}</p>)}</div>
  </details>
 </section>;
}
