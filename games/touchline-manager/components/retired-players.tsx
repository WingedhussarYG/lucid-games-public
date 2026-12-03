'use client';
import {useMemo,useState} from 'react';
import {type Game,teamName} from '@/lib/game';
import {ProtectedText,searchableText,useLanguage,localiseText} from './language-provider';

export function RetiredPlayers({g}:{g:Game}){
 const [query,setQuery]=useState(''),[page,setPage]=useState(0);
 const locale=useLanguage(),perPage=30;
 const teams=useMemo(()=>new Map(g.teams.map(t=>[t.id,t])),[g.teams]);
 const results=useMemo(()=>{
  const term=query.trim().toLocaleLowerCase(locale);
  return [...(g.lifecycle?.retired||[])].reverse().filter(r=>!term||searchableText(r.name,r).toLocaleLowerCase(locale).includes(term));
 },[g.lifecycle?.retired,query,locale]);
 const current=Math.min(page,Math.max(0,Math.ceil(results.length/perPage)-1));
 return <section className="panel career-section"><h2>{localiseText('은퇴 선수 기록')}</h2>
  <p className="muted">{localiseText('출전과 득점은 이 커리어에 저장된 기록입니다.')}</p>
  <input className="text-input" aria-label={localiseText('선수 이름 검색')} placeholder={localiseText('선수 이름 검색')} value={query} onChange={e=>{setQuery(e.target.value);setPage(0);}}/>
  <div className="rules-table-wrap"><table className="rules-table"><thead><tr>
   {['선수','은퇴일','마지막 소속','통산 출전','통산 득점','은퇴 후 진로'].map(k=><th key={k}>{localiseText(k)}</th>)}
  </tr></thead><tbody>{results.slice(current*perPage,(current+1)*perPage).map(r=><tr key={r.id}>
   <td><ProtectedText value={r.name} person identity={r}/></td><td>{r.day||r.year}</td>
   <td>{!r.team?'—':r.team==='FREE'?localiseText('자유 계약'):localiseText(teamName(teams.get(r.team)))}</td>
   <td>{r.apps??'—'}</td><td>{r.goals??'—'}</td>
   <td>{localiseText(r.job==='coach'?'코치':r.job==='operations'?'구단 운영진':r.day?'축구계 은퇴':'자료 미확인')}{r.employer&&<> · {localiseText(teamName(teams.get(r.employer)))}</>}</td>
  </tr>)}</tbody></table></div>
  {!results.length&&<p>{localiseText('검색 결과가 없습니다.')}</p>}
  {results.length>perPage&&<div className="career-actions"><button className="secondary" disabled={current===0} onClick={()=>setPage(current-1)}>{localiseText('이전')}</button>
  <span>{current+1} / {Math.ceil(results.length/perPage)}</span><button className="secondary" disabled={(current+1)*perPage>=results.length} onClick={()=>setPage(current+1)}>{localiseText('다음')}</button></div>}
 </section>;
}
