"use client";
import {ClubCalendar} from './calendar-strip';
import {useState} from 'react';
import {Dialog} from 'radix-ui';
import {HeartPulse,X} from 'lucide-react';
import {injuryFor,injuryDay,injuredRoster} from '@/lib/injury-status';
import {healthDate} from '@/lib/health';
import copy from '@/lib/data/health-copy.json';
import {useLanguage,localiseText} from './language-provider';
import './injury-status.css';
function useCopy(){const locale=useLanguage();return (copy as Record<string,Record<string,string>>)[locale]||copy['en-GB'];}
export function InjuryDetails({game,athlete}:{game:any;athlete:any}){
 const w=useCopy(),r=injuryFor(game,athlete);if(!r)return <p>{w.empty}</p>;
 const day=injuryDay(game),until=Math.max(day+1,r.until),remaining=until-day,days=(n:number)=>`${n} ${n===1?w.day:w.days}`;
 return <div className="injury-details" translate="no"><dl>{[[w.diagnosis,w[r.diagnosis]||w.legacy],[w.bodyArea,w['area_'+r.area]||w.area_unspecified],[w.restriction,w[r.restriction]],[w.remaining,days(remaining)],[w.treatment,r.diagnosis==='legacy'?'—':days(Math.max(1,until-r.onset))],[w.estimated,healthDate(until)],[w.progress,r.diagnosis==='legacy'?'—':`${Math.round(Math.max(0,Math.min(1,r.progress))*100)}%`]].map(([label,value])=><div key={label}><dt>{label}</dt><dd>{value}</dd></div>)}</dl><p>{w.autoRest}</p><p>{r.diagnosis==='legacy'?w.legacyNote:w.estimateNote}</p></div>;
}
export function InjuryButton({game,athlete,showName=false}:{game:any;athlete:any;showName?:boolean}){
 const [open,setOpen]=useState(false),w=useCopy(),r=injuryFor(game,athlete);if(!r)return null;
 const name=localiseText(athlete.name||athlete.handle||athlete.short),label=showName?`${name} · ${w.injured}`:w.injured;
 return <span className="injury-control" onClick={e=>e.stopPropagation()}><Dialog.Root open={open} onOpenChange={setOpen}><Dialog.Trigger asChild><button type="button" className="injury-button" aria-label={`${name} · ${w.details}`} title={`${name} · ${w.details}`} translate="no"><HeartPulse size={14} aria-hidden="true"/>{label}</button></Dialog.Trigger><Dialog.Portal><Dialog.Overlay className="injury-overlay"/><Dialog.Content className="injury-popup" translate="no"><Dialog.Title className="injury-title">{name} · {w.injured}</Dialog.Title><Dialog.Description className="injury-description">{w.details}</Dialog.Description><InjuryDetails game={game} athlete={athlete}/><Dialog.Close asChild><button type="button" className="injury-close-icon" aria-label={w.close}><X size={20}/></button></Dialog.Close><Dialog.Close asChild><button type="button" className="injury-close">{w.close}</button></Dialog.Close></Dialog.Content></Dialog.Portal></Dialog.Root></span>;
}
export function InjuryRoster({game,athletes}:{game:any;athletes?:any[]}){
 return <>{!athletes&&<ClubCalendar game={game}/>}<PatientList game={game} athletes={athletes}/></>;
}
function PatientList({game,athletes}:{game:any;athletes?:any[]}){
 const w=useCopy(),patients=injuredRoster(game,athletes);if(!patients.length)return null;
 return <section className="injury-roster" aria-label={w.injuries} translate="no"><strong>{w.injuries} ({patients.length})</strong><div>{patients.map(p=><InjuryButton key={p.id} game={game} athlete={p} showName/>)}</div></section>;
}
