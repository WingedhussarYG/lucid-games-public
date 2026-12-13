'use client';
import {useMemo} from 'react';
import {useLanguage,localiseText} from './language-provider';
import {lexicon} from './market-words';
import './calendar-strip.css';
import {report} from '@/lib/club-correspondence';
import type {WorldMedia,MediaAction} from '@/lib/world-media';
export function TeamMail({game,onAction,disabled}:{game:any;onAction:(a:MediaAction)=>void;disabled:boolean}){
 const locale=useLanguage(),t=lexicon(locale),{list,now}=useMemo(()=>report(game,locale,localiseText,t),[game,game.day,locale]);
 const inbox=(game.managerFeatures?.media?.dispatch?.items||[]) as NonNullable<WorldMedia["dispatch"]>["items"];
 const translated=(v:string)=>v.split(/(⟦[^⟧]+⟧| · )/).map(x=>x.startsWith('⟦')?t(x.slice(1,-1)):x===' · '?x:localiseText(x)).join('');
 return <section className="club-mail" translate="no"><header>{t('notes')} · {now}</header>
 {inbox?.length>0&&<details className="club-inbox"><summary><strong>{t('received')} · {inbox.filter(v=>!v.read).length} / {inbox.length}</strong><span>{inbox[0].date} · {t(inbox[0].kind)}</span></summary>
 <div>{inbox.map(v=><details key={v.id} data-notice={v.kind} onToggle={e=>{if(e.currentTarget.open&&!v.read&&!disabled)onAction({type:'read',id:v.id});}}>
  <summary><strong>{v.read?'':'● '}{v.date} · {v.kind.match(/^m\d/)?t('contract')+' · ':''}{t(v.kind)}</strong><span>{translated(v.lines[0])}</span></summary>
  <div>{v.lines.map((line,i)=><p key={i}>{translated(line)}</p>)}</div>
 </details>)}</div></details>}
  {list.map(([kind,items])=><details key={kind} data-brief={kind}><summary><strong>{t(kind)} · {items.length}</strong><span>{items[0]||t('none')}</span></summary>
   <div>{items.length?items.map((v,i)=><p key={kind+i}>{v.startsWith('↑')?<em>{v}</em>:v}</p>):<p>{t('none')}</p>}</div>
  </details>)}
 </section>;
}
