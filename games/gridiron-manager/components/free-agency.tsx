'use client';
import {useState,type ReactNode} from 'react';
import {useLanguage,localiseText} from './language-provider';
import {lexicon} from './market-words';
import './press-room.css';
export type Listing={id:string;name:string;pos:string;age?:number;tab:'watch'|'market'|'mine'|'results';own?:boolean;end?:string|number;rating?:string;ask?:string;detail?:string;status?:string;deadline?:string;rivals?:number};
export function Agency({rows,detail,rights,count=0}:{rows:Listing[];detail:(p:Listing)=>ReactNode;rights?:ReactNode;count?:number}){
 const [pinned,pin]=useState<string[]>([]);
 const [tab,pick]=useState(count?'rights':rows.some(r=>r.tab==='market')?'market':'watch'),[pos,setPos]=useState(''),[query,search]=useState(''),[selected,select]=useState(''),[limit,more]=useState(12);
 const locale=useLanguage(),t=lexicon(locale),source=rows.filter(p=>p.tab===tab);
 const list=source.filter(p=>(!pos||p.pos===pos)&&[p.name,localiseText(p.name),p.pos,localiseText(p.pos)].join(' ').toLowerCase().includes(query.toLowerCase().trim())),p=list.find(r=>r.id===selected)||list[0];
 return <section className="fa-room" data-agency={tab}>
 <header><b>{t('market')}</b><small>{t('market')} {rows.filter(r=>r.tab==='market').length} · {t('mine')} {rows.filter(r=>r.tab==='mine').length}</small></header>
 <div className="fa-tools">{['watch','market','mine',...(rights?['rights']:[]),'results'].map(k=><button type="button" key={k} data-market-tab={k} aria-pressed={tab===k} onClick={()=>{pin([]);pick(k);setPos('');search('');select('');more(12);}}>{t(k)} {k==='rights'?count:rows.filter(r=>r.tab===k).length}</button>)}</div>
 {tab==='rights'?rights:<><div className="fa-tools"><input placeholder={t('search')} aria-label={t('search')} value={query} onChange={e=>{search(e.target.value);more(12);}}/><select aria-label={t('all')} value={pos} onChange={e=>setPos(e.target.value)}><option value="">{t('all')}</option>{Array.from(new Set(source.map(r=>r.pos))).sort().map(k=><option key={'pos'+k} value={k}>{localiseText(k)}</option>)}</select></div>
 {!p?<p>{t('none')}</p>:<div className="fa-columns"><div className="fa-index">
 {list.slice(0,limit).map(r=><button type="button" key={r.id} aria-pressed={p===r} onClick={()=>select(r.id)}><span><b>{localiseText(r.name)}</b> <small>{localiseText(r.pos)} {r.age||''} {r.own?' · '+t('keep'):''}</small></span><span>{r.rating} <small>{r.status?t(r.status):r.ask}</small></span></button>)}
 {list.length>limit&&<button type="button" onClick={()=>more(limit+24)}>{t('more')} +{list.length-limit}</button>}</div>
 <div className="fa-details" key={tab+p.id}><strong>{localiseText(p.name)} · {localiseText(p.pos)}</strong>
 <p>{p.end? t('until')+' '+p.end:''} {p.detail&&localiseText(p.detail)}</p>
 {p.ask&&<p>{t(p.status?'pay':'ask')} · {p.ask}</p>}
 {p.deadline&&<p>{t('due')} · {p.deadline}</p>}{!!p.rivals&&<p>{t('rival')} · {p.rivals}</p>}
 <button type="button" aria-pressed={pinned.includes(p.id)} onClick={()=>pin(ids=>ids.includes(p.id)?ids.filter(i=>i!==p.id):[...ids.slice(-2),p.id])}>{t('compare')} · {pinned.length}/3</button>
 {pinned.length>0&&<div role="region" aria-label={t('compare')} tabIndex={0} style={{overflowX:'auto'}}><table><thead><tr><th>{t('compare')}</th><th>{t('ask')}</th><th>{t('rival')}</th><th>{t('due')}</th></tr></thead><tbody>{source.filter(x=>pinned.includes(x.id)).map(x=><tr key={x.id}><td>{localiseText(x.name)} · {localiseText(x.pos)} · {x.age} · {x.rating}</td><td>{x.ask||'—'}</td><td>{x.rivals??'—'}</td><td>{x.deadline||x.end||'—'}</td></tr>)}</tbody></table></div>}
 {detail(p)}</div></div>}</>}
 </section>;
}
export function Bid({salary,bonus,disabled,own,es,onOffer}:{salary:number;bonus?:number;disabled?:boolean;own?:boolean;es?:boolean;onOffer:(pay:number,years:number,bonus:number,promise:number)=>void}){
 const [w,pay]=useState(salary),[b,setBonus]=useState(bonus||0),[n,years]=useState(2),[promise,setPromise]=useState(0),locale=useLanguage(),t=lexicon(locale);
 const usd=(a:number)=>new Intl.NumberFormat(locale,{style:'currency',currency:'USD',maximumFractionDigits:0}).format(a);
 return <div className="fa-bid">
 {!own||es?<label>{t('pay')}<input type="number" min={1} value={w||''} onChange={e=>pay(+e.target.value)}/></label>:null}
 {bonus!==undefined&&!own&&<label>{t('bonus')}<input type="number" min={0} value={b} onChange={e=>setBonus(+e.target.value)}/></label>}
 <label>{t('years')}<select value={n} onChange={e=>years(+e.target.value)}>{[1,2,3,4].map(k=><option key={'y'+k} value={k}>{k}</option>)}</select></label>
 <label>{t('pledge')}<select value={promise} onChange={e=>setPromise(+e.target.value)}><option value="0">—</option><option value="1">{t('rotation')}</option><option value="2">{t('starter')}</option>{es&&<option value="3">{t('prospect')}</option>}</select></label>
 {(!own||es)&&<small>{t('total')} {usd(w*n+b)}{bonus!==undefined?' · '+t('cap')+' '+usd(w+b/n):''}</small>}
 <button type="button" disabled={disabled||!Number.isSafeInteger(w)||w<1||!Number.isSafeInteger(b)||b<0||b>w*n||!Number.isSafeInteger(w*n+b)} onClick={()=>onOffer(w,n,b,promise)}>{t(own?'keep':'offer')}</button></div>;
}
