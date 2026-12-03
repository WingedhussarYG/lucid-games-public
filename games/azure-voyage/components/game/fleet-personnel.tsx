'use client';
import {matchesUiSearch} from '@/lib/ui-i18n/translate';
import {useUiLocale,rawUiText} from '@/components/i18n/locale-provider';

import {useState} from 'react';
import {Search,Users} from 'lucide-react';
import type {Game} from '@/lib/game';
import {admirals} from '@/lib/world';
import {admiralLevel} from '@/lib/nations';
import {vessel} from '@/lib/fleets';
import {ownedPeople,personData,personPost,personFleet,fleetLeader} from '@/lib/personnel';
import {Select,SelectContent,SelectItem,SelectTrigger,SelectValue} from '@/components/ui/select';
import {Portrait} from './portrait';
import {PersonSkills,PersonTraits} from './personnel';

export function FleetPersonnelList({s,scope,query=''}:{s:Game;scope:string;query?:string}){
 const {t:uiText,m:uiMessage,locale:uiLocale,n:uiName,f:uiFormat}=useUiLocale();
 const search=query.trim().toLocaleLowerCase();
 const people=ownedPeople(s).filter(ref=>{
  const person=personData(ref),fleet=personFleet(s,ref);
  if(!person)return false;
  if(scope!=='all'&&(scope==='reserve'?!!fleet:fleet?.id!==scope))return false;
  return !search||matchesUiSearch(query,[person.name,person.bonus,person.role,person.origin],uiLocale);
 }).sort((a,b)=>{
  const rank=(ref:string)=>{
   const fleet=personFleet(s,ref);
   if(!fleet)return s.fleets.length*1000;
   return s.fleets.indexOf(fleet)*1000+(fleetLeader(s,fleet.id)===ref?0:10+fleet.ships.indexOf(personPost(s,ref)));
  };
  return rank(a)-rank(b);
 });
 if(!people.length)return <p className="crew-empty" role="status">{uiText(search?'이름이나 특성이 일치하는 인원이 없습니다.':'이 명단에 배치된 제독·항해사가 없습니다. 함대 편성의 항해사 관리에서 배치할 수 있습니다.')}</p>;
 return <div className="fleet-personnel-grid">{people.map(ref=>{
  const p=personData(ref)!,post=personPost(s,ref),fleet=personFleet(s,ref);
  const leader=!!fleet&&fleetLeader(s,fleet.id)===ref,commander=post!=='reserve'&&s.shipCommanders[post]===ref;
  const admiral=p.kind==='admiral'?admirals[p.index]:null;
  return <article key={ref} className="fleet-personnel-card" data-person={ref}>
   <header><Portrait index={p.portrait} name={p.name}/><div><small>{uiText(p.kind==='admiral'?`제독 · Lv.${admiralLevel(s,p.index)}`:'항해사')} · {uiText(p.origin)}</small><h3>{uiName(p.name)}</h3><span>{uiText(p.role)}</span></div></header>
   <p className="personnel-post">{uiText(fleet?`${fleet.name} · ${vessel(s,post).name}`:post==='reserve'?'대기 명단':`예비선 · ${vessel(s,post).name}`)}<span>{uiText(leader?'함대 지휘관':commander?'함장':post==='reserve'?'미승선':'승선')}{uiText(fleet?.dispatch?' · 파견 중':fleet?.id===s.activeFleet&&s.voyage?' · 항해 중':'')}</span></p>
   <PersonTraits personId={ref}/>
   {uiText(admiral&&<p className="personnel-admiral-stats">{uiText("탐사력 ")}<b>{uiText(admiral.exploration)}</b>{uiText(" · 지식 ")}<b>{uiText(admiral.knowledge)}</b><span>{uiMessage("제독 경험치 {0} XP · {1}",[(s.admiralXp[p.index]||0).toLocaleString(uiLocale),leader?'함대 지휘 경험치 100%':fleet?'승선 경험치 50%':'함대 배치 전'])}</span></p>)}
   <PersonSkills s={s} personId={ref}/>
  </article>;
 })}</div>;
}

export function FleetPersonnel({s}:{s:Game}){
 const {t:uiText,m:uiMessage,n:uiName,f:uiFormat,locale:uiLocale}=useUiLocale();
 const [selected,setSelected]=useState(s.activeFleet),[query,setQuery]=useState('');
 const scope=selected==='all'||selected==='reserve'||s.fleets.some(f=>f.id===selected)?selected:s.activeFleet;
 return <details className="fleet-personnel" aria-label={uiText("내 함대 제독·항해사 특성")}>
  <summary><div><h2><Users size={21}/>{uiText("제독·항해사 명부")}</h2><p>{uiMessage("영입한 제독 {0}명 · 항해사 {1}명",[s.ownedAdmirals.length,s.crew.length])}</p></div></summary>
  <div className="personnel-filters"><label>{uiText("소속")}<Select value={scope} onValueChange={setSelected}><SelectTrigger aria-label={uiText("인물 명부 소속 함대")}><SelectValue/></SelectTrigger><SelectContent><SelectItem value="all">{uiText("영입한 인원 전체")}</SelectItem>{s.fleets.map(f=><SelectItem key={f.id} value={f.id}>{uiMessage("{0}{1} · {2}명",[f.name,f.id===s.activeFleet?' · 직접 지휘':'',ownedPeople(s).filter(ref=>personFleet(s,ref)?.id===f.id).length])}</SelectItem>)}<SelectItem value="reserve">{uiText("대기·예비선")}</SelectItem></SelectContent></Select></label><label>{uiText("이름·특성 검색")}<span className="personnel-search"><Search size={17}/><input type="search" aria-label={uiText("이름 또는 특성 검색")} placeholder={uiText("판매, 포격, 고용비…")} value={query} onChange={event=>setQuery(event.target.value)}/></span></label></div>
  <FleetPersonnelList s={s} scope={scope} query={query}/>
  <p className="personnel-guide">{uiText("항해사 전문 효과는 승선한 함대에서 적용되며 같은 효과는 중복되지 않습니다. 제독 특성은 대표 제독·함대 지휘관 등 맡은 지휘 역할에 따라 적용됩니다. 언어·협상에는 승선 인원이 함께 참여하며, 대기·예비선 인원은 함대 효과에서 제외됩니다.")}</p>
 </details>;
}
