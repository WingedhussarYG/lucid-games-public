'use client';
import {TeamMail} from './team-mail';
import {PressRoom,PressFeed} from './press-room';
import {HealthPanel} from './health-panel';
import type {healthSummary} from '@/lib/health-adapter';
import {useState} from 'react';
import {Bookmark,CheckCheck,Mail,MessageCircle,Search} from 'lucide-react';
import copy from '@/lib/data/media-copy.json';
import type {WorldMedia as MediaState,NewsArticle,MediaAction,MediaCategory} from '@/lib/world-media';
import {useLanguage,localiseText} from './language-provider';
import './world-media.css';

export function WorldMedia({media,onAction,disabled=false,health}:{health?:ReturnType<typeof healthSummary>;media?:MediaState;onAction:(action:MediaAction)=>void;disabled?:boolean}){
 const locale=useLanguage(),words=(copy as Record<string,Record<string,string>>)[locale]||copy['en-GB'];
 const [tab,setTab]=useState('news'),[category,setCategory]=useState('all'),[query,setQuery]=useState(''),[limit,setLimit]=useState(30);
 const fmt=(key:string,values:string[]=[])=>String(words[key]||key).replace(/\{(\d+)\}/g,(_,n)=>values[Number(n)]||'');
 const fields=(a:NewsArticle)=>{const f=a.fields.map(localiseText);if(a.template==='finance')f[1]=new Intl.NumberFormat(locale,{style:'currency',currency:a.fields[2]||'USD',maximumFractionDigits:0}).format(Number(a.fields[1]));if(a.template==='ownerReview'||a.template==='managerReview')f[7]=new Intl.NumberFormat(locale,{style:'currency',currency:a.fields[9]||'USD',maximumFractionDigits:0}).format(Number(a.fields[7]));return f;};
 const paragraph=(p:{key:string;fields:string[]})=>{const values=p.fields.map(localiseText);if(p.key==='report.financeOperating')values[2]=new Intl.NumberFormat(locale,{style:'currency',currency:p.fields[3]||'USD',maximumFractionDigits:0}).format(Number(p.fields[2]));if(p.key==='report.financeBusiness')values[0]=new Intl.NumberFormat(locale,{style:'currency',currency:p.fields[1]||'USD',maximumFractionDigits:0}).format(Number(p.fields[0]));return fmt(p.key,values);};
 const title=(a:NewsArticle)=>fmt((a.eventKey||a.template)+'Title',fields(a));
 const articles=(tab==='scraps'?media?.scraps:media?.articles)||[],needle=query.trim().toLocaleLowerCase(locale);
 const filtered=articles.filter(a=>(category==='all'||a.category===category)&&(!needle||(title(a)+' '+a.fields.map(localiseText).join(' ')).toLocaleLowerCase(locale).includes(needle)));
 const saved=new Set(media?.scraps.map(a=>a.id)||[]),unread=(media?.articles.filter(a=>!a.read).length||0)+(media?.dispatch?.items.filter(v=>!v.read).length||0);
 const choose=(value:string)=>{setTab(value);setLimit(30);};
 return <section className="world-media" aria-label={words.inbox}>
  <header className="wm-heading"><div><h2><Mail size={24}/>{words.inbox}</h2><p>{words.intro}</p></div>{unread>0&&<span className="wm-unread">{words.unread} · {unread}</span>}</header>
  <nav className="wm-tabs" aria-label={words.inbox}>{[['news',Mail],['fans',MessageCircle],['scraps',Bookmark],...(health?[['medical',Mail]]:[])].map(([id,Icon])=>{const key=id as string,Mark=Icon as typeof Mail;return <button key={key} type="button" onClick={()=>choose(key)} aria-pressed={tab===key} className={tab===key?'active':''}><Mark size={17}/>{words[key]}<span>{key==='fans'?media?.posts.length||0:key==='scraps'?media?.scraps.length||0:key==='medical'?health?.patients.length||0:media?.articles.length||0}</span></button>;})}</nav>
  {tab==='news'&&<PressRoom data={media?.press} onAction={onAction} disabled={disabled}/>}
  {tab==='news'&&health?.clubGame&&<TeamMail game={health.clubGame()} onAction={onAction} disabled={disabled}/>}
  <p className="wm-retention" >{tab==='fans'?words.simulated:words.retention}</p>
  {tab!=='fans'&&tab!=='medical'&&<div className="wm-filters"><label><Search size={16}/><input aria-label={words.search} placeholder={words.search} value={query} onChange={e=>{setQuery(e.target.value);setLimit(30);}}/></label><select aria-label={words.all} value={category} onChange={e=>{setCategory(e.target.value);setLimit(30);}}>{(['all','club','league','international','world','finance','operations'] as (MediaCategory|'all')[]).map(k=><option key={k} value={k}>{words[k]}</option>)}</select>{tab==='news'&&<button type="button" disabled={disabled||!unread} onClick={()=>onAction({type:'readAll'})}><CheckCheck size={16}/>{words.readAll}</button>}</div>}
  {tab==='medical'&&health?<HealthPanel report={health}/>:tab==='fans'?<div className="wm-posts"><PressFeed data={media?.press}/>{(media?.posts||[]).slice(0,limit).map(p=><article className="wm-post" key={p.id}><div className="wm-post-head"><strong>{p.author}</strong><time>{p.date}</time></div><p>{fmt(p.variant||p.reaction+'Post',p.fields.map(localiseText))}</p><small>♡ {p.likes} · {words.seasonLabel} {p.season}</small></article>)}{!media?.posts.length&&<p className="wm-empty">{words.emptyFans}</p>}</div>:<div className="wm-articles">{filtered.slice(0,limit).map(a=>{const values=fields(a),mvp=a.template==='champion'?values[2]:a.template==='result'?values[5]:'';return <article key={a.id} className={'wm-article '+(!a.read&&tab==='news'?'unread':'')}><details onToggle={e=>{if(e.currentTarget.open&&!a.read&&!disabled)onAction({type:'read',id:a.id});}}><summary><span className="wm-meta"><time>{a.date}</time><span>{words[a.category]}</span>{tab==='scraps'&&<span>{words.seasonLabel} {a.season}</span>}</span><strong>{title(a)}</strong></summary><div className="wm-body"><p>{fmt((a.eventKey||a.template)+'Body',values)}</p>{a.paragraphs?.map((p,i)=><p key={i}>{paragraph(p)}</p>)}{a.template==='progress'&&values[3]&&<p>{fmt('leader',[values[3]])}</p>}{mvp&&<p className="wm-mvp">{fmt('mvp',[mvp])}</p>}{a.lines.length>0&&<ul>{a.lines.map((line,i)=><li key={i}><small>{words[line.note]||localiseText(line.note)}</small><span>{localiseText(line.left)} <b>{line.score}</b> {localiseText(line.right)}</span></li>)}</ul>}</div></details><button className={'wm-bookmark '+(saved.has(a.id)?'saved':'')} type="button" aria-label={saved.has(a.id)?words.unsave:words.save} title={saved.has(a.id)?words.unsave:words.save} aria-pressed={saved.has(a.id)} disabled={disabled} onClick={()=>onAction({type:'scrap',id:a.id})}><Bookmark size={19}/><span>{saved.has(a.id)?words.unsave:words.save}</span></button></article>;})}{!filtered.length&&<p className="wm-empty">{words.empty}</p>}</div>}
  {tab!=='medical'&&(tab==='fans'?(media?.posts.length||0):filtered.length)>limit&&<button className="wm-more" type="button" onClick={()=>setLimit(limit+30)}>{words.more}</button>}
 </section>;
}
