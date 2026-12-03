'use client';
import {useMemo,useState} from 'react';
import type {State} from '../lib/empire-game';
import {leagueBulletins} from '../lib/portfolio-bulletins';
import {sportsEventText} from '../lib/event-copy';
import {useLanguage,localiseText} from './language-provider';

export function LeagueBulletin({state}:{state:State}){
 const locale=useLanguage(),[fans,setFans]=useState(false);
 const facts=useMemo(()=>leagueBulletins(state),[state]);
 return <section className="panel"><div className="panel-heading"><h2>{localiseText('대회별 소식')}</h2>
 <div><button type="button" onClick={()=>setFans(false)} aria-pressed={!fans}>{localiseText('메일함')}</button>
 <button type="button" onClick={()=>setFans(true)} aria-pressed={fans}>{localiseText('팬 소셜미디어')}</button></div></div>
 <div className="briefings full">{facts.slice(0,120).map(f=><article key={f.id}><time>{f.date}</time><div>
 <strong>{sportsEventText(f.kind+'Title',f.fields,locale,localiseText)}</strong>
 {fans?[0,1,2].map(i=><p key={i}>@{['terrace','finalwhistle','seasonseat'][i]} · {sportsEventText('fan.'+f.kind+'.'+((i+f.id.length)%4),f.fields,locale,localiseText)}</p>):
 <p>{sportsEventText(f.kind+'Body',f.fields,locale,localiseText)}</p>}</div></article>)}</div></section>;
}
