'use client';
import {useLanguage,localiseText} from './language-provider';
import {sportsEventText} from '../lib/event-copy';
import type {WorldMedia} from '../lib/world-media';

export function StandingNotices({media,competitions}:{media?:WorldMedia;competitions?:string[]}){
 const locale=useLanguage();
 const rows=(media?.articles||[]).filter(a=>a.eventKey&&a.competitionId&&
   (!competitions||competitions.some(c=>a.competitionId===c||a.competitionId?.startsWith(c+':'))));
 if(!rows.length)return null;
 return <details className="wm-article"><summary>{localiseText('대회별 소식')} ({rows.length})</summary>
 <ul>{rows.slice(0,100).map(a=><li key={a.id}><time>{a.date}</time>{' · '}{sportsEventText(a.eventKey+'Title',a.fields,locale,localiseText)}</li>)}</ul></details>;
}
