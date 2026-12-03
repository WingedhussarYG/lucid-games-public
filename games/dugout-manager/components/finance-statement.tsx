'use client';
import {clubPayout} from '@/lib/club-payout';
import {useState} from 'react';
import {cashContext,cashTotals,accountGroup,ACCOUNT_KEYS,type CashBook,type Account} from '@/lib/accounting';
import copy from '@/lib/data/account-copy.json';
import {useLanguage,localiseText} from './language-provider';
import './finance-statement.css';
export function FinanceStatement({game,compact=false}:{game:any;compact?:boolean}){
 const locale=useLanguage(),w=(copy as Record<string,Record<string,string>>)[locale]||copy['en-GB'];
 const [period,setPeriod]=useState('month'),[filter,setFilter]=useState('all');
 const b=game.managerFeatures?.accounts as CashBook|undefined;if(!b)return null;
 const c=cashContext(game),season=b.sport==='football'?(Number(c.day.slice(0,4))-(c.day.slice(5)<'07-01'?1:0))+'-07-01':b.sport==='football-us'?game.year+'-03-01':game.year+'-01-01';
 const from=period==='month'?c.day.slice(0,7)+'-01':period==='season'?season:'1900-01-01',t=cashTotals(b,from,c.day);
 const money=(n:number)=>new Intl.NumberFormat(locale,{style:'currency',currency:b.currency,maximumFractionDigits:0}).format(Math.abs(n)<.5?0:n);
 const plan=clubPayout(game,1);
 const tone=(n:number)=>n<-.5?'negative':n>.5?'positive':'neutral',status=(n:number)=>w[n<-.5?'deficit':n>.5?'surplus':'balanced'];
 const label=(k:string)=>w[b.sport==='racing'&&k==='hospitality'?'racingHospitality':k];
 const groups=['operating','trading','investment','funding','unclassified'];
 const entries=b.entries.filter(e=>e.date>=from&&e.date<=c.day&&(filter==='all'||e.category===filter));
 const partial=ACCOUNT_KEYS.some(k=>accountGroup(k)==='unclassified'&&((t.income[k]||0)+(t.expenses[k]||0)>0));
 const expected:Record<string,Account[]>={football:['broadcast','tickets','hospitality','merchandise','sponsor','prize','players','staff','agents','signing','maintenance','playerSales','playerPurchases','loans','facilities'],baseball:['broadcast','central','tickets','hospitality','merchandise','sponsor','players','staff','academy','travel','signing','agents','tax','playerSales','playerPurchases','facilities'],'football-us':['central','tickets','hospitality','merchandise','sponsor','players','staff','signing','travel','maintenance','academy','scouting','facilities'],racing:['central','hospitality','merchandise','sponsor','affiliate','players','staff','research','manufacturing','repairs','signing','agents','facilities'],esports:['central','digital','sponsor','content','merchandise','membership','events','prize','players','staff','travel','production','stock','playerPurchases','loans','facilities']};
 const rows=ACCOUNT_KEYS.filter(k=>(expected[b.sport]||[]).includes(k)||(t.income[k]||0)!==0||(t.expenses[k]||0)!==0);
 const body=<><p className="fs-note">{w.note}</p><div className="fs-toolbar"><label>{w.period}<select value={period} onChange={e=>setPeriod(e.target.value)}>{['month','season','all'].map(k=><option key={k} value={k}>{w[k]}</option>)}</select></label><time>{from==='1900-01-01'?b.months.at(-1)?.month||b.from:from} – {c.day}</time></div>
 <div className="fs-cards"><div><span>{localiseText('연간 예상 중계·리그 배분금')}</span><strong>{money(plan.annualMedia+plan.annualDigital)}</strong></div><div><span>{localiseText('우승 시 예상 성과 수입')}</span><strong>{money(plan.regularAward+plan.championshipAward)}</strong></div></div>
 <p className="fs-note">{localiseText('예상액은 실제 입금 시 거래 내역에 반영됩니다.')}</p>
 <div className="fs-cards">{[['operating',t.operating],['trading',t.trading],['investment',t.investment],['funding',t.funding]].map(([key,value])=><div key={String(key)}><span>{w[String(key)]}</span><strong className={tone(Number(value))}>{money(Number(value))}</strong></div>)}</div>
 {groups.map(group=>{const keys=rows.filter(k=>accountGroup(k)===group);return keys.length?<div className="fs-group" key={group}><h3>{w[group]}</h3><table><thead><tr><th>{w.category}</th><th>{w.income}</th><th>{w.expense}</th></tr></thead><tbody>{keys.map(k=><tr key={k}><th>{label(k)}</th><td className="positive">{money(t.income[k]||0)}</td><td className={(t.expenses[k]||0)>0?'negative':''}>{money(-(t.expenses[k]||0))}</td></tr>)}</tbody></table></div>:null;})}
 {!rows.length&&<p>{w.empty}</p>}<div className="fs-net"><span>{w.net}</span><strong className={tone(t.net)}>{money(t.net)}</strong></div>
 <p className="fs-note">{w.history.replace('{0}',b.from)} {w.retention}</p>{b.sandbox&&<p className="fs-note">{w.sandbox}</p>}
 <details className="fs-transactions"><summary>{w.entries} · {entries.length}</summary><select aria-label={w.category} value={filter} onChange={e=>setFilter(e.target.value)}><option value="all">{w.allCategories}</option>{ACCOUNT_KEYS.filter(k=>b.entries.some(e=>e.category===k)).map(k=><option key={k} value={k}>{w[k]}</option>)}</select>{entries.slice(0,120).map(e=>{const label=localiseText(e.label);return <div className="fs-entry" key={e.id}><time>{e.date}</time><span>{w[e.category]}{label&&!(locale!=='ko-KR'&&/[가-힣]/.test(label))&&label!==w[e.category]&&<small>{label}</small>}</span><strong className={tone(e.amount)}>{money(e.amount)}</strong></div>;})}{!entries.length&&<p>{w.empty}</p>}</details></>;
 return <section className="finance-statement" aria-label={w.title}><header><div><h2>{w.title}</h2><span>{w[period]}</span></div><div><span>{w.cash}</span><strong className={tone(c.balance)}>{money(c.balance)}</strong></div><div><span>{w.business} · {status(t.business)}{partial?' · '+w.partial:''}</span><strong className={tone(t.business)}>{money(t.business)}</strong></div></header>{compact?<details><summary>{w.title}</summary>{body}</details>:body}</section>;
}
