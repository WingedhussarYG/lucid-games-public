'use client';
import {useState} from 'react';
import {useUiLocale} from '@/components/i18n/locale-provider';
import {matchesUiSearch} from '@/lib/ui-i18n/translate';
import {ports} from '@/lib/world';
import {strategyLabels} from './strategy-labels';

export type PortChoice={port:number;owner:string;note?:string;pick?:()=>void};
const SHOWN=8;
// Type a port name instead of scrolling a long list. A port that cannot be chosen is still found and says why.
export function PortFinder({choices,target}:{choices:PortChoice[];target?:string}){
 const {t,n,locale}=useUiLocale(),l=strategyLabels(locale);
 const [query,setQuery]=useState('');
 const text=query.trim(),title=t('항구 찾기')+(target?' · '+t(target):'');
 const named:PortChoice[]=[],owned:PortChoice[]=[];
 if(text)for(const c of choices){
  const p=ports[c.port];
  if(matchesUiSearch(text,[p.name,p.modernName,p.historicalName,p.alias,n(p.name)],locale))named.push(c);
  else if(matchesUiSearch(text,[c.owner],locale))owned.push(c);
 }
 const order=(list:PortChoice[])=>[...list.filter(c=>c.pick&&!c.note),...list.filter(c=>c.note||!c.pick)];
 const found=[...order(named),...order(owned)];
 const choose=(c?:PortChoice)=>{if(c?.pick){c.pick();setQuery('');}};
 return <div className="port-finder">
  <label>{title}<input type="search" value={query} autoComplete="off" enterKeyHint="search" onChange={e=>setQuery(e.target.value)}
   onKeyDown={e=>{if(e.key==='Enter'&&!e.nativeEvent.isComposing){e.preventDefault();choose(found.find(c=>c.pick));}}}/></label>
  {text&&<div className="port-finder-results" role="group" aria-label={title}>
   {found.slice(0,SHOWN).map(c=><button key={c.port} type="button" disabled={!c.pick} onClick={()=>choose(c)}>
    <b>{n(ports[c.port].name)}</b><span>{t(c.owner)}{c.note&&<> · {c.note}</>}</span></button>)}
   {found.length>SHOWN&&<small>+{found.length-SHOWN}</small>}
   {!found.length&&<small role="status">{l('findNone')}</small>}
  </div>}
 </div>;
}
